package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/ironreach/gateway/internal/redisstore"
	"github.com/prometheus/client_golang/prometheus"
)

type MatchmakeResponse struct {
	RoomID string `json:"roomId"`
	WSURL  string `json:"wsUrl"`
}

type API struct {
	store            *redisstore.Store
	log              *slog.Logger
	defaultWSURL     string
	requestsTotal    prometheus.Counter
	matchmakeLatency prometheus.Histogram
}

func New(store *redisstore.Store, log *slog.Logger, defaultWSURL string, registry *prometheus.Registry) *API {
	requestsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "gateway_matchmake_requests_total",
		Help: "Number of matchmaking requests received",
	})
	matchmakeLatency := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "gateway_matchmake_latency_seconds",
		Help:    "Matchmaking latency",
		Buckets: prometheus.DefBuckets,
	})
	registry.MustRegister(requestsTotal, matchmakeLatency)

	return &API{
		store:            store,
		log:              log,
		defaultWSURL:     defaultWSURL,
		requestsTotal:    requestsTotal,
		matchmakeLatency: matchmakeLatency,
	}
}

func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", a.healthz)
	mux.HandleFunc("/matchmake", a.matchmake)
}

func (a *API) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) matchmake(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	start := time.Now()
	a.requestsTotal.Inc()
	defer a.matchmakeLatency.Observe(time.Since(start).Seconds())

	room, err := a.store.FindAvailableRoom(r.Context())
	if err != nil {
		a.log.Warn("matchmake fallback", "error", err)
		writeJSON(w, http.StatusOK, MatchmakeResponse{
			RoomID: "room-1",
			WSURL:  a.defaultWSURL + "?roomId=room-1",
		})
		return
	}

	writeJSON(w, http.StatusOK, MatchmakeResponse{
		RoomID: room.ID,
		WSURL:  room.WSURL + "?roomId=" + room.ID,
	})
}

func (a *API) CheckRedis(ctx context.Context) error {
	return a.store.Ping(ctx)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func enableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("access-control-allow-origin", "*")
	(*w).Header().Set("access-control-allow-methods", "POST, OPTIONS, GET")
	(*w).Header().Set("access-control-allow-headers", "content-type")
}
