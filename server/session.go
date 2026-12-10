package server

import (
	"encoding/json"
	"fmt"
	"time"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const (
	messageInterval = 20 * time.Millisecond
	maxMessageSize  = 4 * 1024
	queueSize       = 256
	writeTimeout    = 5 * time.Second
	pingInterval    = 20 * time.Second
	readTimeout     = 45 * time.Second
)

type playerSession struct {
	id       string
	outgoing chan protocol.Message
	done     chan struct{}

	// These fields are guarded by gameServer.mu.
	ready      bool
	stopping   bool
	position   protocol.Message
	lastUpdate time.Time
}

func (s *gameServer) reservePlayer() *playerSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.players) >= s.config.MaxPlayers {
		return nil
	}
	s.nextID++
	player := &playerSession{
		id:       fmt.Sprintf("client-%d", s.nextID),
		outgoing: make(chan protocol.Message, queueSize),
		done:     make(chan struct{}),
	}
	s.players[player] = struct{}{}
	return player
}

func (s *gameServer) activatePlayer(player *playerSession) []protocol.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	initial := []protocol.Message{{Action: "set_id", ID: player.id}}
	for other := range s.players {
		if other.stopping || other.lastUpdate.IsZero() {
			continue
		}
		state := other.position
		state.Action = "sync"
		initial = append(initial, state)
	}
	player.ready = true
	return initial
}

func (s *gameServer) removePlayer(player *playerSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.players, player)
	player.stop()
	if player.ready {
		s.broadcast(player, protocol.Message{Action: "player_left", ID: player.id})
	}
}

func (s *gameServer) handleMessage(player *playerSession, payload []byte) {
	var message protocol.Message
	if err := json.Unmarshal(payload, &message); err != nil || message.Action != "loop" {
		return
	}
	if message.ControlSum != protocol.PositionChecksum(message.X, message.Y) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if player.stopping || now.Sub(player.lastUpdate) < messageInterval {
		return
	}
	message.ID = player.id
	player.lastUpdate = now
	player.position = message
	s.broadcast(player, message)
}

// broadcast requires gameServer.mu. Network writes happen in each player's writer.
func (s *gameServer) broadcast(sender *playerSession, message protocol.Message) {
	for player := range s.players {
		if player == sender || !player.ready || player.stopping {
			continue
		}
		select {
		case player.outgoing <- message:
		default:
			player.stop()
		}
	}
}

// stop requires gameServer.mu.
func (p *playerSession) stop() {
	if !p.stopping {
		p.stopping = true
		close(p.done)
	}
}

func (p *playerSession) writeMessages(conn *websocket.Conn, initial []protocol.Message) {
	writeServerMessages(conn, initial, p.outgoing, p.done)
}

func writeServerMessages(conn *websocket.Conn, initial []protocol.Message, outgoing <-chan protocol.Message, done <-chan struct{}) {
	defer conn.Close()
	for _, message := range initial {
		if err := writeMessage(conn, message); err != nil {
			return
		}
	}

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		default:
		}
		select {
		case <-done:
			return
		case message := <-outgoing:
			if err := writeMessage(conn, message); err != nil {
				return
			}
		case <-ticker.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout)); err != nil {
				return
			}
		}
	}
}

func writeMessage(conn *websocket.Conn, message protocol.Message) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return conn.WriteJSON(message)
}
