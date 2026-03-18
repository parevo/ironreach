package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/ironreach/gateway/internal/config"
	"github.com/ironreach/gateway/internal/handler"
	"github.com/ironreach/gateway/internal/redisstore"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	registry := prometheus.NewRegistry()

	store := redisstore.New(cfg.RedisAddr, cfg.MatchmakeRoomSetKey, cfg.MatchmakeRoomHashPrefx)
	defer store.Close()

	api := handler.New(store, logger, cfg.GameServerWSURL, registry)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := api.CheckRedis(ctx); err != nil {
		logger.Error("redis unavailable", "error", err)
		os.Exit(1)
	}

	apiMux := http.NewServeMux()
	api.Register(apiMux)
	apiMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("access-control-allow-origin", "*")
			w.Header().Set("access-control-allow-methods", "POST, OPTIONS, GET")
			w.Header().Set("access-control-allow-headers", "content-type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	})

	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	metricsMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	go func() {
		addr := ":" + cfg.MetricsPort
		logger.Info("gateway metrics listening", "addr", addr)
		if err := http.ListenAndServe(addr, metricsMux); err != nil {
			logger.Error("metrics server stopped", "error", err)
			os.Exit(1)
		}
	}()

	addr := ":" + cfg.Port
	logger.Info("gateway listening", "addr", addr)
	if err := http.ListenAndServe(addr, apiMux); err != nil {
		logger.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}
