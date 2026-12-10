package gameclient

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

func TestConnectContextCancelsWhileWaitingForID(t *testing.T) {
	upgraded := make(chan struct{})
	closed := make(chan struct{})
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer close(closed)
		defer conn.Close()
		close(upgraded)
		conn.ReadMessage()
	}))
	defer server.Close()
	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		session, err := ConnectContext(ctx, host, port, "")
		if session != nil {
			session.Close()
		}
		result <- err
	}()
	select {
	case <-upgraded:
	case <-time.After(3 * time.Second):
		t.Fatal("client did not upgrade to WebSocket")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("want context cancellation, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("client still waited for a player ID after cancellation")
	}
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not observe the closed connection")
	}
}

func TestMultiplayerPositionAndDeparture(t *testing.T) {
	const password = "test-password"
	upgrader := websocket.Upgrader{}
	positions := make(chan protocol.Message, 1)
	depart := make(chan struct{})
	disconnect := make(chan struct{})
	done := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws" {
			http.NotFound(w, r)
			return
		}
		username, receivedPassword, ok := r.BasicAuth()
		if !ok || username != "" || receivedPassword != password {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for _, msg := range []protocol.Message{
			{Action: "set_id", ID: "local"},
			{Action: "sync", ID: "local"},
			{Action: "sync", ID: "remote", World: protocol.WorldLobby, X: 15, PlayerSrcY: 48},
		} {
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
		}

		var position protocol.Message
		if err := conn.ReadJSON(&position); err != nil {
			return
		}
		positions <- position

		select {
		case <-depart:
			if err := conn.WriteJSON(protocol.Message{Action: "player_left", ID: "remote"}); err != nil {
				return
			}
		case <-done:
			return
		}
		select {
		case <-disconnect:
		case <-done:
		}
	}))
	defer server.Close()
	defer close(done)

	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	if rejected, err := Connect(host, port, "incorrect"); err == nil {
		rejected.Close()
		t.Fatal("joined with incorrect password")
	} else if !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("unexpected join error: %v", err)
	}

	client, err := Connect(host, port, password)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	const timeout = 3 * time.Second
	waitFor := func(description string, check func() bool) {
		t.Helper()
		deadline := time.Now().Add(timeout)
		for !check() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", description)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	waitFor("remote player snapshot", func() bool {
		players := client.Players()
		return len(players) == 1 && players[0].ID == "remote" && players[0].World == protocol.WorldLobby &&
			players[0].X == 15 && players[0].PlayerSrcY == 48
	})

	position := protocol.Message{World: protocol.WorldPractice, X: 24, Y: 40, Direction: 1, PlayerFrame: 2, PlayerSrcX: 96, PlayerSrcY: 48}
	client.SendPosition(position)
	position.ID = "local"
	position.Action = "loop"
	position.ControlSum = protocol.PositionChecksum(position.X, position.Y)

	select {
	case got := <-positions:
		if !reflect.DeepEqual(got, position) {
			t.Fatalf("server received %+v, want %+v", got, position)
		}
	case <-time.After(timeout):
		t.Fatal("server did not receive player position")
	}

	close(depart)
	waitFor("remote player departure", func() bool { return len(client.Players()) == 0 })
	close(disconnect)
	waitFor("disconnect error", func() bool { return client.Err() != nil })
}
