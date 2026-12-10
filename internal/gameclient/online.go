package gameclient

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const (
	onlineHeartbeat = 2 * time.Second
	onlineReadLimit = 12 * time.Second
	initialRetry    = 250 * time.Millisecond
	maxRetry        = 8 * time.Second
	maxBlend        = 100 * time.Millisecond
)

type OnlineAddress struct {
	Host     string
	Port     int
	Password string
	TLS      bool
}

type OnlineSnapshot struct {
	ID, Name, Room, Host, World string
	Online, RoomReady           bool
	Status, CommandError        string
	CommandErrorVersion         uint64
	MusicEpoch, ServerNow       int64
	RTT                         time.Duration
	Self                        protocol.PlayerState
	Players                     []protocol.PlayerState
	Presence, RoomMembers       []protocol.Presence
	Invites                     []protocol.Message
	Chat                        map[string]protocol.Message
	Dungeon                     *protocol.DungeonFloor
}

// Online maintains a resumable connection and publishes copies of its state.
type Online struct {
	cancel context.CancelFunc
	done   chan struct{}

	mu              sync.Mutex
	state           OnlineSnapshot
	connection      *websocket.Conn
	closing         bool
	commands        chan protocol.Message
	position        protocol.Message
	positionVersion uint64
	hasPosition     bool
	roomKnown       bool
	roomReceived    bool
	tracks          map[string]positionTrack
	invites         map[string]protocol.Message
	clockLocal      time.Time
	clockServer     time.Time
}

type positionTrack struct {
	fromX, fromY float32
	updated      time.Time
	duration     time.Duration
	target       protocol.PlayerState
}

type onlineUpdate struct {
	message  protocol.Message
	received time.Time
}

// StartOnline starts the background session. Network errors are reported in Snapshot.
func StartOnline(ctx context.Context, address OnlineAddress, name string) *Online {
	ctx, cancel := context.WithCancel(ctx)
	session := &Online{
		cancel:  cancel,
		done:    make(chan struct{}),
		state:   OnlineSnapshot{Name: name, Status: "Connecting..."},
		tracks:  make(map[string]positionTrack),
		invites: make(map[string]protocol.Message),
	}
	go session.run(ctx, address, name)
	return session
}

// Snapshot returns the latest roster, room state and interpolated positions.
func (o *Online) Snapshot() OnlineSnapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	now := time.Now()
	snapshot := o.state
	snapshot.RoomReady = o.state.Online && o.roomReceived
	if o.state.Dungeon != nil {
		floor := *o.state.Dungeon
		floor.Enemies = slices.Clone(floor.Enemies)
		snapshot.Dungeon = &floor
	}
	snapshot.ServerNow = now.UnixMilli()
	if !o.clockLocal.IsZero() {
		snapshot.ServerNow = o.clockServer.Add(now.Sub(o.clockLocal)).UnixMilli()
	}
	snapshot.Presence = append([]protocol.Presence(nil), o.state.Presence...)
	snapshot.RoomMembers = append([]protocol.Presence(nil), o.state.RoomMembers...)
	for _, track := range o.tracks {
		snapshot.Players = append(snapshot.Players, track.at(now))
	}
	for _, invitation := range o.invites {
		snapshot.Invites = append(snapshot.Invites, invitation)
	}
	sort.Slice(snapshot.Invites, func(i, j int) bool {
		return snapshot.Invites[i].InviteID < snapshot.Invites[j].InviteID
	})
	if len(o.state.Chat) > 0 {
		snapshot.Chat = make(map[string]protocol.Message, len(o.state.Chat))
		for id, message := range o.state.Chat {
			snapshot.Chat[id] = message
		}
	}
	return snapshot
}

// SendPosition replaces the pending location even while the server is offline.
func (o *Online) SendPosition(position protocol.Message) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if (position.Room != "" && position.Room != o.state.Room) ||
		(o.state.World != "" && position.World != o.state.World) {
		return
	}
	o.position = position
	o.positionVersion++
	o.hasPosition = true
}

