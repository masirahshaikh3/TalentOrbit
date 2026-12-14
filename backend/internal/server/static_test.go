package server

// Tests for the optional same-origin app shell (STATIC_DIR). Serving the SPA
// from the API is what makes session cookies first-party, so these tests pin
// the behaviour that mobile depends on: the shell is reachable at any client
// route, hashed assets are cached forever, the API namespace is never
// shadowed, and no path can climb out of the static directory.

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"talentorbit/backend/internal/config"
)

// writeStaticApp materialises a minimal built frontend and returns its dir.
func writeStaticApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"),
		"<!doctype html><html><body>TalentOrbit shell</body></html>")
	writeFile(t, filepath.Join(dir, "assets", "index-abc123.js"), "console.log('app')")
	writeFile(t, filepath.Join(dir, "favicon.svg"), "<svg/>")
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// newStaticEnv wires the router with STATIC_DIR pointing at dir.
func newStaticEnv(t *testing.T, dir string) *testEnv {
	t.Helper()
	return newTestEnvDetailed(t, config.Config{
		Port:               "8080",
		AppEnv:             "test",
		CORSAllowedOrigins: []string{testOrigin},
		CookieSecure:       false,
		StaticDir:          dir,
	}, discardLogger(), nil)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestStaticServesAppShellAtRootAndDeepLinks(t *testing.T) {
	env := newStaticEnv(t, writeStaticApp(t))

	for _, target := range []string{"/", "/login", "/register", "/candidate/dashboard"} {
		t.Run(target, func(t *testing.T) {
			rec := env.do(http.MethodGet, target, nil, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "TalentOrbit shell") {
				t.Errorf("body is not the app shell: %s", rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
				t.Errorf("Content-Type = %q, want text/html", ct)
			}
			// The shell must never be cached, or a redeploy would keep
			// serving the previous build.
			if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-cache") {
				t.Errorf("Cache-Control = %q, want no-cache", cc)
			}
		})
	}
}

func TestStaticServesHashedAssetsWithImmutableCache(t *testing.T) {
	env := newStaticEnv(t, writeStaticApp(t))

	rec := env.do(http.MethodGet, "/assets/index-abc123.js", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "console.log") {
		t.Errorf("unexpected asset body: %s", rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("Cache-Control = %q, want immutable for content-hashed assets", cc)
	}
}

func TestStaticNeverShadowsAPI(t *testing.T) {
	env := newStaticEnv(t, writeStaticApp(t))

	// Unknown API paths keep the structured JSON envelope, never the shell.
	rec := env.do(http.MethodGet, "/api/v1/nope", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("api status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("api Content-Type = %q, want application/json", ct)
	}
	if got := decodeError(t, rec).Error.Code; got != "not_found" {
		t.Errorf("error.code = %q, want not_found", got)
	}

	// Registered API routes still win over the shell.
	if rec := env.do(http.MethodGet, "/health", nil, nil); rec.Code != http.StatusOK {
		t.Errorf("GET /health = %d, want 200", rec.Code)
	}

	// Non-GET requests to unknown paths keep the structured 404.
	rec = env.do(http.MethodPost, "/random", map[string]string{"a": "b"}, nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("POST /random = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestStaticRejectsPathTraversal(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "dist")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFile(t, filepath.Join(dir, "index.html"), "<html>shell</html>")
	// A secret sitting *next to* the static directory must stay unreachable.
	secret := "STATIC-SECRET-MARKER"
	writeFile(t, filepath.Join(root, "secret.txt"), secret)

	env := newStaticEnv(t, dir)

	for _, target := range []string{
		"/../secret.txt",
		"/%2e%2e/secret.txt",
		"/..%2fsecret.txt",
		"/assets/../../secret.txt",
	} {
		t.Run(target, func(t *testing.T) {
			rec := env.do(http.MethodGet, target, nil, nil)
			if strings.Contains(rec.Body.String(), secret) {
				t.Fatalf("path traversal leaked the file outside STATIC_DIR (status %d)", rec.Code)
			}
			if rec.Code >= 500 {
				t.Errorf("status = %d, want a client error or the app shell", rec.Code)
			}
		})
	}
}

func TestStaticMissingShellFailsLoudlyWithoutBreakingAPI(t *testing.T) {
	// STATIC_DIR points at a directory that was never built.
	env := newStaticEnv(t, t.TempDir())

	rec := env.do(http.MethodGet, "/", nil, nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeError(t, rec).Error.Code; got != "static_not_ready" {
		t.Errorf("error.code = %q, want static_not_ready", got)
	}

	// The API itself must keep working regardless.
	if rec := env.do(http.MethodGet, "/health", nil, nil); rec.Code != http.StatusOK {
		t.Errorf("GET /health = %d, want 200", rec.Code)
	}
}

// With STATIC_DIR unset (the default) the router behaves exactly as the
// API-only build: unknown paths answer with the structured 404.
func TestStaticDisabledByDefault(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET / = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := decodeError(t, rec).Error.Code; got != "not_found" {
		t.Errorf("error.code = %q, want not_found", got)
	}
}
