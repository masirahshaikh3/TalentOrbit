package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/cvfiles"
	"talentorbit/backend/internal/store"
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
	domain *testutil.MemDomain
	files  *cvfiles.Store
	tokens *auth.Manager
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return newTestEnvWithConfig(t, config.Config{
		Port:               "8080",
		AppEnv:             "test",
		CORSAllowedOrigins: []string{testOrigin},
		CookieSecure:       false,
	})
}

// newTestEnvWithConfig wires the router with an explicit configuration so a
// test can exercise a different environment — production cookie policy, for
// example — without touching the shared defaults above.
func newTestEnvWithConfig(t *testing.T, cfg config.Config) *testEnv {
	t.Helper()
	return newTestEnvDetailed(t, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
}

// newTestEnvDetailed builds the router with an explicit logger and, when
// storeFor is non-nil, a replacement auth store. That lets a test capture the
// structured authentication logs or inject store failures (a lookup outage,
// a vanished user) without touching the shared defaults above. The shared
// MemStore is always created so tests can still seed and revoke sessions.
func newTestEnvDetailed(
	t *testing.T,
	cfg config.Config,
	logger *slog.Logger,
	storeFor func(*testutil.MemStore) store.AuthStore,
) *testEnv {
	t.Helper()

	mem := testutil.NewMemStore()
	domain := testutil.NewMemDomain()
	// Joined responses (candidate names, owner names) resolve through the user
	// table, which lives in MemStore.
	domain.SetUserLookup(func(id int64) (store.User, bool) {
		user, err := mem.GetUserByID(context.Background(), id)
		return user, err == nil
	})
	// Real files in a throwaway directory: uploads then exercise genuine text
	// extraction instead of a stub.
	files, err := cvfiles.New(t.TempDir())
	if err != nil {
		t.Fatalf("create upload dir: %v", err)
	}

	var authStore store.AuthStore = mem
	if storeFor != nil {
		authStore = storeFor(mem)
	}

	tokens := auth.NewManager([]byte(testJWTSecret), 15*time.Minute, 24*time.Hour)

	return &testEnv{
		t:      t,
		mem:    mem,
		domain: domain,
		files:  files,
		tokens: tokens,
		router: NewRouter(RouterOptions{
			Config:  cfg,
			Logger:  logger,
			Version: "test",
			Store:   authStore,
			Domain:  domain,
			Files:   files,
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

// doMultipart performs a multipart/form-data request with the allowed Origin
// and the supplied session cookies, the way a browser would upload a file.
func (e *testEnv) doMultipart(method, target string, cookies []*http.Cookie,
	field, filename string, content []byte) *httptest.ResponseRecorder {
	e.t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		e.t.Fatalf("create multipart field: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		e.t.Fatalf("write multipart field: %v", err)
	}
	if err := writer.Close(); err != nil {
		e.t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(method, target, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Origin", testOrigin)
	if cookies != nil {
		req.Header.Set("Cookie", cookieHeader(cookies))
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

// cookieHeader joins cookies into a single Cookie header value.
func cookieHeader(cs []*http.Cookie) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, c.Name+"="+c.Value)
	}
	return joinStrings(parts, "; ")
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
