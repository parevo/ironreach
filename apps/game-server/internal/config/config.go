package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	MetricsPort     string
	RedisAddr       string
	PublicWSBaseURL string
	RoomMaxPlayers  int
	TickRate        int
	MapWidth        int
	MapHeight       int
	TileSize        int
	WorldSeed       int64
}

func Load() Config {
	return Config{
		Port:            env("PORT", "8081"),
		MetricsPort:     env("METRICS_PORT", "9091"),
		RedisAddr:       env("REDIS_ADDR", "localhost:6379"),
		PublicWSBaseURL: env("PUBLIC_WS_BASE_URL", "ws://localhost:8081/ws"),
		RoomMaxPlayers:  envInt("ROOM_MAX_PLAYERS", 50),
		TickRate:        envInt("TICK_RATE", 20),
		MapWidth:        envInt("MAP_WIDTH", 64),
		MapHeight:       envInt("MAP_HEIGHT", 64),
		TileSize:        envInt("TILE_SIZE", 48),
		WorldSeed:       int64(envInt("WORLD_SEED", 42)),
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
