package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/httpx"
)

// RequestIDHeader is echoed back to clients so support tickets can be traced.
const RequestIDHeader = "X-Request-ID"

// withRequestID attaches a request ID to the context and echoes it on the
// response. A sane client-supplied ID is reused; anything else is replaced.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := sanitizeRequestID(r.Header.Get(RequestIDHeader))
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(httpx.WithRequestID(r.Context(), id)))
	})
}

// requestID extracts the current request ID from the context ("" if absent).
func requestID(ctx context.Context) string {
	return httpx.RequestID(ctx)
}

func newRequestID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format("150405.000000")))
	}
	return hex.EncodeToString(buf)
}

func sanitizeRequestID(v string) string {
	v = strings.TrimSpace(v)
	if len(v) == 0 || len(v) > 64 {
		return ""
	}
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '-' || r == '_' {
			continue
		}
		return ""
	}
	return v
}

// statusRecorder captures the status code and bytes written for logging.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}
	r.status = status
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// withLogging emits one structured log line per request.
func withLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			slog.String("request_id", requestID(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Int("bytes", rec.bytes),
			slog.Duration("duration", time.Since(start)),
			slog.String("remote", r.RemoteAddr),
		)
	})
}

// withRecover converts panics into a structured 500 instead of crashing the
// process, while still logging the stack trace.
func withRecover(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					slog.String("request_id", requestID(r.Context())),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Any("panic", rec),
					slog.String("stack", string(debug.Stack())),
				)
				writeInternalError(w, requestID(r.Context()))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// withCORS applies the configured development CORS policy and answers
// preflight requests. Origins outside the allow-list get no CORS headers at
// all, which makes the browser block the request.
func withCORS(cfg config.Config, next http.Handler) http.Handler {
	allowedHeaders := "Content-Type, Authorization, " + RequestIDHeader
	allowedMethods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := cfg.OriginAllowed(origin)

		if allowed && origin != "" {
			if origin == "*" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
				// Credentials (session cookies) require an exact origin echo;
				// "*" is never combined with Allow-Credentials.
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			w.Header().Set("Access-Control-Allow-Methods", allowedMethods)
			w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			w.Header().Set("Access-Control-Max-Age", "600")
		}

		// Preflight requests never reach the handlers.
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			if allowed {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			writeForbidden(w, requestID(r.Context()), "origin not allowed by CORS policy")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// safeMethods never change state and therefore need no CSRF defence.
var safeMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodOptions: true,
}

// withCSRF protects the cookie-based API against cross-site request forgery.
//
// This check is the primary CSRF layer: every state-changing request must
// carry an Origin header that is on the configured allow-list. Browsers always
// send Origin on cross-origin and same-origin POSTs, while a cross-site page
// cannot forge it, so forged requests are rejected before reaching a handler.
// That matters because production session cookies are `SameSite=None; Secure`
// (required for a separately hosted frontend to send them at all), which means
// the browser will attach them to cross-site state-changing requests — the
// Origin allow-list is what rejects those. SameSite=Lax on local development
// cookies remains a second, independent layer there.
func withCSRF(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if safeMethods[r.Method] {
			next.ServeHTTP(w, r)
			return
		}

		origin := r.Header.Get("Origin")
		if origin == "" {
			writeError(w, http.StatusForbidden, "csrf_failed",
				"missing Origin header on a state-changing request", requestID(r.Context()))
			return
		}
		if !cfg.OriginAllowed(origin) {
			writeError(w, http.StatusForbidden, "csrf_failed",
				"origin not allowed", requestID(r.Context()))
			return
		}
		next.ServeHTTP(w, r)
	})
}
