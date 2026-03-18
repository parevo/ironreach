package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	Registry           *prometheus.Registry
	ConnectedPlayers   prometheus.Gauge
	Rooms              prometheus.Gauge
	TickDuration       prometheus.Histogram
	WorldBroadcasts    prometheus.Counter
	PlayerEliminations prometheus.Counter
}

func New() *Metrics {
	registry := prometheus.NewRegistry()
	m := &Metrics{
		Registry: registry,
		ConnectedPlayers: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "game_server_connected_players",
			Help: "Current connected players across all rooms",
		}),
		Rooms: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "game_server_rooms",
			Help: "Current active rooms",
		}),
		TickDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "game_server_tick_duration_seconds",
			Help:    "Simulation tick duration",
			Buckets: prometheus.DefBuckets,
		}),
		WorldBroadcasts: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "game_server_world_broadcasts_total",
			Help: "World update messages sent",
		}),
		PlayerEliminations: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "game_server_player_eliminations_total",
			Help: "Players removed from rooms",
		}),
	}
	registry.MustRegister(
		m.ConnectedPlayers,
		m.Rooms,
		m.TickDuration,
		m.WorldBroadcasts,
		m.PlayerEliminations,
	)
	return m
}
