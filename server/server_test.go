package server

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

func TestServerAdmission(t *testing.T) {
	address := startTestServer(t, serverConfig{Password: "test:password", MaxPlayers: 1})
	assertRejected(t, address, "", http.StatusUnauthorized)
	assertRejected(t, address, "incorrect", http.StatusUnauthorized)
	conn, id := connectPlayer(t, address, "test:password")
	if id == "" {
		t.Fatal("server did not assign a player ID")
	}
	assertRejected(t, address, "test:password", http.StatusServiceUnavailable)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestServerSyncAndDisconnect(t *testing.T) {
	address := startTestServer(t, serverConfig{MaxPlayers: 3})
	first, firstID := connectPlayer(t, address, "")
	second, secondID := connectPlayer(t, address, "")
	if firstID == secondID {
		t.Fatalf("two connections received ID %q", firstID)
	}
	if err := first.WriteJSON(protocol.Message{Action: "heartbeat"}); err != nil {
		t.Fatal(err)
	}
	position := protocol.Message{
		Action:      "loop",
		Direction:   3,
		X:           110.5,
		Y:           100.25,
		PlayerFrame: 2,
		PlayerSrcX:  64,
		PlayerSrcY:  96,
	}
	position.ControlSum = protocol.PositionChecksum(position.X, position.Y)
	if err := first.WriteJSON(position); err != nil {
		t.Fatal(err)
	}
	position.ID = firstID
	if got := readMessage(t, second); !reflect.DeepEqual(got, position) {
		t.Fatalf("live update = %+v, want %+v", got, position)
	}

	third, thirdID := connectPlayer(t, address, "")
	position.Action = "sync"
	if got := readMessage(t, third); !reflect.DeepEqual(got, position) {
		t.Fatalf("joining player received %+v, want %+v", got, position)
	}

	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	left := protocol.Message{Action: "player_left", ID: firstID}
	if got := readMessage(t, second); !reflect.DeepEqual(got, left) {
		t.Fatalf("disconnect update = %+v, want %+v", got, left)
	}
	if got := readMessage(t, third); !reflect.DeepEqual(got, left) {
		t.Fatalf("disconnect update = %+v, want %+v", got, left)
	}

	replacement, replacementID := connectPlayer(t, address, "")
	if replacementID == firstID || replacementID == thirdID || replacementID == secondID {
		t.Fatalf("replacement received existing ID %q", replacementID)
	}
	position.Action = "loop"
	position.ID = ""
	if err := second.WriteJSON(position); err != nil {
		t.Fatal(err)
	}
	position.ID = secondID
	if got := readMessage(t, replacement); !reflect.DeepEqual(got, position) {
		t.Fatalf("replacement received %+v, want %+v", got, position)
	}
}

func TestServerConcurrentPositionUpdates(t *testing.T) {
	const senders = 8
	address := startTestServer(t, serverConfig{MaxPlayers: senders + 1})
	observer, _ := connectPlayer(t, address, "")
	start := make(chan struct{})
	results := make(chan error, senders)
	positions := make(map[string]protocol.Message, senders)
	for i := 1; i <= senders; i++ {
		conn, id := connectPlayer(t, address, "")
		position := protocol.Message{Action: "loop", X: float32(i)}
		position.ControlSum = protocol.PositionChecksum(position.X, position.Y)
		go func(conn *websocket.Conn, update protocol.Message) {
			<-start
			results <- conn.WriteJSON(update)
		}(conn, position)
		position.ID = id
		positions[id] = position
	}
	close(start)
	for i := 0; i < senders; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < senders; i++ {
		got := readMessage(t, observer)
		if want, ok := positions[got.ID]; !ok || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected concurrent update %+v, remaining updates %+v", got, positions)
		}
		delete(positions, got.ID)
	}
}

func startTestServer(t *testing.T, config serverConfig) string {
	t.Helper()
	listener := httptest.NewServer(newGameServer(config).routes())
	t.Cleanup(listener.Close)
	return "ws" + strings.TrimPrefix(listener.URL, "http") + "/ws"
}

func assertRejected(t *testing.T, address, password string, wantStatus int) {
	t.Helper()
	conn, resp, err := dialTestServer(address, password)
	if conn != nil {
		conn.Close()
		t.Fatal("unexpectedly connected")
	}
	if err == nil || resp == nil {
		t.Fatalf("wanted HTTP %d, received response %v with error %v", wantStatus, resp, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d", resp.StatusCode, wantStatus)
	}
}

func connectPlayer(t *testing.T, address, password string) (*websocket.Conn, string) {
	t.Helper()
	conn, resp, err := dialTestServer(address, password)
	if err != nil {
		if resp != nil {
			resp.Body.Close()
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	message := readMessage(t, conn)
	if message.Action != "set_id" || message.ID == "" {
		t.Fatalf("first message = %+v, want set_id with a player ID", message)
	}
	return conn, message.ID
}

func dialTestServer(address, password string) (*websocket.Conn, *http.Response, error) {
	headers := make(http.Header)
	if password != "" {
		headers.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(":"+password)))
	}
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	return dialer.Dial(address, headers)
}

func readMessage(t *testing.T, conn *websocket.Conn) protocol.Message {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var message protocol.Message
	if err := conn.ReadJSON(&message); err != nil {
		t.Fatal(err)
	}
	return message
}
