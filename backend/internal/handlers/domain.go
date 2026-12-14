package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// DomainStore is everything the Phase 3 handlers need from the database. The
// real implementation is *store.Store; tests use an in-memory double.
type DomainStore interface {
	store.ProfileStore
	store.SkillStore
	store.CVStore
	store.JobStore
	store.ApplicationStore
}

// currentUser resolves the authenticated account behind the request. Callers
// only reach this point through Protect, so a missing principal is a bug; it
// is still reported as 401 rather than panicking.
func currentUser(r *http.Request) (store.User, bool) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return store.User{}, false
	}
	return principal.User, true
}

// pathID reads and validates an {id} path segment.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
			"the request refers to an invalid id")
		return 0, false
	}
	return id, true
}

// writeDomainError maps the store's sentinel errors onto the shared error
// envelope. Anything unexpected is logged with its operation and reported as a
// generic 500 so internal details never reach the client.
func writeDomainError(w http.ResponseWriter, r *http.Request, logger *slog.Logger,
	err error, notFoundMessage string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		httpx.ErrorFromRequest(w, r, http.StatusNotFound, "not_found", notFoundMessage)
	case errors.Is(err, store.ErrDuplicateApplication):
		httpx.ErrorFromRequest(w, r, http.StatusConflict, "already_applied",
			"you have already applied to this job")
	case errors.Is(err, store.ErrDuplicateCV):
		httpx.ErrorFromRequest(w, r, http.StatusConflict, "duplicate_file",
			"this file has already been uploaded")
	case errors.Is(err, store.ErrConflict):
		httpx.ErrorFromRequest(w, r, http.StatusConflict, "conflict",
			"the request conflicts with the current state")
	default:
		if logger != nil {
			logger.Error("domain request failed", slog.String("error", err.Error()))
		}
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"the request could not be completed")
	}
}

// ---------------------------------------------------------------- helpers ----

// fieldErrors is the per-field validation payload used by every write endpoint.
type fieldErrors map[string]string

func (f fieldErrors) add(key, message string) {
	if _, exists := f[key]; !exists {
		f[key] = message
	}
}

func (f fieldErrors) any() bool { return len(f) > 0 }

func writeValidation(w http.ResponseWriter, r *http.Request, fields fieldErrors) {
	httpx.ErrorWithDetails(w, http.StatusBadRequest, "validation_failed",
		"the submitted data is invalid", httpx.RequestID(r.Context()), map[string]any{
			"fields": fields,
		})
}

// truncateRunes limits free-text fields without splitting a UTF-8 rune.
func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

// cleanText collapses runs of whitespace and trims the result.
func cleanText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// cleanMultiline preserves line breaks but trims trailing whitespace.
func cleanMultiline(value string) string {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// ---------------------------------------------------------------- completion --

// completionItem is one step of the profile checklist shown to candidates.
type completionItem struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Done  bool   `json:"done"`
}

// completionResponse reports how complete a candidate profile is.
type completionResponse struct {
	Percent int              `json:"percent"`
	Items   []completionItem `json:"items"`
}

// profileCompletion derives the checklist from real data: the profile row, the
// entry counts and the uploaded CVs. Nothing here is stored, so it can never
// drift out of sync with the underlying rows.
func profileCompletion(profile store.CandidateProfile, experience, education, skills, cvs int) completionResponse {
	items := []completionItem{
		{Key: "headline", Label: "Add a headline", Done: strings.TrimSpace(profile.Headline) != ""},
		{Key: "summary", Label: "Write a professional summary", Done: len(strings.TrimSpace(profile.Summary)) >= 40},
		{Key: "location", Label: "Set your location", Done: strings.TrimSpace(profile.Location) != ""},
		{Key: "skills", Label: "Add at least 3 skills", Done: skills >= 3},
		{Key: "experience", Label: "Add a work experience entry", Done: experience >= 1},
		{Key: "education", Label: "Add an education entry", Done: education >= 1},
		{Key: "cv", Label: "Upload your CV", Done: cvs >= 1},
	}

	done := 0
	for _, item := range items {
		if item.Done {
			done++
		}
	}
	percent := 0
	if len(items) > 0 {
		percent = done * 100 / len(items)
	}
	return completionResponse{Percent: percent, Items: items}
}

// contextDone reports whether a request context has been cancelled, so
// long-running extraction loops can stop early.
func contextDone(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}