func (o *Online) Invite(playerID string) bool {
	return playerID != "" && o.queue(protocol.Message{Action: "invite", Target: playerID})
}

func (o *Online) Accept(inviteID string) bool {
	return inviteID != "" && o.queue(protocol.Message{Action: "accept", InviteID: inviteID})
}

func (o *Online) Decline(inviteID string) bool {
	return inviteID != "" && o.queue(protocol.Message{Action: "decline", InviteID: inviteID})
}

func (o *Online) Leave() bool {
	return o.queue(protocol.Message{Action: "leave"})
}

func (o *Online) SetWorld(world string) bool {
	if world != protocol.WorldLobby && world != protocol.WorldPractice {
		return false
	}
	return o.queue(protocol.Message{Action: "world", World: world})
}

// EnterDungeon requests a server-generated floor for the current lobby or solo player.
func (o *Online) EnterDungeon() bool {
	return o.queue(protocol.Message{Action: "dungeon_enter"})
}

// NextDungeon asks the server to advance the current dungeon room.
func (o *Online) NextDungeon() bool {
	return o.queue(protocol.Message{Action: "dungeon_next"})
}

func (o *Online) Chat(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > protocol.MaxChatRunes {
		return false
	}
	return o.queue(protocol.Message{Action: "chat", Text: text})
}

func (o *Online) queue(message protocol.Message) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch message.Action {
	case "chat", "world", "leave":
		if !o.roomReceived || o.state.Room == "" {
			return false
		}
		message.Room = o.state.Room
	case "dungeon_enter":
		if !o.roomReceived || (o.state.Room != "" && o.state.World != protocol.WorldLobby) {
			return false
		}
		message.Room, message.World = o.state.Room, o.state.World
	case "dungeon_next":
		if !o.roomReceived || o.state.Room == "" || o.state.Dungeon == nil {
			return false
		}
		message.Room, message.World = o.state.Room, o.state.World
	}
	select {
	case o.commands <- message:
		return true
	default:
		return false
	}
}

func (o *Online) Close() {
	o.mu.Lock()
	if o.closing {
		o.mu.Unlock()
		<-o.done
		return
	}
	o.closing = true
	conn := o.connection
	o.commands = nil
	o.mu.Unlock()
	if conn != nil {
		_ = conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(250*time.Millisecond))
	}
	o.cancel()
	<-o.done
}

func (o *Online) run(ctx context.Context, address OnlineAddress, name string) {
	defer close(o.done)
	defer o.disconnected("Offline.", false)

	var sequence uint64
	var token string
	delay := initialRetry
	for ctx.Err() == nil {
		conn, assignment, helloRTT, err := connectOnline(ctx, address, name, token)
		if err == nil {
			token = assignment.Token
			connectedAt := time.Now()
			err = o.runConnection(ctx, conn, assignment, helloRTT, &sequence)
			if time.Since(connectedAt) >= onlineReadLimit {
				delay = initialRetry
			}
		}
		if ctx.Err() != nil {
			return
		}
		o.disconnected("Reconnecting. "+err.Error(), true)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		delay = min(2*delay, maxRetry)
	}
}

func (o *Online) disconnected(status string, retry bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state.Online = false
	o.state.Status = status
	o.state.Presence = nil
	o.state.RoomMembers = nil
	o.state.Chat = nil
	o.state.RTT = 0
	o.state.Self = protocol.PlayerState{}
	o.connection = nil
	o.commands = nil
	o.roomReceived = false
	clear(o.tracks)
	clear(o.invites)
	if !retry {
		o.state.Room, o.state.Host, o.state.World = "", "", ""
		o.state.MusicEpoch = 0
		o.state.Dungeon = nil
	}
}

