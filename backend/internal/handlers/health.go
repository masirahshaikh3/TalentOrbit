// Package handlers exposes the HTTP endpoints of the TalentOrbit API.
package handlers

import (
	"context"
	"net/http"
	"time"

	"talentorbit/backend/internal/httpx"
)

// DatabasePinger is the readiness probe used by the versioned health check.
// *store.Store satisfies it; tests may pass nil when no database is wired.
type DatabasePinger interface {
	Health(ctx context.Context) (time.Duration, error)
}

// Health serves the liveness endpoints:
//
//	GET /health          — process-level health (no dependencies)
//	GET /api/v1/health   — versioned API health, including the database probe
type Health struct {
	version       string
	appEnv        string
	started       time.Time
	db            DatabasePinger
	healthTimeout time.Duration
}

// NewHealth constructs the health handler. db may be nil.
func NewHealth(version, appEnv string, db DatabasePinger, healthTimeout time.Duration) *Health {
	if healthTimeout <= 0 {
		healthTimeout = 2 * time.Second
	}
	return &Health{
		version:       version,
		appEnv:        appEnv,
		started:       time.Now().UTC(),
		db:            db,
		healthTimeout: healthTimeout,
	}
}

// Liveness is the unversioned health check used by Docker and load balancers.
// It deliberately ignores the database so a restart loop cannot be triggered
// by a dependency outage.
func (h *Health) Liveness(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"service":        "talentorbit-api",
		"version":        h.version,
		"environment":    h.appEnv,
		"uptime_seconds": int(time.Since(h.started).Seconds()),
		"time":           time.Now().UTC().Format(time.RFC3339),
	})
}

// APIHealth is the versioned health check used by API clients and the
// frontend's connectivity indicator. It pings PostgreSQL with a hard timeout
// and reports 503 when the database is unreachable.
func (h *Health) APIHealth(w http.ResponseWriter, r *http.Request) {
	payload := map[string]any{
		"status":      "ok",
		"api_version": "v1",
		"service":     "talentorbit-api",
		"version":     h.version,
		"time":        time.Now().UTC().Format(time.RFC3339),
	}

	if h.db == nil {
		httpx.JSON(w, http.StatusOK, payload)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.healthTimeout)
	defer cancel()

	latency, err := h.db.Health(ctx)
	if err != nil {
		payload["status"] = "unavailable"
		payload["database"] = map[string]any{"status": "unavailable"}
		httpx.JSON(w, http.StatusServiceUnavailable, payload)
		return
	}

	payload["database"] = map[string]any{
		"status":     "ok",
		"latency_ms": float64(latency.Microseconds()) / 1000,
	}
	httpx.JSON(w, http.StatusOK, payload)
}
