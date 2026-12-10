package gameclient

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"game/internal/protocol"
	"game/server"

	"github.com/gorilla/websocket"
)

func TestOnlineReconnectsAndResendsLatestPosition(t *testing.T) {
	const roomID = "test-room"
	const resumeToken = "test-session-token"
	nowOnServer := func() int64 { return time.Now().Add(10 * time.Second).UnixMilli() }
	musicEpoch := nowOnServer() - 1500
	var joins atomic.Int32
	hellos := make(chan protocol.Message, 2)
	connected := make(chan *websocket.Conn, 2)
	reconnect := make(chan struct{})
	replayed := make(chan protocol.Message, 1)
	stopServer := make(chan struct{})
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/online" {
			http.NotFound(w, r)
			return
		}
		attempt := joins.Add(1)
		if attempt == 2 {
			select {
			case <-reconnect:
			case <-stopServer:
				return
			}
		} else if attempt > 2 {
			http.Error(w, "Unexpected extra connection", http.StatusServiceUnavailable)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		if conn.SetReadDeadline(time.Now().Add(5*time.Second)) != nil {
			return
		}
		var hello protocol.Message
		if conn.ReadJSON(&hello) != nil {
			return
		}
		hellos <- hello
		connected <- conn

		remoteID := "first-peer"
		if attempt == 2 {
			remoteID = "new-peer"
		}
		initial := []protocol.Message{
			{Action: "set_id", ID: "local", Name: "Local", Token: resumeToken, ServerTime: nowOnServer()},
			{Action: "room", Room: roomID, World: protocol.WorldLobby, Host: "local", MusicEpoch: musicEpoch,
				States: []protocol.PlayerState{{ID: remoteID, World: protocol.WorldLobby, X: 15, Seq: 1}}},
			{Action: "loop", Room: roomID, World: protocol.WorldLobby, ID: remoteID, X: 35, Seq: 3},
			{Action: "loop", Room: roomID, World: protocol.WorldLobby, ID: remoteID, X: 20, Seq: 2},
		}
		for _, message := range initial {
			if conn.WriteJSON(message) != nil {
				return
			}
		}
		for {
			var command protocol.Message
			if conn.ReadJSON(&command) != nil {
				return
			}
			switch command.Action {
			case "heartbeat":
				time.Sleep(20 * time.Millisecond)
				response := protocol.Message{Action: "heartbeat", ServerTime: nowOnServer(), ClientTime: command.ClientTime}
				if conn.WriteJSON(response) != nil {
					return
				}
			case "loop":
				if attempt == 2 {
					select {
					case replayed <- command:
					default:
					}
				}
			}
		}
	}))
	defer server.Close()
	defer close(stopServer)

	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	session := StartOnline(context.Background(), OnlineAddress{Host: host, Port: port}, "Local")
	defer session.Close()

	waitForOnlineState(t, session, func(state OnlineSnapshot) bool {
		return state.Online && state.Room == roomID && state.RTT >= 10*time.Millisecond &&
			len(state.Players) == 1 && state.Players[0].ID == "first-peer" && state.Players[0].X == 35
	})
	if initial := <-hellos; initial.Action != "hello" || initial.Name != "Local" || initial.Token != "" {
		t.Fatal("invalid initial online handshake")
	}
	first := <-connected
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	offline := waitForOnlineState(t, session, func(state OnlineSnapshot) bool { return !state.Online })
	if offline.Room != roomID || offline.MusicEpoch != musicEpoch || len(offline.Players) != 0 {
		t.Fatal("disconnect did not preserve room metadata and clear stale players")
	}
	session.SendPosition(protocol.Message{World: protocol.WorldLobby, X: 45, Y: 55})
	session.SendPosition(protocol.Message{World: protocol.WorldLobby, X: 60, Y: 70, Moving: true})
	close(reconnect)

	resumed := waitForOnlineState(t, session, func(state OnlineSnapshot) bool {
		return state.Online && state.ID == "local" && state.RTT >= 10*time.Millisecond &&
			len(state.Players) == 1 && state.Players[0].ID == "new-peer" && state.Players[0].X == 35
	})
	if resumed.ServerNow < time.Now().Add(9*time.Second).UnixMilli() || resumed.MusicEpoch != musicEpoch {
		t.Fatal("server clock or music epoch was lost on resume")
	}
	if handshake := <-hellos; handshake.Action != "hello" || handshake.Token != resumeToken {
		t.Fatal("reconnect did not present its resume token")
	}
	select {
	case position := <-replayed:
		if position.Room != roomID || position.X != 60 || position.Y != 70 || !position.Moving ||
			position.ControlSum != protocol.PositionChecksum(60, 70) || position.Seq == 0 {
			t.Fatal("resume did not send the latest offline position")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not receive a position after resume")
	}
}

