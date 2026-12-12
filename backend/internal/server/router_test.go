package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/testutil"
)

const (
	testOrigin    = "http://localhost:5173"
	testJWTSecret = "test-secret-key-that-is-long-enough-123456"
)

// testEnv is a fully wired router with an in-memory store, so the auth tests
// exercise the real handlers, middleware, cookies and JWTs.
type testEnv struct {
	t      *testing.T
	router http.Handler
	mem    *testutil.MemStore
	tokens *auth.Manager
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	mem := testutil.NewMemStore()
	tokens := auth.NewManager([]byte(testJWTSecret), 15*time.Minute, 24*time.Hour)
	cfg := config.Config{
		Port:               "8080",
		AppEnv:             "test",
		CORSAllowedOrigins: []string{testOrigin},
		CookieSecure:       false,
	}

	return &testEnv{
		t:      t,
		mem:    mem,
		tokens: tokens,
		router: NewRouter(RouterOptions{
			Config:  cfg,
			Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
			Version: "test",
			Store:   mem,
			Tokens:  tokens,
		}),
	}
}

// newTestRouter builds the production router with a test configuration and an
// in-memory store, so the whole middleware stack is exercised for real.
func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	return newTestEnv(t).router
}

// do performs a request against the given handler. body may be nil; a non-nil
// body is marshalled as JSON. The allowed Origin is sent unless overridden, so
// state-changing requests clear the CSRF check exactly like a real frontend.
func (e *testEnv) do(method, target string, body any, headers map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if _, ok := headers["Origin"]; !ok {
		req.Header.Set("Origin", testOrigin)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

// sessionCookies extracts the session cookies from a response so follow-up
// requests can replay them the way a browser would.
func sessionCookies(rec *httptest.ResponseRecorder) []*http.Cookie {
	return rec.Result().Cookies()
}

// withCookies returns a copy of headers plus a Cookie header carrying the
// supplied session cookies.
func withCookies(headers map[string]string, cs []*http.Cookie) map[string]string {
	out := map[string]string{}
	for k, v := range headers {
		out[k] = v
	}
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, c.Name+"="+c.Value)
	}
	if len(parts) > 0 {
		out["Cookie"] = joinStrings(parts, "; ")
	}
	return out
}

func joinStrings(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += sep + p
	}
	return out
}

// do performs a request with no body against the given handler.
func do(t *testing.T, handler http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	env := &testEnv{t: t, router: handler}
	return env.do(method, target, nil, headers)
}

// postJSON performs a JSON POST with the allowed Origin, like a real frontend
// call, so it passes the CSRF check.
func postJSON(t *testing.T, handler http.Handler, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	env := &testEnv{t: t, router: handler}
	return env.do(http.MethodPost, target, body, nil)
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("response is not valid JSON: %v (%s)", err, rec.Body.String())
	}
	return payload
}

// errorEnvelope mirrors the API's structured error response.
type errorEnvelope struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()
	var body errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error envelope: %v (body: %s)", err, rec.Body.String())
	}
	return body
}

// ---------------------------------------------------------------- health ----

func TestHealthEndpoint(t *testing.T) {
	router := newTestRouter(t)

	for _, target := range []string{"/health", "/api/v1/health"} {
		t.Run(target, func(t *testing.T) {
			rec := do(t, router, http.MethodGet, target, nil)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if rec.Header().Get(RequestIDHeader) == "" {
				t.Errorf("missing %s header", RequestIDHeader)
			}

			body := decodeBody(t, rec)
			if body["status"] != "ok" {
				t.Errorf("status field = %v, want \"ok\"", body["status"])
			}
			if body["service"] != "talentorbit-api" {
				t.Errorf("service field = %v, want talentorbit-api", body["service"])
			}
		})
	}
}

func TestAPIHealthExposesAPIVersion(t *testing.T) {
	router := newTestRouter(t)
	body := decodeBody(t, do(t, router, http.MethodGet, "/api/v1/health", nil))
	if body["api_version"] != "v1" {
		t.Errorf("api_version = %v, want v1", body["api_version"])
	}
}

func TestUnknownPathReturnsStructuredNotFound(t *testing.T) {
	router := newTestRouter(t)
	rec := do(t, router, http.MethodGet, "/api/v1/nope", nil)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	body := decodeBody(t, rec)
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("missing structured error object: %s", rec.Body.String())
	}
	if errObj["code"] != "not_found" {
		t.Errorf("error.code = %v, want not_found", errObj["code"])
	}
	if errObj["message"] == nil || errObj["message"] == "" {
		t.Error("error.message must not be empty")
	}
}

func TestNonGETOnHealthReturns405(t *testing.T) {
	router := newTestRouter(t)
	// Browsers always send Origin on POST, so the request clears CSRF and
	// reaches the router's method check.
	rec := do(t, router, http.MethodPost, "/health", map[string]string{
		"Origin": testOrigin,
	})

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
		t.Errorf("Allow = %q, want GET", allow)
	}
	body := decodeBody(t, rec)
	if errObj := body["error"].(map[string]any); errObj["code"] != "method_not_allowed" {
		t.Errorf("error.code = %v, want method_not_allowed", errObj["code"])
	}
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	router := newTestRouter(t)
	rec := do(t, router, http.MethodGet, "/health", map[string]string{
		"Origin": "http://localhost:5173",
	})

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Access-Control-Allow-Origin = %q, want the requesting origin", got)
	}
	if vary := rec.Header().Get("Vary"); vary != "Origin" {
		t.Errorf("Vary = %q, want Origin", vary)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want true (session cookies)", got)
	}
}

func TestCORSBlocksUnknownOrigin(t *testing.T) {
	router := newTestRouter(t)
	rec := do(t, router, http.MethodGet, "/health", map[string]string{
		"Origin": "https://evil.example",
	})

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty for unknown origin", got)
	}
}

func TestCORSPreflight(t *testing.T) {
	router := newTestRouter(t)
	rec := do(t, router, http.MethodOptions, "/api/v1/health", map[string]string{
		"Origin":                        "http://localhost:5173",
		"Access-Control-Request-Method": "GET",
	})

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if rec.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("preflight must advertise allowed methods")
	}
}

func TestRequestIDIsEchoedAndSanitized(t *testing.T) {
	router := newTestRouter(t)

	rec := do(t, router, http.MethodGet, "/health", map[string]string{
		RequestIDHeader: "abc-123",
	})
	if got := rec.Header().Get(RequestIDHeader); got != "abc-123" {
		t.Errorf("request id = %q, want abc-123", got)
	}

	rec = do(t, router, http.MethodGet, "/health", map[string]string{
		RequestIDHeader: "bad id\nwith newline",
	})
	if got := rec.Header().Get(RequestIDHeader); got == "bad id\nwith newline" {
		t.Error("client-supplied request id must be sanitized")
	}
}

// ------------------------------------------------------------------ csrf ----

func TestCSRFRejectsStateChangingRequestWithoutOrigin(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("a@b.co", "password1"), map[string]string{
		"Origin": "", // simulate a non-browser client without Origin
	})

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := decodeError(t, rec).Error.Code; got != "csrf_failed" {
		t.Errorf("error.code = %q, want csrf_failed", got)
	}
}

func TestCSRFRejectsForeignOrigin(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("a@b.co", "password1"), map[string]string{
		"Origin": "https://evil.example",
	})

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := decodeError(t, rec).Error.Code; got != "csrf_failed" {
		t.Errorf("error.code = %q, want csrf_failed", got)
	}
}
