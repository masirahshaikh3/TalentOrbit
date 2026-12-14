package server

// Tests for the structured authentication-failure diagnostics in auth.go.
//
// They assert three things for every failure path: the request still gets the
// exact response it got before (no behaviour change), the log record carries
// the stable reason plus the request id, and no credential — token, cookie
// value or password — ever reaches the log.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/store"
	"talentorbit/backend/internal/testutil"
)

// --------------------------------------------------------- log capture -----

// capturedLog is one structured record emitted while handling a request.
type capturedLog struct {
	level   slog.Level
	message string
	attrs   map[string]string
}

// logCapture is a thread-safe sink for slog records.
type logCapture struct {
	mu      sync.Mutex
	records []capturedLog
}

func (c *logCapture) add(rec capturedLog) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.records = append(c.records, rec)
}

func (c *logCapture) snapshot() []capturedLog {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]capturedLog, len(c.records))
	copy(out, c.records)
	return out
}

// require returns the record whose "reason" attribute matches, failing the
// test when none was logged.
func (c *logCapture) require(t *testing.T, reason string) capturedLog {
	t.Helper()
	for _, rec := range c.snapshot() {
		if rec.attrs["reason"] == reason {
			return rec
		}
	}
	t.Fatalf("no log record with reason %q among %d records", reason, len(c.snapshot()))
	return capturedLog{}
}

// count returns how many records carry the given reason.
func (c *logCapture) count(reason string) int {
	n := 0
	for _, rec := range c.snapshot() {
		if rec.attrs["reason"] == reason {
			n++
		}
	}
	return n
}

// captureHandler is a minimal slog handler that keeps every record in memory.
type captureHandler struct {
	capture *logCapture
	min     slog.Level
	attrs   []slog.Attr
}

func (h *captureHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.min
}

func (h *captureHandler) Handle(_ context.Context, record slog.Record) error {
	attrs := map[string]string{}
	for _, a := range h.attrs {
		attrs[a.Key] = a.Value.String()
	}
	record.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.String()
		return true
	})
	h.capture.add(capturedLog{level: record.Level, message: record.Message, attrs: attrs})
	return nil
}

func (h *captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	merged := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	merged = append(merged, h.attrs...)
	merged = append(merged, attrs...)
	return &captureHandler{capture: h.capture, min: h.min, attrs: merged}
}

func (h *captureHandler) WithGroup(string) slog.Handler { return h }

// newLoggingEnv wires the router with a capturing auth logger. storeFor, when
// non-nil, replaces the auth store so a test can inject lookup failures.
func newLoggingEnv(t *testing.T, storeFor func(*testutil.MemStore) store.AuthStore) (*testEnv, *logCapture) {
	t.Helper()
	capture := &logCapture{}
	logger := slog.New(&captureHandler{capture: capture, min: slog.LevelDebug})
	env := newTestEnvDetailed(t, config.Config{
		Port:               "8080",
		AppEnv:             "test",
		CORSAllowedOrigins: []string{testOrigin},
		CookieSecure:       false,
	}, logger, storeFor)
	return env, capture
}

// assertNoSecrets fails the test when any captured record contains one of the
// supplied secrets (tokens, passwords) or a JWT-looking value.
func assertNoSecrets(t *testing.T, logs *logCapture, secrets ...string) {
	t.Helper()
	secrets = append(secrets, "eyJ", "to_access=", "to_refresh=")
	for _, rec := range logs.snapshot() {
		blob := rec.message
		for key, value := range rec.attrs {
			blob += " " + key + "=" + value
		}
		for _, secret := range secrets {
			if secret == "" {
				continue
			}
			if strings.Contains(blob, secret) {
				t.Errorf("log record leaked %q: %s", secret, blob)
			}
		}
	}
}

// tamperedToken flips one character of the signature segment.
func tamperedToken(t *testing.T, raw string) string {
	t.Helper()
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token shape with %d segments", len(parts))
	}
	sig := []byte(parts[2])
	if sig[0] == 'A' {
		sig[0] = 'B'
	} else {
		sig[0] = 'A'
	}
	return parts[0] + "." + parts[1] + "." + string(sig)
}

// ------------------------------------------------------ diagnostic paths ---