func TestOnlineInterpolationDoesNotExtrapolateOrCrossWorlds(t *testing.T) {
	session := Online{tracks: make(map[string]positionTrack)}
	start := time.Now()
	session.updatePosition(protocol.PlayerState{ID: "peer", World: protocol.WorldLobby, X: 30, Seq: 1}, start)
	at := start.Add(200 * time.Millisecond)
	session.updatePosition(protocol.PlayerState{ID: "peer", World: protocol.WorldLobby, X: 70, Seq: 2}, at)
	track := session.tracks["peer"]
	if midway := track.at(at.Add(maxBlend / 2)); midway.X != 50 {
		t.Errorf("interpolated X = %v, want 50", midway.X)
	}
	if settled := track.at(at.Add(time.Second)); settled.X != 70 {
		t.Errorf("settled X = %v, want 70", settled.X)
	}
	session.updatePosition(protocol.PlayerState{ID: "peer", World: protocol.WorldPractice, X: 24, Seq: 3}, at)
	if switched := session.tracks["peer"].at(at); switched.X != 24 || switched.World != protocol.WorldPractice {
		t.Fatal("position interpolated across a world change")
	}
}

func TestOnlineDoesNotSendPositionForAnOldRoomOrWorld(t *testing.T) {
	now := time.Now()
	session := Online{tracks: make(map[string]positionTrack)}
	session.updateRoom(protocol.Message{Room: "one", World: protocol.WorldLobby}, now)
	session.SendPosition(protocol.Message{Room: "one", World: protocol.WorldLobby, X: 45})
	session.updateRoom(protocol.Message{Room: "two", World: protocol.WorldPractice}, now)
	session.SendPosition(protocol.Message{Room: "one", World: protocol.WorldPractice, X: 60})
	session.SendPosition(protocol.Message{Room: "two", World: protocol.WorldLobby, X: 65})
	if _, _, ok := session.nextPosition(0, true); ok {
		t.Fatal("sent a stale position after changing room and world")
	}
	session.SendPosition(protocol.Message{Room: "two", World: protocol.WorldPractice, X: 70})
	if position, _, ok := session.nextPosition(0, true); !ok || position.Room != "two" || position.X != 70 {
		t.Fatal("did not send position for the current room and world")
	}
}

func TestOnlineRejectsPublicAddressWithoutDialing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, err := dialLocalOnline(ctx, "tcp", "203.0.113.1:3000")
	if conn != nil {
		conn.Close()
	}
	if err == nil || err.Error() != "online server must use a loopback or private address" {
		t.Fatalf("unexpected result for a public address: %v", err)
	}
}

