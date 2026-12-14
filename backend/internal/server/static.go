package server

import (
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"talentorbit/backend/internal/httpx"
)

// spaHandler serves the built single-page application from disk.
//
// It exists so the API and the UI can share one origin. Session cookies are
// then first-party, which is the only topology that survives mobile privacy
// protections without asking users to change any setting: on two hosts under
// *.onrender.com — a public-suffix domain — the cookies are cross-site, and
// Safari/iOS blocks third-party cookies outright (Chrome mobile restricts
// them too), so login succeeds but every later request arrives cookie-less.
//
// With STATIC_DIR unset the handler is not registered and behaviour is
// byte-for-byte the API-only router.
type spaHandler struct {
	dir    string
	logger *slog.Logger
}

func newSPAHandler(dir string, logger *slog.Logger) *spaHandler {
	return &spaHandler{dir: dir, logger: logger}
}

func (s *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The API namespace is never shadowed by the app shell: unknown API paths
	// keep answering with the structured JSON error envelope, not index.html.
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
		notFound(w, r)
		return
	}

	// path.Clean on a rooted path can never climb out of the static
	// directory, so the join below is traversal-safe.
	upath := path.Clean(r.URL.Path)
	target := filepath.Join(s.dir, filepath.FromSlash(upath))

	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		s.setCacheHeaders(w, upath)
		http.ServeFile(w, r, target)
		return
	}

	// Anything that is not a file is a client-side route: hand back the app
	// shell so deep links (e.g. /candidate/dashboard) survive a refresh.
	index := filepath.Join(s.dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		if s.logger != nil {
			s.logger.Error("static app shell not found",
				slog.String("dir", s.dir),
				slog.String("path", sanitizePath(r.URL.Path)),
			)
		}
		writeError(w, http.StatusInternalServerError, "static_not_ready",
			"the web application has not been built on this server",
			httpx.RequestID(r.Context()))
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, index)
}

// setCacheHeaders pins content-hashed assets for a year and asks the browser
// to revalidate everything else, so a redeploy is visible immediately.
func (s *spaHandler) setCacheHeaders(w http.ResponseWriter, upath string) {
	if strings.HasPrefix(upath, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
}