func TestAuthFailureLogMissingCookie(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "unauthorized" {
		t.Errorf("error.code = %q, want unauthorized", got)
	}

	entry := logs.require(t, reasonMissingCookie)
	if entry.level != slog.LevelInfo {
		t.Errorf("level = %v, want Info so the failure is visible in production logs", entry.level)
	}
	if entry.attrs["request_id"] != rec.Header().Get(RequestIDHeader) {
		t.Errorf("request_id = %q, want %q", entry.attrs["request_id"], rec.Header().Get(RequestIDHeader))
	}
	if entry.attrs["method"] != http.MethodGet || entry.attrs["path"] != "/api/v1/auth/me" {
		t.Errorf("method/path = %s %s, want GET /api/v1/auth/me", entry.attrs["method"], entry.attrs["path"])
	}
	if entry.attrs["cause"] != "" {
		t.Errorf("cause = %q, want empty for a missing cookie", entry.attrs["cause"])
	}
	if entry.message != "authentication failed" {
		t.Errorf("message = %q, want %q", entry.message, "authentication failed")
	}
}

func TestAuthFailureLogInvalidSignature(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logsig"))
	raw := cookieValue(cookies, auth.AccessTokenCookie)
	if raw == "" {
		t.Fatal("missing access cookie")
	}

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + tamperedToken(t, raw),
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "unauthorized" {
		t.Errorf("error.code = %q, want unauthorized", got)
	}

	entry := logs.require(t, reasonInvalidToken)
	if entry.attrs["cause"] != "bad_signature" {
		t.Errorf("cause = %q, want bad_signature", entry.attrs["cause"])
	}
	if entry.level != slog.LevelWarn {
		t.Errorf("level = %v, want Warn", entry.level)
	}
	assertNoSecrets(t, logs, raw)
}

func TestAuthFailureLogMalformedToken(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=not.a.valid.token",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	entry := logs.require(t, reasonInvalidToken)
	if entry.attrs["cause"] != "malformed" {
		t.Errorf("cause = %q, want malformed", entry.attrs["cause"])
	}
	assertNoSecrets(t, logs, "not.a.valid.token")
}

func TestAuthFailureLogWrongTokenType(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logtype"))

	sid := sessionIDFromCookies(t, env, cookies)
	refresh, _, err := env.tokens.Issue(auth.RefreshTokenType, sid, 1001, store.RoleCandidate)
	if err != nil {
		t.Fatalf("issue refresh token: %v", err)
	}

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + refresh,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	entry := logs.require(t, reasonInvalidToken)
	if entry.attrs["cause"] != "wrong_token_type" {
		t.Errorf("cause = %q, want wrong_token_type", entry.attrs["cause"])
	}
	assertNoSecrets(t, logs, refresh)
}

func TestAuthFailureLogExpiredToken(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logexp"))

	// Mint an expired access token for a real session id by signing with a
	// manager whose clock already moved past the expiry.
	sid := sessionIDFromCookies(t, env, cookies)
	past := auth.NewManager([]byte(testJWTSecret), -time.Minute, 24*time.Hour)
	expired, _, err := past.Issue(auth.AccessTokenType, sid, 1001, store.RoleCandidate)
	if err != nil {
		t.Fatalf("issue expired token: %v", err)
	}

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + expired,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "token_expired" {
		t.Errorf("error.code = %q, want token_expired", got)
	}

	entry := logs.require(t, reasonExpiredToken)
	if entry.level != slog.LevelInfo {
		t.Errorf("level = %v, want Info (expiry is routine lifecycle)", entry.level)
	}
	assertNoSecrets(t, logs, expired)
}

func TestAuthFailureLogMissingSession(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logrev"))

	// Revoke the session server-side, exactly like logout does.
	sid := sessionIDFromCookies(t, env, cookies)
	if err := env.mem.DeleteSession(context.Background(), sid); err != nil {
		t.Fatalf("delete session: %v", err)
	}

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "unauthorized" {
		t.Errorf("error.code = %q, want unauthorized", got)
	}

	entry := logs.require(t, reasonSessionNotFound)
	if entry.level != slog.LevelWarn {
		t.Errorf("level = %v, want Warn", entry.level)
	}
	if entry.attrs["cause"] != "" {
		t.Errorf("cause = %q, want empty for a genuinely missing session", entry.attrs["cause"])
	}
	assertNoSecrets(t, logs, cookieValue(cookies, auth.AccessTokenCookie))
}