func TestTwoOnlineClientsShareRoomOverLocalServer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lobby, err := server.StartLobby(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lobby.Close()
	address := OnlineAddress{Host: "127.0.0.1", Port: lobby.Port, Password: lobby.Password}
	first := StartOnline(ctx, address, "Ada")
	defer first.Close()
	second := StartOnline(ctx, address, "Jan")
	defer second.Close()
	available := func(state OnlineSnapshot) bool { return state.Online && len(state.Presence) == 2 }
	firstID := waitForOnlineState(t, first, available).ID
	secondID := waitForOnlineState(t, second, available).ID
	if !first.Invite(secondID) {
		t.Fatal("could not queue invite")
	}
	invitation := waitForOnlineState(t, second, func(state OnlineSnapshot) bool { return len(state.Invites) == 1 }).Invites[0]
	if invitation.ID != firstID || !second.Accept(invitation.InviteID) {
		t.Fatal("could not accept invite from the first player")
	}
	inRoom := func(state OnlineSnapshot) bool { return state.Room != "" && len(state.RoomMembers) == 2 }
	firstRoom := waitForOnlineState(t, first, inRoom)
	secondRoom := waitForOnlineState(t, second, inRoom)
	if firstRoom.Room != secondRoom.Room || firstRoom.Host != firstID || firstRoom.MusicEpoch == 0 ||
		firstRoom.MusicEpoch != secondRoom.MusicEpoch || firstRoom.World != protocol.WorldLobby {
		t.Fatal("clients received inconsistent initial room, host, or music state")
	}

	first.SendPosition(protocol.Message{World: protocol.WorldLobby, X: 45, Y: 55, Moving: true})
	movement := waitForOnlineState(t, second, func(state OnlineSnapshot) bool {
		return len(state.Players) == 1 && state.Players[0].ID == firstID && state.Players[0].X == 45 &&
			state.Players[0].Moving && state.Players[0].AnimationStart > 0
	}).Players[0]
	ownMovement := waitForOnlineState(t, first, func(state OnlineSnapshot) bool {
		return state.Self.Moving && state.Self.AnimationStart > 0
	}).Self
	if ownMovement.AnimationStart != movement.AnimationStart {
		t.Fatal("local and remote movement phases have different server times")
	}
	first.SendPosition(protocol.Message{World: protocol.WorldLobby, X: 45, Y: 55})
	ownIdle := waitForOnlineState(t, first, func(state OnlineSnapshot) bool {
		return !state.Self.Moving && state.Self.Seq > ownMovement.Seq && state.Self.AnimationStart > 0
	}).Self
	remoteIdle := waitForOnlineState(t, second, func(state OnlineSnapshot) bool {
		return len(state.Players) == 1 && !state.Players[0].Moving && state.Players[0].Seq >= ownIdle.Seq
	}).Players[0]
	if ownIdle.AnimationStart != remoteIdle.AnimationStart {
		t.Fatal("local and remote idle phases have different server times")
	}
	if !first.Chat("Cześć!") {
		t.Fatal("could not queue chat")
	}
	receivedChat := func(state OnlineSnapshot) bool { return state.Chat[firstID].Text == "Cześć!" }
	echo := waitForOnlineState(t, first, receivedChat).Chat[firstID]
	remote := waitForOnlineState(t, second, receivedChat).Chat[firstID]
	if echo.ServerTime <= 0 || echo.ServerTime != remote.ServerTime {
		t.Fatal("chat reached the clients with different server times")
	}

	if !first.SetWorld(protocol.WorldPractice) {
		t.Fatal("could not queue world change")
	}
	inPractice := func(state OnlineSnapshot) bool { return state.World == protocol.WorldPractice }
	if self := waitForOnlineState(t, first, inPractice).Self; self != (protocol.PlayerState{}) {
		t.Fatal("old local animation phase remained after switching worlds")
	}
	practice := waitForOnlineState(t, second, inPractice)
	if len(practice.Players) != 0 || len(practice.Chat) != 0 {
		t.Fatal("old world data remained after switching rooms")
	}
	first.SendPosition(protocol.Message{World: protocol.WorldLobby, X: 75})
	first.SendPosition(protocol.Message{World: protocol.WorldPractice, X: 15, Y: 22})
	waitForOnlineState(t, second, func(state OnlineSnapshot) bool {
		return len(state.Players) == 1 && state.Players[0].World == protocol.WorldPractice && state.Players[0].X == 15
	})
	if !second.Leave() {
		t.Fatal("could not queue leaving the room")
	}
	waitForOnlineState(t, second, func(state OnlineSnapshot) bool { return state.Room == "" })
	waitForOnlineState(t, first, func(state OnlineSnapshot) bool { return len(state.RoomMembers) == 1 })
	second.Close()
	waitForOnlineState(t, first, func(state OnlineSnapshot) bool { return len(state.Presence) == 1 })
}

func waitForOnlineState(t *testing.T, session *Online, ready func(OnlineSnapshot) bool) OnlineSnapshot {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		snapshot := session.Snapshot()
		if ready(snapshot) {
			return snapshot
		}
		if time.Now().After(deadline) {
			t.Fatalf("online state did not converge (status %q, room %q, RTT %v, players %+v)",
				snapshot.Status, snapshot.Room, snapshot.RTT, snapshot.Players)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
