package simulation

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ironreach/game-server/internal/config"
	"github.com/ironreach/game-server/internal/metrics"
	"github.com/ironreach/game-server/internal/store"
)

type Manager struct {
	cfg     config.Config
	log     *slog.Logger
	store   *store.RedisStore
	metrics *metrics.Metrics
	rooms   map[string]*Room
	mu      sync.RWMutex
}

func NewManager(cfg config.Config, log *slog.Logger, redisStore *store.RedisStore, m *metrics.Metrics) *Manager {
	manager := &Manager{
		cfg:     cfg,
		log:     log,
		store:   redisStore,
		metrics: m,
		rooms:   map[string]*Room{},
	}
	manager.rooms["room-1"] = NewRoom("room-1", cfg, log, redisStore, m, cfg.WorldSeed)
	m.Rooms.Set(1)
	return manager
}

func (m *Manager) Start(ctx context.Context) {
	m.mu.RLock()
	for _, room := range m.rooms {
		go room.Run(ctx)
	}
	m.mu.RUnlock()
	go m.publishRoomsLoop(ctx)
}

func (m *Manager) SelectRoom(requestedID string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	if requestedID != "" {
		if room, ok := m.rooms[requestedID]; ok && room.PlayerCount() < m.cfg.RoomMaxPlayers {
			return room
		}
	}
	for _, room := range m.rooms {
		if room.PlayerCount() < m.cfg.RoomMaxPlayers {
			return room
		}
	}

	id := fmt.Sprintf("room-%d", len(m.rooms)+1)
	room := NewRoom(id, m.cfg, m.log, m.store, m.metrics, m.cfg.WorldSeed+int64(len(m.rooms)))
	m.rooms[id] = room
	m.metrics.Rooms.Set(float64(len(m.rooms)))
	go room.Run(context.Background())
	return room
}

func (m *Manager) publishRoomsLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.publishRooms(ctx)
		}
	}
}

func (m *Manager) publishRooms(ctx context.Context) {
	m.mu.RLock()
	rooms := make([]store.RoomHeartbeat, 0, len(m.rooms))
	for _, room := range m.rooms {
		rooms = append(rooms, store.RoomHeartbeat{
			ID:         room.ID(),
			WSURL:      m.cfg.PublicWSBaseURL,
			Players:    room.PlayerCount(),
			MaxPlayers: m.cfg.RoomMaxPlayers,
		})
	}
	m.mu.RUnlock()

	childCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if err := m.store.PublishRooms(childCtx, rooms); err != nil {
		m.log.Warn("publish rooms failed", "error", err)
	}
}