// brokenSessionStore fails session lookups with a database-style error, the
// way a connection outage would — the log must say so instead of blaming a
// missing session, while the client still sees the same 401.
type brokenSessionStore struct{ store.AuthStore }

func (s brokenSessionStore) GetSession(context.Context, string) (store.Session, error) {
	return store.Session{}, errors.New("store: get session: connection refused")
}

func TestAuthFailureLogSessionLookupError(t *testing.T) {
	env, logs := newLoggingEnv(t, func(mem *testutil.MemStore) store.AuthStore {
		return brokenSessionStore{AuthStore: mem}
	})
	cookies := registerAndLogin(t, env, candidateRegistration("logdb"))

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	// Behaviour must not change: a failed lookup still answers 401.
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "unauthorized" {
		t.Errorf("error.code = %q, want unauthorized", got)
	}

	entry := logs.require(t, reasonSessionLookup)
	if entry.attrs["cause"] != "database_error" {
		t.Errorf("cause = %q, want database_error", entry.attrs["cause"])
	}
}

// missingUserStore loses the account row between the session check and the
// user lookup.
type missingUserStore struct{ store.AuthStore }

func (s missingUserStore) GetUserByID(context.Context, int64) (store.User, error) {
	return store.User{}, store.ErrNotFound
}

func TestAuthFailureLogMissingUser(t *testing.T) {
	env, logs := newLoggingEnv(t, func(mem *testutil.MemStore) store.AuthStore {
		return missingUserStore{AuthStore: mem}
	})
	cookies := registerAndLogin(t, env, candidateRegistration("lognouser"))

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	entry := logs.require(t, reasonUserNotFound)
	if entry.attrs["cause"] != "" {
		t.Errorf("cause = %q, want empty", entry.attrs["cause"])
	}
}

// disabledUserStore marks every account inactive, as an admin ban would.
type disabledUserStore struct{ store.AuthStore }

func (s disabledUserStore) GetUserByID(ctx context.Context, id int64) (store.User, error) {
	user, err := s.AuthStore.GetUserByID(ctx, id)
	if err != nil {
		return store.User{}, err
	}
	user.IsActive = false
	return user, nil
}

func TestAuthFailureLogInactiveUser(t *testing.T) {
	env, logs := newLoggingEnv(t, func(mem *testutil.MemStore) store.AuthStore {
		return disabledUserStore{AuthStore: mem}
	})
	cookies := registerAndLogin(t, env, candidateRegistration("logdisabled"))

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	entry := logs.require(t, reasonUserInactive)
	if entry.level != slog.LevelWarn {
		t.Errorf("level = %v, want Warn", entry.level)
	}
}

// A successful request must not produce any authentication-failure record.
func TestAuthSuccessLogsNoFailure(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logok"))

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if n := logs.count(reasonMissingCookie) + logs.count(reasonInvalidToken) +
		logs.count(reasonExpiredToken) + logs.count(reasonSessionNotFound) +
		logs.count(reasonSessionLookup) + logs.count(reasonUserNotFound) +
		logs.count(reasonUserLookup) + logs.count(reasonUserInactive) +
		logs.count(reasonUnknown); n != 0 {
		t.Errorf("logged %d authentication failures for a successful request", n)
	}
}

// The diagnostics must never echo credentials, whatever the failure path.
func TestAuthFailureLogsNeverContainSecrets(t *testing.T) {
	env, logs := newLoggingEnv(t, nil)
	cookies := registerAndLogin(t, env, candidateRegistration("logsec"))
	raw := cookieValue(cookies, auth.AccessTokenCookie)

	// Every failing shape in one sweep.
	requests := []map[string]string{
		nil, // missing cookie
		{"Cookie": auth.AccessTokenCookie + "=garbage"},
		{"Cookie": auth.AccessTokenCookie + "=" + tamperedToken(t, raw)},
	}
	for _, headers := range requests {
		if rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, headers); rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	}

	assertNoSecrets(t, logs, raw, "correct horse 9", "logsec@example.com")
}
