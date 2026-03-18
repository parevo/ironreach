package network

import (
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ironreach/game-server/internal/simulation"
	"github.com/ironreach/protocol"
)

type socketClient struct {
	conn   *websocket.Conn
	sendMu sync.Mutex
	closed atomic.Bool
}

func (c *socketClient) Send(payload []byte) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if c.closed.Load() {
		return nil
	}
	c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	return c.conn.WriteMessage(websocket.BinaryMessage, payload)
}

func (c *socketClient) Close() error {
	c.closed.Store(true)
	return c.conn.Close()
}

type Server struct {
	upgrader websocket.Upgrader
	manager  *simulation.Manager
	log      *slog.Logger
}

func NewServer(manager *simulation.Manager, log *slog.Logger) *Server {
	return &Server{
		manager: manager,
		log:     log,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
	}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/ws", s.handleWS)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.log.Warn("websocket upgrade failed", "error", err)
		return
	}

	client := &socketClient{conn: conn}
	conn.SetReadLimit(1 << 20)
	conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(15 * time.Second))
		return nil
	})

	_, payload, err := conn.ReadMessage()
	if err != nil {
		_ = client.Close()
		return
	}

	message, err := protocol.DecodeClientMessage(payload)
	if err != nil || message.Join == nil {
		_ = client.Send(protocol.EncodeServerMessage(protocol.ServerMessage{
			Error: &protocol.ErrorMessage{Message: "expected join request"},
		}))
		_ = client.Close()
		return
	}

	room := s.manager.SelectRoom(message.Join.RoomID)
	playerID := newID()
	accepted := room.AddPlayer(playerID, message.Join.Nickname, client)
	if err := client.Send(protocol.EncodeServerMessage(protocol.ServerMessage{JoinAccepted: &accepted})); err != nil {
		room.RemovePlayer(playerID)
		_ = client.Close()
		return
	}

	s.log.Info("player joined", "room_id", room.ID(), "player_id", playerID, "nickname", message.Join.Nickname)

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if client.closed.Load() {
				return
			}
			client.sendMu.Lock()
			err := conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(time.Second))
			client.sendMu.Unlock()
			if err != nil {
				_ = client.Close()
				return
			}
		}
	}()

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			room.RemovePlayer(playerID)
			_ = client.Close()
			return
		}
		message, err := protocol.DecodeClientMessage(payload)
		if err != nil || message.Input == nil {
			continue
		}
		room.UpdateInput(playerID, *message.Input)
	}
}

var idCounter atomic.Uint64

func newID() string {
	return "player-" + strconv64(idCounter.Add(1))
}

func strconv64(value uint64) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = digits[value%10]
		value /= 10
	}
	return string(buf[i:])
}