func (o *Online) runConnection(ctx context.Context, conn *websocket.Conn, assignment protocol.Message, helloRTT time.Duration, sequence *uint64) error {
	ctx, cancel := context.WithCancel(ctx)
	stopClosing := context.AfterFunc(ctx, func() { _ = conn.Close() })
	updates := make(chan onlineUpdate, 32)
	readError := make(chan error, 1)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		readError <- readOnline(ctx, conn, updates)
	}()
	defer func() {
		cancel()
		stopClosing()
		_ = conn.Close()
		<-readerDone
	}()

	commands := make(chan protocol.Message, 32)
	o.mu.Lock()
	if o.closing {
		o.mu.Unlock()
		return context.Canceled
	}
	o.state.ID, o.state.Name = assignment.ID, assignment.Name
	o.state.Online = true
	o.state.Status = "Connected."
	o.commands = commands
	o.connection = conn
	o.updateClock(assignment.ServerTime, helloRTT, time.Now(), true)
	o.mu.Unlock()

	positions := time.NewTicker(positionInterval)
	defer positions.Stop()
	heartbeats := time.NewTicker(onlineHeartbeat)
	defer heartbeats.Stop()
	pingAt, err := pingOnline(conn)
	if err != nil {
		return err
	}
	pendingPings := map[int64]time.Time{pingAt.UnixMilli(): pingAt}

	var sentVersion uint64
	var lastPositionSent time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-readError:
			return err
		case update := <-updates:
			var sentAt time.Time
			if update.message.Action == "heartbeat" {
				sentAt = pendingPings[update.message.ClientTime]
				delete(pendingPings, update.message.ClientTime)
			}
			o.receive(update.message, update.received, sentAt)
		case message := <-commands:
			if err := writeOnline(conn, message); err != nil {
				return err
			}
		case <-heartbeats.C:
			pingAt, err = pingOnline(conn)
			if err != nil {
				return err
			}
			for timestamp, sentAt := range pendingPings {
				if pingAt.Sub(sentAt) > onlineReadLimit {
					delete(pendingPings, timestamp)
				}
			}
			pendingPings[pingAt.UnixMilli()] = pingAt
		case <-positions.C:
			refresh := time.Since(lastPositionSent) >= positionRefreshInterval
			message, version, ok := o.nextPosition(sentVersion, refresh)
			if !ok {
				continue
			}
			*sequence = *sequence + 1
			message.Seq = *sequence
			if err := writeOnline(conn, message); err != nil {
				return err
			}
			sentVersion, lastPositionSent = version, time.Now()
		}
	}
}

func (o *Online) nextPosition(sent uint64, refresh bool) (protocol.Message, uint64, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	position := o.position
	if !o.roomReceived || o.state.Room == "" || !o.hasPosition || position.World != o.state.World ||
		(position.Room != "" && position.Room != o.state.Room) ||
		(o.positionVersion == sent && !refresh) {
		return protocol.Message{}, 0, false
	}
	position.Action = "loop"
	position.Room = o.state.Room
	position.ControlSum = protocol.PositionChecksum(position.X, position.Y)
	return position, o.positionVersion, true
}

