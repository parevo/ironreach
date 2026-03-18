package store

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

type RoomHeartbeat struct {
	ID         string
	WSURL      string
	Players    int
	MaxPlayers int
}

type LeaderboardEntry struct {
	PlayerID string
	Nickname string
	Mass     float64
}

func NewRedisStore(addr string) *RedisStore {
	return &RedisStore{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (s *RedisStore) Close() error {
	return s.client.Close()
}

func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *RedisStore) PublishRooms(ctx context.Context, rooms []RoomHeartbeat) error {
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, "rooms:available")
	for _, room := range rooms {
		key := fmt.Sprintf("room:%s", room.ID)
		pipe.HSet(ctx, key,
			"room_id", room.ID,
			"ws_url", room.WSURL,
			"players", strconv.Itoa(room.Players),
			"max_players", strconv.Itoa(room.MaxPlayers),
			"updated_at", strconv.FormatInt(time.Now().Unix(), 10),
		)
		pipe.ZAdd(ctx, "rooms:available", redis.Z{
			Score:  float64(room.Players),
			Member: room.ID,
		})
		pipe.Expire(ctx, key, 15*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisStore) PublishLeaderboard(ctx context.Context, entries []LeaderboardEntry) error {
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, "leaderboard:global")
	for _, entry := range entries {
		pipe.ZAdd(ctx, "leaderboard:global", redis.Z{
			Score:  entry.Mass,
			Member: fmt.Sprintf("%s|%s", entry.PlayerID, entry.Nickname),
		})
	}
	_, err := pipe.Exec(ctx)
	return err
}
