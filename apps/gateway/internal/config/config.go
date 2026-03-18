package config

import "os"

type Config struct {
	Port                   string
	MetricsPort            string
	RedisAddr              string
	GameServerWSURL        string
	MatchmakeRoomSetKey    string
	MatchmakeRoomHashPrefx string
}

func Load() Config {
	return Config{
		Port:                   env("PORT", "8080"),
		MetricsPort:            env("METRICS_PORT", "9090"),
		RedisAddr:              env("REDIS_ADDR", "localhost:6379"),
		GameServerWSURL:        env("GAME_SERVER_WS_URL", "ws://localhost:8081/ws"),
		MatchmakeRoomSetKey:    env("MATCHMAKE_ROOM_SET_KEY", "rooms:available"),
		MatchmakeRoomHashPrefx: env("MATCHMAKE_ROOM_HASH_PREFIX", "room:"),
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