func (o *Online) receive(message protocol.Message, now, pingAt time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch message.Action {
	case "presence":
		o.state.Presence = message.Players
	case "room":
		o.updateRoom(message, now)
	case "loop", "sync":
		if o.roomReceived && message.Room == o.state.Room && message.World == o.state.World {
			o.updatePosition(protocol.PlayerState{
				ID: message.ID, World: message.World, X: message.X, Y: message.Y,
				Direction: message.Direction, PlayerFrame: message.PlayerFrame,
				PlayerSrcX: message.PlayerSrcX, PlayerSrcY: message.PlayerSrcY,
				Seq: message.Seq, ServerTime: message.ServerTime,
				Moving: message.Moving, AnimationStart: message.AnimationStart,
			}, now)
		}
	case "animation":
		if o.roomReceived && message.ID == o.state.ID && message.Room == o.state.Room &&
			message.World == o.state.World && message.Seq >= o.state.Self.Seq {
			phase := &o.state.Self
			phase.ID, phase.World, phase.Direction = message.ID, message.World, message.Direction
			phase.Moving, phase.AnimationStart, phase.ServerTime = message.Moving, message.AnimationStart, message.ServerTime
			phase.Seq = message.Seq
		}
	case "player_left":
		delete(o.tracks, message.ID)
		delete(o.state.Chat, message.ID)
	case "invite":
		if message.InviteID != "" {
			message.Players, message.States, message.Dungeon = nil, nil, nil
			o.invites[message.InviteID] = message
		}
	case "invite_closed":
		delete(o.invites, message.InviteID)
	case "status", "error":
		if message.Text != "" {
			o.state.Status = message.Text
			if message.Action == "error" {
				o.state.CommandError = message.Text
				o.state.CommandErrorVersion++
			}
		}
	case "chat":
		if o.roomReceived && message.Room == o.state.Room && message.World == o.state.World && message.ID != "" {
			if o.state.Chat == nil {
				o.state.Chat = make(map[string]protocol.Message)
			}
			message.Players, message.States, message.Dungeon = nil, nil, nil
			o.state.Chat[message.ID] = message
		}
	case "heartbeat":
		if !pingAt.IsZero() && message.ClientTime == pingAt.UnixMilli() && message.ServerTime > 0 && !now.Before(pingAt) {
			rtt := now.Sub(pingAt)
			o.state.RTT = rtt
			o.updateClock(message.ServerTime, rtt, now, false)
		}
	}
}

func (o *Online) updateRoom(message protocol.Message, now time.Time) {
	var floor *protocol.DungeonFloor
	switch message.World {
	case "", protocol.WorldLobby, protocol.WorldPractice:
	default:
		if message.Room == "" || message.Dungeon == nil || !message.Dungeon.Valid() ||
			message.World != protocol.DungeonWorld(message.Dungeon.Level) {
			o.state.Status = "The server sent an invalid dungeon map."
			o.state.CommandError = o.state.Status
			o.state.CommandErrorVersion++
			return
		}
		level := *message.Dungeon
		floor = &level
	}
	changed := o.state.Room != message.Room || o.state.World != message.World
	if changed {
		if o.roomKnown {
			o.hasPosition = false
		}
		o.state.Chat = nil
		o.state.Self = protocol.PlayerState{}
		clear(o.tracks)
	}
	o.roomKnown = true
	o.roomReceived = true
	o.state.Room, o.state.Host, o.state.World = message.Room, message.Host, message.World
	o.state.Dungeon = floor
	o.state.MusicEpoch = message.MusicEpoch
	o.state.RoomMembers = message.Players

	active := make(map[string]bool, len(message.States))
	for _, state := range message.States {
		if state.World == o.state.World {
			if state.ID == o.state.ID {
				if state.Seq >= o.state.Self.Seq {
					o.state.Self = state
				}
				continue
			}
			o.updatePosition(state, now)
			active[state.ID] = true
		}
	}
	for id := range o.tracks {
		if !active[id] {
			delete(o.tracks, id)
			delete(o.state.Chat, id)
		}
	}
}

func (o *Online) updatePosition(state protocol.PlayerState, now time.Time) {
	if state.ID == "" || state.ID == o.state.ID {
		return
	}
	previous, found := o.tracks[state.ID]
	if found && state.Seq <= previous.target.Seq {
		return
	}
	track := positionTrack{target: state, updated: now}
	if found && previous.target.World == state.World {
		current := previous.at(now)
		dx, dy := state.X-current.X, state.Y-current.Y
		if dx*dx+dy*dy <= 96*96 {
			track.fromX, track.fromY = current.X, current.Y
			track.duration = min(max(now.Sub(previous.updated), positionInterval), maxBlend)
		}
	}
	o.tracks[state.ID] = track
}

func (track positionTrack) at(now time.Time) protocol.PlayerState {
	state := track.target
	elapsed := now.Sub(track.updated)
	if track.duration > 0 && elapsed < track.duration {
		fraction := float32(max(elapsed, 0)) / float32(track.duration)
		state.X = track.fromX + (state.X-track.fromX)*fraction
		state.Y = track.fromY + (state.Y-track.fromY)*fraction
	}
	return state
}

