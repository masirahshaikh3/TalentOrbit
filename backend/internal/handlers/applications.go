package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// maxCoverNoteLen bounds the note a candidate attaches to an application.
const maxCoverNoteLen = 2000

type applicationView struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	CoverNote string `json:"cover_note"`
	AppliedAt string `json:"applied_at"`
	UpdatedAt string `json:"updated_at"`

	JobID       int64  `json:"job_id"`
	JobTitle    string `json:"job_title"`
	JobCompany  string `json:"job_company"`
	JobLocation string `json:"job_location"`
	JobStatus   string `json:"job_status"`

	CandidateID    int64  `json:"candidate_id"`
	CandidateName  string `json:"candidate_name"`
	CandidateEmail string `json:"candidate_email"`

	CVID   *int64 `json:"cv_id"`
	CVName string `json:"cv_name"`

	Skills []skillName `json:"skills"`
}

func applicationViewOf(app store.Application) applicationView {
	skills := make([]skillName, 0, len(app.Skills))
	for _, skill := range app.Skills {
		skills = append(skills, skillName{Name: skill.Skill.Name})
	}
	return applicationView{
		ID:             app.ID,
		Status:         app.Status,
		CoverNote:      app.CoverNote,
		AppliedAt:      app.AppliedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      app.UpdatedAt.UTC().Format(time.RFC3339),
		JobID:          app.JobID,
		JobTitle:       app.JobTitle,
		JobCompany:     app.JobCompany,
		JobLocation:    app.JobLocation,
		JobStatus:      app.JobStatus,
		CandidateID:    app.CandidateID,
		CandidateName:  app.CandidateName,
		CandidateEmail: app.CandidateEmail,
		CVID:           app.CVID,
		CVName:         app.CVName,
		Skills:         skills,
	}
}

func applicationViews(apps []store.Application) []applicationView {
	out := make([]applicationView, 0, len(apps))
	for _, app := range apps {
		out = append(out, applicationViewOf(app))
	}
	return out
}

type applyRequest struct {
	CVID      *int64 `json:"cv_id"`
	CoverNote string `json:"cover_note"`
}

type statusRequest struct {
	Status string `json:"status"`
}

// ApplyToJob files an application for the caller using one of their own CVs.
// The unique index on (job_id, candidate_id) is what actually prevents
// duplicates; the pre-check only exists to give a friendly error.
func (c *Candidate) ApplyToJob(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	jobID, ok := pathID(w, r)
	if !ok {
		return
	}

	var req applyRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	fields := fieldErrors{}
	note := cleanMultiline(truncateRunes(req.CoverNote, maxCoverNoteLen))
	if note == "" {
		fields.add("cover_note", "Tell the recruiter why you are a good fit.")
	}
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	job, err := c.stores.GetJob(r.Context(), jobID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "that job listing is not available")
		return
	}
	if job.Status != store.StatusOpen {
		httpx.ErrorFromRequest(w, r, http.StatusConflict, "job_closed",
			"this job is no longer accepting applications")
		return
	}

	// The CV must exist and belong to the caller; ownership is enforced by the
	// store query itself.
	var cvID *int64
	if req.CVID != nil {
		cv, err := c.stores.GetCV(r.Context(), user.ID, *req.CVID)
		if err != nil {
			writeDomainError(w, r, c.logger, err, "that CV is not one of yours")
			return
		}
		cvID = &cv.ID
	}

	app, err := c.stores.CreateApplication(r.Context(), jobID, user.ID, cvID, note)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not submit the application")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"application": applicationViewOf(app)})
}

// ListMyApplications returns the caller's own applications, newest first.
func (c *Candidate) ListMyApplications(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !store.ValidStage(status) {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
			"unknown application status")
		return
	}

	apps, err := c.stores.ListCandidateApplications(r.Context(), user.ID, status)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your applications")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"applications": applicationViews(apps)})
}

// ------------------------------------------------------------- recruiter -----

// ListJobApplications returns the applications for one owned listing.
func (rc *Recruiter) ListJobApplications(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	jobID, ok := pathID(w, r)
	if !ok {
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !store.ValidStage(status) {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
			"unknown application status")
		return
	}

	// Confirm the listing is the caller's first: an unknown id and someone
	// else's id both read as 404.
	if _, err := rc.stores.GetOwnedJob(r.Context(), user.ID, jobID); err != nil {
		writeDomainError(w, r, rc.logger, err, "you do not have a job listing with that id")
		return
	}

	apps, err := rc.stores.ListJobApplications(r.Context(), user.ID, jobID, status)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load applications")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"applications": applicationViews(apps)})
}

// ListApplications aggregates applications across all of the recruiter's jobs.
func (rc *Recruiter) ListApplications(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	query := r.URL.Query()
	filter := store.ApplicationFilter{
		Status: strings.TrimSpace(query.Get("status")),
		Query:  truncateRunes(cleanText(query.Get("query")), 200),
	}
	if filter.Status != "" && !store.ValidStage(filter.Status) {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
			"unknown application status")
		return
	}
	if raw := strings.TrimSpace(query.Get("job_id")); raw != "" {
		jobID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || jobID <= 0 {
			httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
				"job_id must be a positive integer")
			return
		}
		filter.JobID = jobID
	}
	if raw := strings.TrimSpace(query.Get("limit")); raw != "" {
		if limit, err := strconv.Atoi(raw); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	apps, err := rc.stores.ListRecruiterApplications(r.Context(), user.ID, filter)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load applications")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"applications": applicationViews(apps)})
}

// UpdateApplicationStatus moves an application through the pipeline.
func (rc *Recruiter) UpdateApplicationStatus(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req statusRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if !store.ValidStage(req.Status) {
		writeValidation(w, r, fieldErrors{"status": "Choose a valid application stage."})
		return
	}

	app, err := rc.stores.UpdateApplicationStatus(r.Context(), user.ID, id, req.Status)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "that application is not available")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"application": applicationViewOf(app)})
}

// ListCandidates returns the talent pool: everyone who applied to one of the
// recruiter's listings, with their skills for searching.
func (rc *Recruiter) ListCandidates(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	filter := store.ApplicationFilter{
		Query: truncateRunes(cleanText(r.URL.Query().Get("query")), 200),
	}
	apps, err := rc.stores.ListRecruiterApplications(r.Context(), user.ID, filter)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load candidates")
		return
	}

	type poolEntry struct {
		CandidateID   int64       `json:"candidate_id"`
		Name          string      `json:"name"`
		Email         string      `json:"email"`
		JobTitle      string      `json:"job_title"`
		Status        string      `json:"status"`
		AppliedAt     string      `json:"applied_at"`
		Skills        []skillName `json:"skills"`
		ApplicationID int64       `json:"application_id"`
	}

	// One candidate can appear once per application; collapse to the newest.
	seen := map[int64]bool{}
	entries := make([]poolEntry, 0, len(apps))
	for _, app := range apps {
		if seen[app.CandidateID] {
			continue
		}
		seen[app.CandidateID] = true

		skills := make([]skillName, 0, len(app.Skills))
		for _, skill := range app.Skills {
			skills = append(skills, skillName{Name: skill.Skill.Name})
		}
		entries = append(entries, poolEntry{
			CandidateID:   app.CandidateID,
			Name:          app.CandidateName,
			Email:         app.CandidateEmail,
			JobTitle:      app.JobTitle,
			Status:        app.Status,
			AppliedAt:     app.AppliedAt.UTC().Format(time.RFC3339),
			Skills:        skills,
			ApplicationID: app.ID,
		})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"candidates": entries})
}
