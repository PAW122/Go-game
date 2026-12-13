package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const (
	onlineLease    = 16 * time.Second
	reconnectGrace = 50 * time.Second
	maxHandshakes  = 32
	maxNameRunes   = 24
)

type onlineHub struct {
	mu         sync.Mutex
	maxPlayers int
	grace      time.Duration
	handshakes chan struct{}
	nextPlayer uint64
	nextRoom   uint64
	nextInvite uint64
	players    map[string]*onlinePlayer
	tokens     map[string]*onlinePlayer
	rooms      map[string]*onlineRoom
	invites    map[string]*onlineInvite
}

type onlinePlayer struct {
	id, name, token        string
	room                   *onlineRoom
	session                *onlineSession
	expiration             *time.Timer
	position               protocol.PlayerState
	sequence               uint64
	lastPosition           time.Time
	lastPositionCorrection time.Time
	lastInvite             time.Time
	lastChat               time.Time
	lastHeartbeat          time.Time
	combat                 dungeonPlayerCombat
	discoveries            protocol.DungeonDiscoveries
}

type onlineSession struct {
	outgoing chan protocol.Message
	done     chan struct{}
	stopped  bool
}

func newOnlineHub(maxPlayers int) *onlineHub {
	return &onlineHub{
		maxPlayers: maxPlayers,
		grace:      reconnectGrace,
		handshakes: make(chan struct{}, maxHandshakes),
		players:    make(map[string]*onlinePlayer),
		tokens:     make(map[string]*onlinePlayer),
		rooms:      make(map[string]*onlineRoom),
		invites:    make(map[string]*onlineInvite),
	}
}

func (s *gameServer) handleOnlineConnection(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	select {
	case s.online.handshakes <- struct{}{}:
	default:
		http.Error(w, "Too many pending connections", http.StatusServiceUnavailable)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		<-s.online.handshakes
		return
	}
	defer conn.Close()
	stop := context.AfterFunc(r.Context(), func() { _ = conn.Close() })
	defer stop()
	conn.SetReadLimit(maxMessageSize)

	hello, err := readOnlineMessage(conn, writeTimeout)
	<-s.online.handshakes
	if err != nil {
		return
	}
	if hello.Action != "hello" {
		_ = writeMessage(conn, protocol.Message{Action: "error", Text: "Send hello to start an online session"})
		return
	}
	if hello.Version != protocol.OnlineVersion {
		_ = writeMessage(conn, protocol.Message{
			Action: protocol.ActionVersionMismatch, Version: protocol.OnlineVersion,
			Text: fmt.Sprintf("Incompatible multiplayer version. Client %d, server %d.", hello.Version, protocol.OnlineVersion),
		})
		return
	}
	session := &onlineSession{outgoing: make(chan protocol.Message, queueSize), done: make(chan struct{})}
	player, initial, err := s.online.attach(session, hello)
	if err != nil {
		_ = writeMessage(conn, protocol.Message{Action: "error", Text: err.Error()})
		return
	}
	defer s.online.detach(player, session)
	go writeServerMessages(conn, initial, session.outgoing, session.done)
	for {
		message, err := readOnlineMessage(conn, onlineLease)
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				s.online.logout(player, session)
			}
			return
		}
		s.online.handle(player, session, message)
	}
}

func readOnlineMessage(conn *websocket.Conn, timeout time.Duration) (protocol.Message, error) {
	var message protocol.Message
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return message, err
	}
	err := conn.ReadJSON(&message)
	return message, err
}

func (h *onlineHub) attach(session *onlineSession, hello protocol.Message) (*onlinePlayer, []protocol.Message, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	player := h.tokens[hello.Token]
	if player == nil {
		if len(h.players) >= h.maxPlayers {
			return nil, nil, errors.New("The online server is full")
		}
		name := strings.TrimSpace(hello.Name)
		if name != "" && !validText(name, maxNameRunes) {
			return nil, nil, fmt.Errorf("Enter a name of 1–%d characters", maxNameRunes)
		}
		var secret [32]byte
		if _, err := rand.Read(secret[:]); err != nil {
			return nil, nil, errors.New("Could not start an online session")
		}
		h.nextPlayer++
		if name == "" {
			name = fmt.Sprintf("Player %d", h.nextPlayer)
		}
		player = &onlinePlayer{
			id:    fmt.Sprintf("client-%d", h.nextPlayer),
			name:  name,
			token: base64.RawURLEncoding.EncodeToString(secret[:]),
		}
		h.players[player.id] = player
		h.tokens[player.token] = player
	}
	if player.expiration != nil {
		player.expiration.Stop()
		player.expiration = nil
	}
	if player.session != nil {
		player.session.stop()
	}
	player.session = session
	player.lastHeartbeat = time.Time{}
	player.lastPositionCorrection = time.Time{}
	player.combat.bowDrawAt = time.Time{}
	now := time.Now()
	initial := []protocol.Message{
		{Action: "set_id", Version: protocol.OnlineVersion, ID: player.id, Name: player.name, Token: player.token,
			ServerTime: now.UnixMilli(), Discoveries: player.dungeonDiscoverySnapshot()},
	}
	if player.room == nil {
		initial = append(initial, h.roomMessage(nil, now))
	} else {
		initial = append(initial, h.sendRoomSnapshot(player.room, player, now))
		h.scheduleDungeonCombat(player.room)
		initial = append(initial, player.room.chat...)
	}
	for _, invite := range h.invites {
		if invite.to == player {
			initial = append(initial, invite.message())
		}
	}
	h.broadcastPresence()
	return player, initial, nil
}

