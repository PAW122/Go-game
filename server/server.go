package server

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type gameServer struct {
	config   serverConfig
	upgrader websocket.Upgrader
	mu       sync.Mutex
	nextID   uint64
	players  map[*playerSession]struct{}
	online   *onlineHub
}

// StartServer loads the configuration and serves multiplayer WebSocket connections.
func StartServer(configPath string) error {
	config, err := loadConfig(configPath)
	if err != nil {
		return err
	}
	address := net.JoinHostPort(config.Bind, strconv.Itoa(config.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	log.Printf("WebSocket server listening on %s", listener.Addr())
	httpServer := http.Server{
		Handler:           newGameServer(config).routes(),
		ReadHeaderTimeout: writeTimeout,
	}
	return httpServer.Serve(listener)
}

func newGameServer(config serverConfig) *gameServer {
	return &gameServer{
		config:   config,
		upgrader: websocket.Upgrader{HandshakeTimeout: writeTimeout},
		players:  make(map[*playerSession]struct{}),
		online:   newOnlineHub(config.MaxPlayers),
	}
}

func (s *gameServer) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleConnection)
	mux.HandleFunc("/online", s.handleOnlineConnection)
	return mux
}

func (s *gameServer) authorize(w http.ResponseWriter, r *http.Request) bool {
	if s.config.Password != "" {
		_, password, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(password), []byte(s.config.Password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Game server"`)
			http.Error(w, "Invalid server password", http.StatusUnauthorized)
			return false
		}
	}
	return true
}

func (s *gameServer) handleConnection(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}

	player := s.reservePlayer()
	if player == nil {
		http.Error(w, "Server is full", http.StatusServiceUnavailable)
		return
	}
	defer s.removePlayer(player)

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	stop := context.AfterFunc(r.Context(), func() { _ = conn.Close() })
	defer stop()

	conn.SetReadLimit(maxMessageSize)
	if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return
	}
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(readTimeout))
	})

	initial := s.activatePlayer(player)
	go player.writeMessages(conn, initial)
	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			return
		}
		if messageType == websocket.TextMessage {
			s.handleMessage(player, payload)
		}
	}
}
