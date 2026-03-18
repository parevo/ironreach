package redisstore

import (
	"context"
	"errors"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type Room struct {
	ID         string
	WSURL      string
	Players    int
	MaxPlayers int
}

type Store struct {
	client     *redis.Client
	roomSetKey string
	roomPrefix string
}

func New(addr string, roomSetKey string, roomPrefix string) *Store {
	return &Store{
		client:     redis.NewClient(&redis.Options{Addr: addr}),
		roomSetKey: roomSetKey,
		roomPrefix: roomPrefix,
	}
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) FindAvailableRoom(ctx context.Context) (Room, error) {
	ids, err := s.client.ZRange(ctx, s.roomSetKey, 0, -1).Result()
	if err != nil {
		return Room{}, err
	}

	for _, id := range ids {
		room, err := s.loadRoom(ctx, id)
		if err != nil {
			continue
		}
		if room.Players < room.MaxPlayers && room.WSURL != "" {
			return room, nil
		}
	}

	return Room{}, errors.New("no available room")
}

func (s *Store) loadRoom(ctx context.Context, id string) (Room, error) {
	key := s.roomPrefix + id
	values, err := s.client.HGetAll(ctx, key).Result()
	if err != nil {
		return Room{}, err
	}
	if len(values) == 0 {
		return Room{}, errors.New("room not found")
	}

	players, err := strconv.Atoi(values["players"])
	if err != nil {
		return Room{}, err
	}

	maxPlayers, err := strconv.Atoi(values["max_players"])
	if err != nil {
		return Room{}, err
	}

	return Room{
		ID:         values["room_id"],
		WSURL:      values["ws_url"],
		Players:    players,
		MaxPlayers: maxPlayers,
	}, nil
}
