package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/ironreach/game-server/internal/config"
	"github.com/ironreach/game-server/internal/metrics"
	"github.com/ironreach/game-server/internal/network"
	"github.com/ironreach/game-server/internal/simulation"
	"github.com/ironreach/game-server/internal/store"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	metricsRegistry := metrics.New()
	redisStore := store.NewRedisStore(cfg.RedisAddr)
	defer redisStore.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	checkCtx, checkCancel := context.WithTimeout(ctx, 5*time.Second)
	if err := redisStore.Ping(checkCtx); err != nil {
		logger.Error("redis unavailable", "error", err)
		os.Exit(1)
	}
	checkCancel()

	manager := simulation.NewManager(cfg, logger, redisStore, metricsRegistry)
	manager.Start(ctx)

	server := network.NewServer(manager, logger)
	appMux := http.NewServeMux()
	server.Register(appMux)

	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.HandlerFor(metricsRegistry.Registry, promhttp.HandlerOpts{}))
	metricsMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	go func() {
		addr := ":" + cfg.MetricsPort
		logger.Info("metrics listening", "addr", addr)
		if err := http.ListenAndServe(addr, metricsMux); err != nil {
			logger.Error("metrics server stopped", "error", err)
			os.Exit(1)
		}
	}()

	addr := ":" + cfg.Port
	logger.Info("game server listening", "addr", addr)
	if err := http.ListenAndServe(addr, appMux); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
