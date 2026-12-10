package server

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const onlineTestPassword = "synthetic-online-password"

func TestOnlineRejectsIncompatibleVersionWithoutAttaching(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	active, identity := onlineConnect(t, address, "Ala", "")

	for _, test := range []struct {
		name    string
		version int
		token   string
	}{
		{name: "unversioned client"},
		{name: "incompatible reconnect", version: protocol.OnlineVersion + 1, token: identity.Token},
	} {
		t.Run(test.name, func(t *testing.T) {
			conn, response, err := dialTestServer(address, onlineTestPassword)
			if err != nil {
				if response != nil {
					response.Body.Close()
				}
				t.Fatal(err)
			}
			defer conn.Close()
			sendOnline(t, conn, protocol.Message{Action: "hello", Name: "Jan", Token: test.token, Version: test.version})
			rejection := readMessage(t, conn)
			if rejection.Action != protocol.ActionVersionMismatch || rejection.Version != protocol.OnlineVersion ||
				rejection.ID != "" || rejection.Token != "" || rejection.Text == "" {
				t.Fatalf("unexpected handshake rejection: action=%q, version=%d, text=%q", rejection.Action, rejection.Version, rejection.Text)
			}
		})
	}

	sendOnline(t, active, protocol.Message{Action: "heartbeat", ClientTime: 1234})
	if reply := readOnlineAction(t, active, "heartbeat"); reply.ClientTime != 1234 {
		t.Fatal("the compatible connection stopped responding")
	}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if hub.nextPlayer != 1 || len(hub.players) != 1 || len(hub.tokens) != 1 {
		t.Fatal("an incompatible client was assigned a session")
	}
}

func TestOnlineRoomsKeepPlayAndChatSeparate(t *testing.T) {
	address, _ := onlineTestServer(t, reconnectGrace)
	assertRejected(t, address, "incorrect", http.StatusUnauthorized)
	first, firstID := onlineConnect(t, address, "Ala", "")
	second, secondID := onlineConnect(t, address, "Jan", "")
	third, thirdID := onlineConnect(t, address, "Karol", "")
	fourth, fourthID := onlineConnect(t, address, "Ola", "")
	readOnlineUntil(t, first, func(msg protocol.Message) bool {
		return msg.Action == "presence" && len(msg.Players) == 4
	})

	room := onlineJoinRoom(t, first, firstID.ID, second, secondID.ID)
	otherRoom := onlineJoinRoom(t, third, thirdID.ID, fourth, fourthID.ID)
	if room.Room == otherRoom.Room || room.Host != firstID.ID || otherRoom.Host != thirdID.ID {
		t.Fatalf("expected two independently hosted rooms, received %+v and %+v", room, otherRoom)
	}
	sendOnline(t, first, onlinePosition(room.Room, protocol.WorldLobby, 176, 128, true))
	position := readOnlineAction(t, second, "loop")
	if position.ID != firstID.ID || position.Room != room.Room || position.X != 176 || position.Y != 128 || !position.Moving || position.Seq == 0 || position.AnimationStart != position.ServerTime {
		t.Fatalf("unexpected movement update: %+v", position)
	}
	sendOnline(t, first, protocol.Message{Action: "chat", Text: "Cześć z pierwszego lobby"})
	chat := readOnlineAction(t, second, "chat")
	if chat.ID != firstID.ID || chat.Name != "Ala" || chat.Room != room.Room || chat.Text != "Cześć z pierwszego lobby" {
		t.Fatalf("unexpected chat message: %+v", chat)
	}
	if echo := readOnlineAction(t, first, "chat"); !reflect.DeepEqual(echo, chat) {
		t.Fatalf("sender chat echo = %+v, want %+v", echo, chat)
	}
	for _, conn := range []*websocket.Conn{third, fourth} {
		sendOnline(t, conn, protocol.Message{Action: "heartbeat", ClientTime: 1234})
		readOnlineUntil(t, conn, func(msg protocol.Message) bool {
			if msg.Action == "chat" || msg.Action == "loop" || (msg.Room != "" && msg.Room != otherRoom.Room) {
				t.Fatalf("message crossed room boundary: %+v", msg)
			}
			if msg.Action == "heartbeat" && (msg.ClientTime != 1234 || msg.ServerTime == 0) {
				t.Fatalf("unexpected clock response: %+v", msg)
			}
			return msg.Action == "heartbeat"
		})
	}
	practice := protocol.Message{Action: "world", World: protocol.WorldPractice}
	sendOnline(t, second, practice)
	readOnlineAction(t, second, "error")
	sendOnline(t, first, practice)
	world := readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "room" && msg.World == protocol.WorldPractice
	})
	if world.Room != room.Room || world.MusicEpoch < room.MusicEpoch || len(world.States) != 0 {
		t.Fatalf("unexpected room world update: %+v", world)
	}
	sendOnline(t, second, onlinePosition(room.Room, protocol.WorldPractice, 146, 136, false))
	if moved := readOnlineAction(t, first, "loop"); moved.World != protocol.WorldPractice || moved.Room != room.Room {
		t.Fatalf("unexpected practice position: %+v", moved)
	}
}

