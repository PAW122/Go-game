package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"game/internal/invite"
)

func TestLocalLobbyCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lobby, err := StartLobby(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lobby.Close()
	if lobby.Password == "" {
		t.Fatal("lobby did not generate a password")
	}

	code, err := invite.Encode("127.0.0.1", lobby.Port, lobby.Password)
	if err != nil {
		t.Fatal(err)
	}
	host, port, password, err := invite.Decode(code)
	if err != nil {
		t.Fatal(err)
	}
	address := fmt.Sprintf("ws://%s:%d/ws", host, port)
	assertRejected(t, address, "", http.StatusUnauthorized)
	conn, _ := connectPlayer(t, address, password)

	cancel()
	select {
	case <-lobby.done:
	case <-time.After(2 * time.Second):
		t.Fatal("lobby did not stop after cancellation")
	}
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, _, err = conn.ReadMessage()
	var networkErr net.Error
	if err == nil || (errors.As(err, &networkErr) && networkErr.Timeout()) {
		t.Fatal("client stayed connected after lobby shutdown")
	}
	probe, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), time.Second)
	if err == nil {
		probe.Close()
		t.Fatal("lobby accepted a connection after shutdown")
	}
}
