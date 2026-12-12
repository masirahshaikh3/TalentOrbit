// Package server wires the HTTP router, middleware stack and routes.
package server

import (
	"log/slog"
	"net/http"
	"strings"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/handlers"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// RouterOptions carries everything the router needs to be built.
type RouterOptions struct {
	Config   config.Config
	Logger   *slog.Logger
	Version  string
	Store    store.AuthStore
	Tokens   *auth.Manager
	Database handlers.DatabasePinger
}

// NewRouter builds the fully middleware-wrapped HTTP handler.
//
// Middleware order (outermost first):
//
//	request ID → logging → panic recovery → CORS → CSRF → routes
//
// CORS sits outside CSRF so that every error response — including a CSRF
// rejection — still carries the headers a browser needs to read it.
func NewRouter(opts RouterOptions) http.Handler {
	health := handlers.NewHealth(opts.Version, opts.Config.AppEnv, opts.Database, opts.Config.DBHealthTimeout)
	authHandler := handlers.NewAuth(opts.Store, opts.Tokens, opts.Config.CookieSecure, opts.Logger)

	mux := http.NewServeMux()

	// Public routes.
	handle(mux, http.MethodGet, "/health", http.HandlerFunc(health.Liveness))
	handle(mux, http.MethodGet, "/api/v1/health", http.HandlerFunc(health.APIHealth))
	handle(mux, http.MethodPost, "/api/v1/auth/register", http.HandlerFunc(authHandler.Register))
	handle(mux, http.MethodPost, "/api/v1/auth/login", http.HandlerFunc(authHandler.Login))
	handle(mux, http.MethodPost, "/api/v1/auth/logout", http.HandlerFunc(authHandler.Logout))
	handle(mux, http.MethodPost, "/api/v1/auth/refresh", http.HandlerFunc(authHandler.Refresh))

	// Authenticated routes, optionally restricted to an account role.
	protected := func(method, pattern string, roles []string, h http.Handler) {
		handle(mux, method, pattern, Protect(opts.Store, opts.Tokens, opts.Logger, roles...)(h))
	}
	protected(http.MethodGet, "/api/v1/auth/me", nil, http.HandlerFunc(authHandler.Me))
	protected(http.MethodGet, "/api/v1/candidate/summary",
		[]string{store.RoleCandidate}, http.HandlerFunc(authHandler.AccountSummary))
	protected(http.MethodGet, "/api/v1/recruiter/summary",
		[]string{store.RoleRecruiter}, http.HandlerFunc(authHandler.AccountSummary))

	mux.HandleFunc("/", notFound)

	var handler http.Handler = mux
	handler = withCSRF(opts.Config, handler)
	handler = withCORS(opts.Config, handler)
	handler = withRecover(opts.Logger, handler)
	handler = withLogging(opts.Logger, handler)
	handler = withRequestID(handler)
	return handler
}

// handle registers a route restricted to a single HTTP method; other methods
// yield a structured 405 instead of the stdlib's plain-text default.
func handle(mux *http.ServeMux, method, pattern string, h http.Handler) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed",
				"only "+method+" is supported on "+pattern, httpx.RequestID(r.Context()))
			return
		}
		h.ServeHTTP(w, r)
	})
}

// notFound is the catch-all for unknown paths.
func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found",
		"no such endpoint: "+r.Method+" "+sanitizePath(r.URL.Path),
		httpx.RequestID(r.Context()))
}

func writeError(w http.ResponseWriter, status int, code, message, id string) {
	httpx.Error(w, status, code, message, id)
}

func writeInternalError(w http.ResponseWriter, id string) {
	// The client has usually already received headers if a handler panicked
	// mid-write; this is best-effort.
	httpx.Error(w, http.StatusInternalServerError, "internal_error",
		"an unexpected error occurred", id)
}

func writeForbidden(w http.ResponseWriter, id, message string) {
	httpx.Error(w, http.StatusForbidden, "origin_not_allowed", message, id)
}

// sanitizePath keeps untrusted path fragments out of log/error payloads.
func sanitizePath(p string) string {
	p = strings.ReplaceAll(p, "\n", "")
	p = strings.ReplaceAll(p, "\r", "")
	if len(p) > 200 {
		p = p[:200] + "…"
	}
	return p
}