func TestOnlineAssignsNamesAndKeepsAnimationPhaseInSync(t *testing.T) {
	address, _ := onlineTestServer(t, reconnectGrace)
	first, firstID := onlineConnect(t, address, "", "")
	second, secondID := onlineConnect(t, address, "", "")
	if firstID.Name == secondID.Name || !strings.HasPrefix(firstID.Name, "Player ") || !strings.HasPrefix(secondID.Name, "Player ") {
		t.Fatalf("expected unique default names, got %q and %q", firstID.Name, secondID.Name)
	}
	room := onlineJoinRoom(t, first, firstID.ID, second, secondID.ID)
	position := onlinePosition(room.Room, protocol.WorldLobby, 176, 128, false)
	sendOnline(t, first, position)
	idle := readOnlineAction(t, first, "animation")
	peer := readOnlineAction(t, second, "loop")
	if idle.Moving || idle.AnimationStart == 0 || idle.AnimationStart != peer.AnimationStart || idle.Seq != peer.Seq {
		t.Fatalf("idle animation differs between sender and peer: %+v, %+v", idle, peer)
	}

	time.Sleep(messageInterval)
	position.Moving = true
	sendOnline(t, first, position)
	walking := readOnlineAction(t, first, "animation")
	peer = readOnlineAction(t, second, "loop")
	if !walking.Moving || walking.AnimationStart <= idle.AnimationStart || walking.AnimationStart != peer.AnimationStart {
		t.Fatalf("walking animation differs between sender and peer: %+v, %+v", walking, peer)
	}
	time.Sleep(messageInterval)
	sendOnline(t, first, position)
	if updated := readOnlineAction(t, second, "loop"); updated.AnimationStart != walking.AnimationStart || updated.Seq <= walking.Seq {
		t.Fatalf("continuing movement reset the animation: %+v", updated)
	}
	time.Sleep(messageInterval)
	position.Direction = 2
	sendOnline(t, first, position)
	turn := readOnlineAction(t, first, "animation")
	peer = readOnlineAction(t, second, "loop")
	if turn.Direction != 2 || turn.AnimationStart <= walking.AnimationStart || turn.AnimationStart != peer.AnimationStart || turn.Seq != peer.Seq {
		t.Fatalf("direction change did not synchronize the animation: %+v, %+v", turn, peer)
	}
}