func (o *Online) updateClock(milliseconds int64, rtt time.Duration, now time.Time, reset bool) {
	if milliseconds <= 0 {
		return
	}
	sample := time.UnixMilli(milliseconds).Add(rtt / 2)
	if !reset && !o.clockLocal.IsZero() {
		predicted := o.clockServer.Add(now.Sub(o.clockLocal))
		sample = predicted.Add(sample.Sub(predicted) / 4)
	}
	o.clockLocal, o.clockServer = now, sample
}

func connectOnline(ctx context.Context, address OnlineAddress, name, token string) (*websocket.Conn, protocol.Message, time.Duration, error) {
	host := strings.TrimSpace(address.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if address.Port < 1 || address.Port > 65535 {
		return nil, protocol.Message{}, 0, errors.New("online server port must be between 1 and 65535")
	}
	endpoint := url.URL{Scheme: "ws", Host: net.JoinHostPort(host, strconv.Itoa(address.Port)), Path: "/online"}
	if address.TLS {
		endpoint.Scheme = "wss"
	}
	request := http.Request{Header: make(http.Header)}
	if address.Password != "" {
		request.SetBasicAuth("", address.Password)
	}
	dialer := websocket.Dialer{HandshakeTimeout: connectTimeout, NetDialContext: dialLocalOnline}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	conn, response, err := dialer.DialContext(ctx, endpoint.String(), request.Header)
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
			err = fmt.Errorf("online server returned HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode))
		}
		return nil, protocol.Message{}, 0, err
	}

	stopClosing := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClosing()
	conn.SetReadLimit(256 * 1024)
	deadline, _ := ctx.Deadline()
	sentAt := time.Now()
	if err := conn.SetReadDeadline(deadline); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, err
	}
	if err := writeOnline(conn, protocol.Message{Action: "hello", Name: name, Token: token}); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, err
	}
	var assignment protocol.Message
	if err := conn.ReadJSON(&assignment); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, fmt.Errorf("read online session: %w", err)
	}
	if assignment.Action != "set_id" || assignment.ID == "" || assignment.Token == "" {
		_ = conn.Close()
		if assignment.Action == "error" && assignment.Text != "" {
			return nil, protocol.Message{}, 0, errors.New(assignment.Text)
		}
		return nil, protocol.Message{}, 0, errors.New("online server did not assign a session")
	}
	if !stopClosing() {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, ctx.Err()
	}
	return conn, assignment, time.Since(sentAt), nil
}

// Resolve once and connect to the vetted address itself, including for DNS names.
func dialLocalOnline(ctx context.Context, network, endpoint string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, err
	}
	address, err := netip.ParseAddr(host)
	addresses := []netip.Addr{address}
	if err != nil {
		addresses, err = net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
	}
	var dialError error
	dialer := net.Dialer{Timeout: time.Second}
	for _, address := range addresses {
		address = address.Unmap()
		if !address.IsLoopback() && !address.IsPrivate() {
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
		if err == nil {
			return conn, nil
		}
		dialError = err
	}
	if dialError != nil {
		return nil, dialError
	}
	return nil, errors.New("online server must use a loopback or private address")
}

func readOnline(ctx context.Context, conn *websocket.Conn, updates chan<- onlineUpdate) error {
	for {
		if err := conn.SetReadDeadline(time.Now().Add(onlineReadLimit)); err != nil {
			return err
		}
		var message protocol.Message
		if err := conn.ReadJSON(&message); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case updates <- onlineUpdate{message: message, received: time.Now()}:
		}
	}
}

func pingOnline(conn *websocket.Conn) (time.Time, error) {
	at := time.Now()
	err := writeOnline(conn, protocol.Message{Action: "heartbeat", ClientTime: at.UnixMilli()})
	return at, err
}

func writeOnline(conn *websocket.Conn, message protocol.Message) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return conn.WriteJSON(message)
}
