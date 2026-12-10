package server

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
)

// Lobby is a temporary multiplayer server started from the game.
type Lobby struct {
	Port     int
	Password string
	cancel   context.CancelFunc
	done     chan struct{}
}

// StartLobby listens on an available loopback port until ctx is canceled or the lobby is closed.
func StartLobby(ctx context.Context) (*Lobby, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var secret [24]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, fmt.Errorf("generate lobby password: %w", err)
	}
	listener, err := net.Listen("tcp4", defaultBind+":0")
	if err != nil {
		return nil, fmt.Errorf("start local lobby: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	lobby := &Lobby{
		Port:     listener.Addr().(*net.TCPAddr).Port,
		Password: base64.RawURLEncoding.EncodeToString(secret[:]),
		cancel:   cancel,
		done:     make(chan struct{}),
	}
	lobbyServer := newGameServer(serverConfig{Port: lobby.Port, Password: lobby.Password, MaxPlayers: defaultMaxPlayers})
	httpServer := http.Server{
		Handler:           lobbyServer.routes(),
		ReadHeaderTimeout: writeTimeout,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	stop := context.AfterFunc(ctx, func() { _ = httpServer.Close() })
	go func() {
		defer close(lobby.done)
		defer cancel()
		defer stop()
		_ = httpServer.Serve(listener)
	}()
	return lobby, nil
}

// Close stops the lobby and prevents new joins. It is safe to call repeatedly.
func (l *Lobby) Close() {
	l.cancel()
	<-l.done
}

// LobbyHost returns the address used by a temporary local lobby.
func LobbyHost() string {
	return defaultBind
}