func (h *onlineHub) detach(player *onlinePlayer, session *onlineSession) {
	h.mu.Lock()
	defer h.mu.Unlock()

	session.stop()
	if player.session != session {
		return
	}
	player.session = nil
	player.combat.bowDrawAt = time.Time{}
	if player.position.Moving {
		player.position.Moving = false
		player.position.AnimationStart = time.Now().UnixMilli()
	}
	if player.room != nil {
		h.broadcastRoom(player.room, protocol.Message{Action: "player_left", ID: player.id, Room: player.room.id}, player)
		h.broadcastRoomSnapshot(player.room)
	}
	h.broadcastPresence()
	var expiration *time.Timer
	expiration = time.AfterFunc(h.grace, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if player.expiration != expiration {
			return
		}
		h.removePlayer(player)
	})
	player.expiration = expiration
}

func (h *onlineHub) logout(player *onlinePlayer, session *onlineSession) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if player.session == session {
		player.session = nil
		h.removePlayer(player)
	}
}

func (h *onlineHub) removePlayer(player *onlinePlayer) {
	h.leaveRoom(player)
	delete(h.players, player.id)
	delete(h.tokens, player.token)
	h.broadcastPresence()
}

func (h *onlineHub) handle(player *onlinePlayer, session *onlineSession, message protocol.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if player.session != session || session.stopped {
		return
	}
	if message.Room != "" && (player.room == nil || player.room.id != message.Room) {
		return
	}
	switch message.Action {
	case "heartbeat":
		now := time.Now()
		if now.Sub(player.lastHeartbeat) >= time.Second {
			player.lastHeartbeat = now
			player.send(protocol.Message{Action: "heartbeat", ClientTime: message.ClientTime, ServerTime: now.UnixMilli()})
		}
	case "invite":
		h.sendInvite(player, h.players[message.Target])
	case "accept", "decline":
		h.answerInvite(player, message.InviteID, message.Action == "accept")
	case "leave":
		if h.leaveRoom(player) {
			h.broadcastPresence()
		}
	case "world":
		h.setRoomWorld(player, message.World)
	case "dungeon_enter":
		h.enterDungeon(player, message.Room)
	case "dungeon_next":
		h.advanceDungeon(player, message.Room, message.World)
	case protocol.ActionDungeonPause:
		h.setDungeonPaused(player, message, time.Now())
	case protocol.ActionDungeonUse:
		h.useDungeonItem(player, message)
	case protocol.ActionDungeonBuy:
		h.buyDungeonItem(player, message)
	case protocol.ActionDungeonOpenChest:
		h.openDungeonChest(player, message)
	case protocol.ActionDungeonPickup:
		h.pickupDungeonItem(player, message)
	case protocol.ActionDungeonBowDraw, protocol.ActionDungeonBowCancel:
		if player.room != nil {
			player.setDungeonBowDraw(message, player.room.dungeonTime(time.Now()))
		}
	case "loop":
		h.updateRoomPosition(player, message)
	case "chat":
		h.sendRoomChat(player, message.Text)
	}
}

func (h *onlineHub) broadcastPresence() {
	players := make([]protocol.Presence, 0, len(h.players))
	for _, player := range h.players {
		players = append(players, player.presence())
	}
	sort.Slice(players, func(i, j int) bool { return players[i].ID < players[j].ID })
	message := protocol.Message{Action: "presence", Players: players}
	for _, player := range h.players {
		player.send(message)
	}
}

func (p *onlinePlayer) presence() protocol.Presence {
	presence := protocol.Presence{ID: p.id, Name: p.name, Online: p.session != nil && !p.session.stopped}
	if p.room != nil {
		presence.Room = p.room.id
	}
	return presence
}

func (p *onlinePlayer) send(message protocol.Message) {
	if p.session == nil || p.session.stopped {
		return
	}
	select {
	case p.session.outgoing <- message:
	default:
		p.session.stop()
	}
}

func (p *onlinePlayer) showError(text string) {
	p.send(protocol.Message{Action: "error", Text: text})
}

func (s *onlineSession) stop() {
	if !s.stopped {
		s.stopped = true
		close(s.done)
	}
}

func validText(text string, maxRunes int) bool {
	return text != "" && utf8.RuneCountInString(text) <= maxRunes && strings.IndexFunc(text, unicode.IsControl) == -1
}