func TestOnlineDirectedInvitationCanBeDeclined(t *testing.T) {
	address, _ := onlineTestServer(t, reconnectGrace)
	first, firstID := onlineConnect(t, address, "Ala", "")
	second, secondID := onlineConnect(t, address, "Jan", "")
	observer, _ := onlineConnect(t, address, "Ola", "")
	sendOnline(t, first, protocol.Message{Action: "invite", Target: secondID.ID})
	invite := readOnlineAction(t, second, "invite")
	if invite.ID != firstID.ID || invite.Name != firstID.Name || invite.InviteID == "" {
		t.Fatalf("unexpected invitation: %+v", invite)
	}
	readOnlineAction(t, first, "status")
	sendOnline(t, observer, protocol.Message{Action: "heartbeat", ClientTime: 1234})
	readOnlineUntil(t, observer, func(msg protocol.Message) bool {
		if msg.Action == "invite" {
			t.Fatalf("invitation reached the wrong player: %+v", msg)
		}
		return msg.Action == "heartbeat"
	})
	sendOnline(t, second, protocol.Message{Action: "decline", InviteID: invite.InviteID})
	if closed := readOnlineAction(t, second, "invite_closed"); closed.InviteID != invite.InviteID {
		t.Fatalf("unexpected invitation closure: %+v", closed)
	}
	status := readOnlineAction(t, first, "status")
	if status.Target != secondID.ID || !strings.Contains(status.Text, "declined") {
		t.Fatalf("unexpected decline status: %+v", status)
	}
	room := onlineJoinRoom(t, second, secondID.ID, first, firstID.ID)
	if room.Host != secondID.ID {
		t.Fatalf("room host = %q, want %q", room.Host, secondID.ID)
	}
}

func TestOnlineReconnectionAndRoomCleanup(t *testing.T) {
	address, hub := onlineTestServer(t, 600*time.Millisecond)
	first, identity := onlineConnect(t, address, "Ala", "")
	second, otherIdentity := onlineConnect(t, address, "Jan", "")
	room := onlineJoinRoom(t, first, identity.ID, second, otherIdentity.ID)
	sendOnline(t, first, onlinePosition(room.Room, protocol.WorldLobby, 176, 128, true))
	readOnlineAction(t, second, "loop")
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	left := readOnlineAction(t, second, "player_left")
	if left.ID != identity.ID || left.Room != room.Room {
		t.Fatalf("unexpected disconnect message: %+v", left)
	}
	readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "presence" && presenceMatches(msg.Players, identity.ID, false)
	})

	resume, resumed := onlineConnect(t, address, "Ala", identity.Token)
	if resumed.ID != identity.ID || resumed.Token != identity.Token {
		t.Fatalf("session identity changed after reconnect: %q, want %q", resumed.ID, identity.ID)
	}
	restored := readOnlineAction(t, resume, "room")
	if restored.Room != room.Room || restored.Host != room.Host || restored.MusicEpoch != room.MusicEpoch || len(restored.States) != 1 || restored.States[0].ID != identity.ID {
		t.Fatalf("room was not restored on resume: %+v", restored)
	}
	if err := resume.Close(); err != nil {
		t.Fatal(err)
	}
	readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "room" && msg.Room == room.Room && msg.Host == otherIdentity.ID && len(msg.Players) == 1
	})
	_, replacement := onlineConnect(t, address, "Ala", identity.Token)
	if replacement.ID == identity.ID {
		t.Fatalf("expired session retained ID %q", replacement.ID)
	}
	sendOnline(t, second, protocol.Message{Action: "leave"})
	readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "room" && msg.Room == ""
	})
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if len(hub.rooms) != 0 || hub.tokens[identity.Token] != nil {
		t.Fatal("expired session or empty room was retained")
	}
}

func TestOnlineNormalCloseEndsSessionImmediately(t *testing.T) {
	address, _ := onlineTestServer(t, reconnectGrace)
	first, identity := onlineConnect(t, address, "Ala", "")
	second, otherIdentity := onlineConnect(t, address, "Jan", "")
	room := onlineJoinRoom(t, first, identity.ID, second, otherIdentity.ID)
	closeMessage := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
	if err := first.WriteControl(websocket.CloseMessage, closeMessage, time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "room" && msg.Room == room.Room && msg.Host == otherIdentity.ID && len(msg.Players) == 1
	})
	readOnlineUntil(t, second, func(msg protocol.Message) bool {
		return msg.Action == "presence" && len(msg.Players) == 1 && msg.Players[0].ID == otherIdentity.ID
	})
	_, replacement := onlineConnect(t, address, "Ala", identity.Token)
	if replacement.ID == identity.ID {
		t.Fatalf("normal close retained the old session %q", replacement.ID)
	}
}

