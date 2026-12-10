package gameclient

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"game/internal/invite"
	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const (
	connectTimeout          = 5 * time.Second
	readTimeout             = time.Minute
	writeTimeout            = 5 * time.Second
	positionInterval        = 25 * time.Millisecond
	positionRefreshInterval = time.Second
	heartbeatInterval       = 10 * time.Second
)

// Multiplayer owns the network connection and keeps remote players in sync.
type Multiplayer struct {
	conn *websocket.Conn
	id   string
	done chan struct{}
	wg   sync.WaitGroup

	host     string
	port     int
	password string

	mu              sync.Mutex
	closed          bool
	err             error
	players         map[string]protocol.PlayerState
	position        protocol.Message
	positionChanged bool
}

// Connect joins a game and waits for the server to assign a player ID.
func Connect(host string, port int, password string) (*Multiplayer, error) {
	return ConnectContext(context.Background(), host, port, password)
}

// ConnectContext joins a game and can cancel the dial or initial ID exchange.
func ConnectContext(ctx context.Context, host string, port int, password string) (*Multiplayer, error) {
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if host == "" || port < 1 || port > 65535 {
		return nil, fmt.Errorf("a server host and a port from 1 to 65535 are required")
	}
	endpoint := url.URL{Scheme: "ws", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: "/ws"}
	request := http.Request{Header: make(http.Header)}
	if password != "" {
		request.SetBasicAuth("", password)
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	dialer := websocket.Dialer{HandshakeTimeout: connectTimeout, NetDialContext: dialLocalOnline}
	conn, response, err := dialer.DialContext(ctx, endpoint.String(), request.Header)
	if err != nil {
		if response != nil {
			response.Body.Close()
			return nil, fmt.Errorf("join server at %s: HTTP %d %s", endpoint.Host, response.StatusCode, http.StatusText(response.StatusCode))
		}
		return nil, fmt.Errorf("connect to %s: %w", endpoint.Host, err)
	}

	stopClosing := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopClosing()
	conn.SetReadLimit(4096)
	deadline, _ := ctx.Deadline()
	if err := conn.SetReadDeadline(deadline); err != nil {
		conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("set WebSocket read deadline: %w", err)
	}
	var assignment protocol.Message
	if err := conn.ReadJSON(&assignment); err != nil {
		conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("read player ID from server: %w", err)
	}
	if assignment.Action != "set_id" || assignment.ID == "" {
		conn.Close()
		return nil, fmt.Errorf("server did not assign a player ID")
	}
	if !stopClosing() {
		conn.Close()
		return nil, ctx.Err()
	}

	handlePing := conn.PingHandler()
	conn.SetPingHandler(func(data string) error {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			return err
		}
		return handlePing(data)
	})
	m := &Multiplayer{
		conn:     conn,
		id:       assignment.ID,
		host:     host,
		port:     port,
		password: password,
		done:     make(chan struct{}),
		players:  make(map[string]protocol.PlayerState),
	}
	m.wg.Add(2)
	go m.readLoop()
	go m.writeLoop()
	return m, nil
}

// InviteCode returns the credentials for this server as a shareable game invite.
func (m *Multiplayer) InviteCode(localHost string) (string, error) {
	host := m.host
	if strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback() {
		host = localHost
	}
	return invite.Encode(host, m.port, m.password)
}

func (m *Multiplayer) PlayerID() string {
	return m.id
}

// SendPosition queues the latest frame without waiting on the network.
func (m *Multiplayer) SendPosition(msg protocol.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	msg.Action = "loop"
	msg.ID = m.id
	msg.ControlSum = protocol.PositionChecksum(msg.X, msg.Y)
	m.position = msg
	m.positionChanged = true
}

// Players returns a snapshot that the game loop can read independently.
func (m *Multiplayer) Players() []protocol.PlayerState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.players) == 0 {
		return nil
	}
	players := make([]protocol.PlayerState, 0, len(m.players))
	for _, player := range m.players {
		players = append(players, player)
	}
	return players
}

// Err reports the reason for an unexpected disconnection.
func (m *Multiplayer) Err() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.err
}

// Close disconnects the player and waits for the network loops to exit.
func (m *Multiplayer) Close() {
	m.stop(nil)
	m.wg.Wait()
}

func (m *Multiplayer) stop(err error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	m.err = err
	clear(m.players)
	close(m.done)
	m.mu.Unlock()

	if err == nil {
		m.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(250*time.Millisecond))
	}
	m.conn.Close()
}

func (m *Multiplayer) readLoop() {
	defer m.wg.Done()
	for {
		if err := m.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			m.stop(fmt.Errorf("set WebSocket read deadline: %w", err))
			return
		}
		var msg protocol.Message
		if err := m.conn.ReadJSON(&msg); err != nil {
			m.stop(fmt.Errorf("read server message: %w", err))
			return
		}
		m.updatePlayer(msg)
	}
}

func (m *Multiplayer) updatePlayer(msg protocol.Message) {
	if msg.ID == "" || msg.ID == m.id {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	switch msg.Action {
	case "sync", "loop":
		m.players[msg.ID] = protocol.PlayerState{
			ID:          msg.ID,
			World:       msg.World,
			Direction:   msg.Direction,
			X:           msg.X,
			Y:           msg.Y,
			PlayerFrame: msg.PlayerFrame,
			PlayerSrcX:  msg.PlayerSrcX,
			PlayerSrcY:  msg.PlayerSrcY,
		}
	case "player_left":
		delete(m.players, msg.ID)
	}
}

func (m *Multiplayer) writeLoop() {
	defer m.wg.Done()
	positions := time.NewTicker(positionInterval)
	defer positions.Stop()
	heartbeats := time.NewTicker(heartbeatInterval)
	defer heartbeats.Stop()

	var lastPositionSent time.Time
	for {
		var msg protocol.Message
		select {
		case <-m.done:
			return
		case <-positions.C:
			var changed bool
			m.mu.Lock()
			msg, changed = m.position, m.positionChanged
			m.positionChanged = false
			m.mu.Unlock()
			if msg.Action == "" || (!changed && time.Since(lastPositionSent) < positionRefreshInterval) {
				continue
			}
			lastPositionSent = time.Now()
		case <-heartbeats.C:
			msg = protocol.Message{Action: "heartbeat", ID: m.id}
		}
		if err := m.write(msg); err != nil {
			m.stop(err)
			return
		}
	}
}

func (m *Multiplayer) write(msg protocol.Message) error {
	if err := m.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return fmt.Errorf("set WebSocket write deadline: %w", err)
	}
	if err := m.conn.WriteJSON(msg); err != nil {
		return fmt.Errorf("send server message: %w", err)
	}
	return nil
}
