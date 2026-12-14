// Package server wires the HTTP router, middleware stack and routes.
package server

import (
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/extract"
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
	Domain   handlers.DomainStore
	Files    handlers.FileStore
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
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}

	health := handlers.NewHealth(opts.Version, opts.Config.AppEnv, opts.Database, opts.Config.DBHealthTimeout)
	authHandler := handlers.NewAuth(opts.Store, opts.Tokens, opts.Config.CookieSecure, logger)
	candidate := handlers.NewCandidate(opts.Domain, opts.Files, extract.NewDictionary(), logger)
	recruiter := handlers.NewRecruiter(opts.Domain, logger)

	mux := http.NewServeMux()

	// Routes are registered as method-qualified patterns ("GET /x"), with a
	// single unqualified fallback per path that produces the API's structured
	// 405 instead of the stdlib's plain-text default.
	allowed := map[string][]string{}
	handle := func(method, pattern string, h http.Handler) {
		mux.HandleFunc(method+" "+pattern, h.ServeHTTP)
		if _, seen := allowed[pattern]; !seen {
			allowed[pattern] = []string{}
			mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
				methods := append([]string{}, allowed[pattern]...)
				sort.Strings(methods)
				w.Header().Set("Allow", strings.Join(methods, ", "))
				writeError(w, http.StatusMethodNotAllowed, "method_not_allowed",
					"only "+strings.Join(methods, ", ")+" "+pattern+" is supported",
					httpx.RequestID(r.Context()))
			})
		}
		allowed[pattern] = append(allowed[pattern], method)
	}

	// Public routes.
	handle(http.MethodGet, "/health", http.HandlerFunc(health.Liveness))
	handle(http.MethodGet, "/api/v1/health", http.HandlerFunc(health.APIHealth))
	handle(http.MethodPost, "/api/v1/auth/register", http.HandlerFunc(authHandler.Register))
	handle(http.MethodPost, "/api/v1/auth/login", http.HandlerFunc(authHandler.Login))
	handle(http.MethodPost, "/api/v1/auth/logout", http.HandlerFunc(authHandler.Logout))
	handle(http.MethodPost, "/api/v1/auth/refresh", http.HandlerFunc(authHandler.Refresh))

	// Authenticated routes, optionally restricted to an account role.
	protected := func(method, pattern string, roles []string, h http.Handler) {
		handle(method, pattern, Protect(opts.Store, opts.Tokens, logger, roles...)(h))
	}
	candidateRole := []string{store.RoleCandidate}
	recruiterRole := []string{store.RoleRecruiter}

	protected(http.MethodGet, "/api/v1/auth/me", nil, http.HandlerFunc(authHandler.Me))
	protected(http.MethodGet, "/api/v1/candidate/summary",
		candidateRole, http.HandlerFunc(authHandler.AccountSummary))
	protected(http.MethodGet, "/api/v1/recruiter/summary",
		recruiterRole, http.HandlerFunc(authHandler.AccountSummary))

	// ------------------------------------------------------------- profile --
	protected(http.MethodGet, "/api/v1/candidate/profile",
		candidateRole, http.HandlerFunc(candidate.GetProfile))
	protected(http.MethodPut, "/api/v1/candidate/profile",
		candidateRole, http.HandlerFunc(candidate.UpdateProfile))

	protected(http.MethodPost, "/api/v1/candidate/profile/experience",
		candidateRole, http.HandlerFunc(candidate.CreateExperience))
	protected(http.MethodPut, "/api/v1/candidate/profile/experience/{id}",
		candidateRole, http.HandlerFunc(candidate.UpdateExperience))
	protected(http.MethodDelete, "/api/v1/candidate/profile/experience/{id}",
		candidateRole, http.HandlerFunc(candidate.DeleteExperience))

	protected(http.MethodPost, "/api/v1/candidate/profile/education",
		candidateRole, http.HandlerFunc(candidate.CreateEducation))
	protected(http.MethodPut, "/api/v1/candidate/profile/education/{id}",
		candidateRole, http.HandlerFunc(candidate.UpdateEducation))
	protected(http.MethodDelete, "/api/v1/candidate/profile/education/{id}",
		candidateRole, http.HandlerFunc(candidate.DeleteEducation))

	// --------------------------------------------------------------- skills --
	protected(http.MethodGet, "/api/v1/candidate/skills",
		candidateRole, http.HandlerFunc(candidate.ListSkills))
	protected(http.MethodPost, "/api/v1/candidate/skills",
		candidateRole, http.HandlerFunc(candidate.AddSkill))
	protected(http.MethodPut, "/api/v1/candidate/skills/{id}",
		candidateRole, http.HandlerFunc(candidate.UpdateSkill))
	protected(http.MethodDelete, "/api/v1/candidate/skills/{id}",
		candidateRole, http.HandlerFunc(candidate.RemoveSkill))

	// ------------------------------------------------------------------ cvs --
	protected(http.MethodGet, "/api/v1/candidate/cvs",
		candidateRole, http.HandlerFunc(candidate.ListCVs))
	protected(http.MethodPost, "/api/v1/candidate/cvs",
		candidateRole, http.HandlerFunc(candidate.UploadCV))
	protected(http.MethodGet, "/api/v1/candidate/cvs/{id}",
		candidateRole, http.HandlerFunc(candidate.GetCV))
	protected(http.MethodGet, "/api/v1/candidate/cvs/{id}/download",
		candidateRole, http.HandlerFunc(candidate.DownloadCV))
	protected(http.MethodDelete, "/api/v1/candidate/cvs/{id}",
		candidateRole, http.HandlerFunc(candidate.DeleteCV))

	// ----------------------------------------------------------- job board --
	protected(http.MethodGet, "/api/v1/candidate/jobs",
		candidateRole, http.HandlerFunc(candidate.ListJobs))
	protected(http.MethodGet, "/api/v1/candidate/jobs/{id}",
		candidateRole, http.HandlerFunc(candidate.GetJob))
	protected(http.MethodPost, "/api/v1/candidate/jobs/{id}/apply",
		candidateRole, http.HandlerFunc(candidate.ApplyToJob))
	protected(http.MethodGet, "/api/v1/candidate/applications",
		candidateRole, http.HandlerFunc(candidate.ListMyApplications))
	protected(http.MethodGet, "/api/v1/candidate/dashboard",
		candidateRole, http.HandlerFunc(candidate.CandidateDashboard))

	// ------------------------------------------------------ recruiter jobs ---
	protected(http.MethodGet, "/api/v1/recruiter/jobs",
		recruiterRole, http.HandlerFunc(recruiter.ListJobs))
	protected(http.MethodPost, "/api/v1/recruiter/jobs",
		recruiterRole, http.HandlerFunc(recruiter.CreateJob))
	protected(http.MethodGet, "/api/v1/recruiter/jobs/{id}",
		recruiterRole, http.HandlerFunc(recruiter.GetJob))
	protected(http.MethodPut, "/api/v1/recruiter/jobs/{id}",
		recruiterRole, http.HandlerFunc(recruiter.UpdateJob))
	protected(http.MethodPost, "/api/v1/recruiter/jobs/{id}/publish",
		recruiterRole, http.HandlerFunc(recruiter.PublishJob))
	protected(http.MethodPost, "/api/v1/recruiter/jobs/{id}/close",
		recruiterRole, http.HandlerFunc(recruiter.CloseJob))
	protected(http.MethodGet, "/api/v1/recruiter/jobs/{id}/applications",
		recruiterRole, http.HandlerFunc(recruiter.ListJobApplications))

	// -------------------------------------------------- recruiter pipeline ---
	protected(http.MethodGet, "/api/v1/recruiter/applications",
		recruiterRole, http.HandlerFunc(recruiter.ListApplications))
	protected(http.MethodPatch, "/api/v1/recruiter/applications/{id}",
		recruiterRole, http.HandlerFunc(recruiter.UpdateApplicationStatus))
	protected(http.MethodGet, "/api/v1/recruiter/candidates",
		recruiterRole, http.HandlerFunc(recruiter.ListCandidates))
	protected(http.MethodGet, "/api/v1/recruiter/pipeline",
		recruiterRole, http.HandlerFunc(recruiter.Pipeline))
	protected(http.MethodGet, "/api/v1/recruiter/dashboard",
		recruiterRole, http.HandlerFunc(recruiter.RecruiterDashboard))

	// Optional same-origin app shell: when STATIC_DIR points at the built
	// frontend, this server also serves the UI, so the browser treats the
	// session cookies as first-party — the only arrangement mobile privacy
	// restrictions accept without user configuration. The API namespace and
	// non-GET requests keep the structured 404 exactly as before.
	var spa *spaHandler
	if dir := strings.TrimSpace(opts.Config.StaticDir); dir != "" {
		spa = newSPAHandler(dir, logger)
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if spa != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			spa.ServeHTTP(w, r)
			return
		}
		notFound(w, r)
	})

	var handler http.Handler = mux
	handler = withCSRF(opts.Config, handler)
	handler = withCORS(opts.Config, handler)
	handler = withRecover(logger, handler)
	handler = withLogging(logger, handler)
	handler = withRequestID(handler)
	return handler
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