func onlineTestServer(t *testing.T, grace time.Duration) (string, *onlineHub) {
	t.Helper()
	server := newGameServer(serverConfig{Password: onlineTestPassword, MaxPlayers: 8})
	server.online.grace = grace
	listener := httptest.NewServer(server.routes())
	t.Cleanup(listener.Close)
	return "ws" + strings.TrimPrefix(listener.URL, "http") + "/online", server.online
}

func onlineConnect(t *testing.T, address, name, token string) (*websocket.Conn, protocol.Message) {
	t.Helper()
	conn, response, err := dialTestServer(address, onlineTestPassword)
	if err != nil {
		if response != nil {
			response.Body.Close()
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	sendOnline(t, conn, protocol.Message{Action: "hello", Name: name, Token: token, Version: protocol.OnlineVersion})
	identity := readMessage(t, conn)
	if identity.Action != "set_id" || identity.Version != protocol.OnlineVersion || identity.ID == "" ||
		identity.Name == "" || (name != "" && identity.Name != name) || identity.Token == "" || identity.ServerTime == 0 {
		t.Fatalf("unexpected online assignment: action=%q version=%d id=%q name=%q", identity.Action, identity.Version, identity.ID, identity.Name)
	}
	return conn, identity
}

func onlineJoinRoom(t *testing.T, from *websocket.Conn, fromID string, to *websocket.Conn, toID string) protocol.Message {
	t.Helper()
	sendOnline(t, from, protocol.Message{Action: "invite", Target: toID})
	invite := readOnlineAction(t, to, "invite")
	if invite.ID != fromID || invite.InviteID == "" {
		t.Fatalf("unexpected invite: %+v", invite)
	}
	readOnlineUntil(t, from, func(msg protocol.Message) bool {
		if msg.Action == "room" && msg.Room != "" {
			t.Fatal("room created before the invite was accepted")
		}
		return msg.Action == "status"
	})
	sendOnline(t, to, protocol.Message{Action: "accept", InviteID: invite.InviteID})
	accept := readOnlineUntil(t, to, func(msg protocol.Message) bool { return msg.Action == "room" && msg.Room != "" })
	joined := readOnlineUntil(t, from, func(msg protocol.Message) bool { return msg.Action == "room" && msg.Room != "" })
	if accept.Room != joined.Room || joined.Host != fromID || joined.MusicEpoch == 0 || len(joined.Players) != 2 || !presenceMatches(joined.Players, toID, true) {
		t.Fatalf("unexpected shared room: %+v and %+v", accept, joined)
	}
	return joined
}

func onlinePosition(room, world string, x, y float32, moving bool) protocol.Message {
	return protocol.Message{Action: "loop", Room: room, World: world, X: x, Y: y, Moving: moving, ControlSum: protocol.PositionChecksum(x, y)}
}

func sendOnline(t *testing.T, conn *websocket.Conn, message protocol.Message) {
	t.Helper()
	if err := conn.WriteJSON(message); err != nil {
		t.Fatal(err)
	}
}

func readOnlineAction(t *testing.T, conn *websocket.Conn, action string) protocol.Message {
	t.Helper()
	return readOnlineUntil(t, conn, func(msg protocol.Message) bool { return msg.Action == action })
}

func readOnlineUntil(t *testing.T, conn *websocket.Conn, match func(protocol.Message) bool) protocol.Message {
	t.Helper()
	for i := 0; i < 32; i++ {
		message := readMessage(t, conn)
		if match(message) {
			return message
		}
	}
	t.Fatal("expected online message was not received")
	return protocol.Message{}
}

func presenceMatches(roster []protocol.Presence, id string, online bool) bool {
	for _, player := range roster {
		if player.ID == id {
			return player.Online == online
		}
	}
	return false
}
