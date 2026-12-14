package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// Field limits for job listings.
const (
	maxJobTitleLen     = 160
	maxJobCompanyLen   = 120
	maxJobDescription  = 20_000
	maxJobLocationLen  = 160
	maxJobRequirements = 12
	maxRequirementLen  = 300
	maxJobSkills       = 20
	maxJobSkillLen     = 80
	defaultPageLimit   = 20
	maxPageLimit       = 50
)

// jobView is the shared shape for recruiter and candidate job responses.
type jobView struct {
	ID              int64       `json:"id"`
	Company         string      `json:"company"`
	Title           string      `json:"title"`
	Description     string      `json:"description"`
	Requirements    []string    `json:"requirements"`
	Location        string      `json:"location"`
	WorkMode        string      `json:"work_mode"`
	EmploymentType  string      `json:"employment_type"`
	ExperienceLevel string      `json:"experience_level"`
	SalaryMin       *int        `json:"salary_min"`
	SalaryMax       *int        `json:"salary_max"`
	SalaryCurrency  string      `json:"salary_currency"`
	Status          string      `json:"status"`
	PublishedAt     *string     `json:"published_at"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string      `json:"updated_at"`
	Skills          []skillName `json:"skills"`
	Applicants      int         `json:"applicants"`
	OwnerName       string      `json:"owner_name,omitempty"`

	// Candidate-facing extras, omitted on recruiter responses.
	HasApplied bool `json:"has_applied"`
	MatchScore *int `json:"match_score"`
}

type skillName struct {
	Name string `json:"name"`
}

type jobRequest struct {
	Company         string   `json:"company"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Requirements    []string `json:"requirements"`
	Location        string   `json:"location"`
	WorkMode        string   `json:"work_mode"`
	EmploymentType  string   `json:"employment_type"`
	ExperienceLevel string   `json:"experience_level"`
	SalaryMin       *int     `json:"salary_min"`
	SalaryMax       *int     `json:"salary_max"`
	SalaryCurrency  string   `json:"salary_currency"`
	Skills          []string `json:"skills"`
}

func jobViewOf(job store.Job) jobView {
	requirements := job.Requirements
	if requirements == nil {
		requirements = []string{}
	}
	skills := make([]skillName, 0, len(job.Skills))
	for _, skill := range job.Skills {
		skills = append(skills, skillName{Name: skill.Name})
	}
	view := jobView{
		ID:              job.ID,
		Company:         job.Company,
		Title:           job.Title,
		Description:     job.Description,
		Requirements:    requirements,
		Location:        job.Location,
		WorkMode:        job.WorkMode,
		EmploymentType:  job.EmploymentType,
		ExperienceLevel: job.ExperienceLevel,
		SalaryMin:       job.SalaryMin,
		SalaryMax:       job.SalaryMax,
		SalaryCurrency:  job.SalaryCurrency,
		Status:          job.Status,
		CreatedAt:       job.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       job.UpdatedAt.UTC().Format(time.RFC3339),
		Skills:          skills,
		Applicants:      job.Applicants,
		OwnerName:       job.OwnerName,
	}
	if job.PublishedAt != nil {
		formatted := job.PublishedAt.UTC().Format(time.RFC3339)
		view.PublishedAt = &formatted
	}
	return view
}

// ------------------------------------------------------------- recruiter -----

// Recruiter serves the recruiter-facing endpoints.
type Recruiter struct {
	stores DomainStore
	logger *slog.Logger
}

// NewRecruiter constructs the recruiter handler set.
func NewRecruiter(st DomainStore, logger *slog.Logger) *Recruiter {
	if logger == nil {
		logger = slog.Default()
	}
	return &Recruiter{stores: st, logger: logger}
}

// ListJobs returns the recruiter's own listings, optionally filtered by status.
func (rc *Recruiter) ListJobs(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !store.ValidJobStatus(status) {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
			"status must be draft, open or closed")
		return
	}

	jobs, err := rc.stores.ListOwnedJobs(r.Context(), user.ID, status)
	if err != nil {
		rc.logger.Error("list jobs failed", "error", err.Error())
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not load your job listings")
		return
	}

	views := make([]jobView, 0, len(jobs))
	for _, job := range jobs {
		views = append(views, jobViewOf(job))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"jobs": views})
}

// CreateJob starts a new draft listing owned by the recruiter.
func (rc *Recruiter) CreateJob(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	var req jobRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	in, fields := buildJobInput(req)
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	job, err := rc.stores.CreateJob(r.Context(), user.ID, in)
	if err != nil {
		rc.logger.Error("create job failed", "error", err.Error())
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not create the job listing")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"job": jobViewOf(job)})
}

// GetJob returns one of the recruiter's listings.
func (rc *Recruiter) GetJob(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	job, err := rc.stores.GetOwnedJob(r.Context(), user.ID, id)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "you do not have a job listing with that id")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"job": jobViewOf(job)})
}

// UpdateJob rewrites one of the recruiter's listings.
func (rc *Recruiter) UpdateJob(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req jobRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	in, fields := buildJobInput(req)
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	job, err := rc.stores.UpdateJob(r.Context(), user.ID, id, in)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "you do not have a job listing with that id")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"job": jobViewOf(job)})
}

// PublishJob moves a listing onto the board.
func (rc *Recruiter) PublishJob(w http.ResponseWriter, r *http.Request) {
	rc.setJobStatus(w, r, store.StatusOpen)
}

// CloseJob takes a listing off the board without deleting it.
func (rc *Recruiter) CloseJob(w http.ResponseWriter, r *http.Request) {
	rc.setJobStatus(w, r, store.StatusClosed)
}

func (rc *Recruiter) setJobStatus(w http.ResponseWriter, r *http.Request, status string) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	job, err := rc.stores.SetJobStatus(r.Context(), user.ID, id, status)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "you do not have a job listing with that id")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"job": jobViewOf(job)})
}

func buildJobInput(req jobRequest) (store.JobInput, fieldErrors) {
	fields := fieldErrors{}

	in := store.JobInput{
		Company:         cleanText(req.Company),
		Title:           cleanText(req.Title),
		Description:     cleanMultiline(req.Description),
		Requirements:    cleanList(req.Requirements, maxRequirementLen, maxJobRequirements),
		Location:        cleanText(req.Location),
		WorkMode:        req.WorkMode,
		EmploymentType:  req.EmploymentType,
		ExperienceLevel: req.ExperienceLevel,
		SalaryMin:       req.SalaryMin,
		SalaryMax:       req.SalaryMax,
		SalaryCurrency:  strings.ToUpper(strings.TrimSpace(req.SalaryCurrency)),
		Skills:          cleanList(req.Skills, maxJobSkillLen, maxJobSkills),
	}

	switch {
	case in.Company == "":
		fields.add("company", "Company is required.")
	case len([]rune(in.Company)) > maxJobCompanyLen:
		fields.add("company", "Company must be at most 120 characters.")
	}
	switch {
	case in.Title == "":
		fields.add("title", "Job title is required.")
	case len([]rune(in.Title)) > maxJobTitleLen:
		fields.add("title", "Job title must be at most 160 characters.")
	}
	switch {
	case in.Description == "":
		fields.add("description", "Job description is required.")
	case len([]rune(in.Description)) > maxJobDescription:
		fields.add("description", "Description must be at most 20000 characters.")
	}
	if in.Location == "" {
		fields.add("location", "Location is required.")
	} else if len([]rune(in.Location)) > maxJobLocationLen {
		fields.add("location", "Location must be at most 160 characters.")
	}

	switch in.WorkMode {
	case "Remote", "Hybrid", "On-site":
	default:
		fields.add("work_mode", "Choose remote, hybrid or on-site.")
	}
	switch in.EmploymentType {
	case "Full-time", "Part-time", "Contract", "Internship":
	default:
		fields.add("employment_type", "Choose a valid employment type.")
	}
	switch in.ExperienceLevel {
	case "Junior", "Mid", "Senior", "Lead":
	default:
		fields.add("experience_level", "Choose a valid experience level.")
	}
	if currency := strings.TrimSpace(req.SalaryCurrency); currency != "" && !currencyPattern(currency) {
		fields.add("salary_currency", "Use a three-letter currency code such as EUR.")
	}
	if in.SalaryMin != nil && *in.SalaryMin < 0 {
		fields.add("salary_min", "Minimum salary cannot be negative.")
	}
	if in.SalaryMax != nil && *in.SalaryMax < 0 {
		fields.add("salary_max", "Maximum salary cannot be negative.")
	}
	if in.SalaryMin != nil && in.SalaryMax != nil && *in.SalaryMin > *in.SalaryMax {
		fields.add("salary_max", "Maximum salary must be greater than or equal to the minimum.")
	}
	return in, fields
}

// ------------------------------------------------------ candidate search ----

// ListJobs returns the open job board with keyword search and filters.
func (c *Candidate) ListJobs(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	query := r.URL.Query()
	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit <= 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	offset, err := strconv.Atoi(query.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	search := store.JobSearch{
		Query:          truncateRunes(cleanText(query.Get("query")), 200),
		Location:       truncateRunes(cleanText(query.Get("location")), maxJobLocationLen),
		WorkMode:       query.Get("work_mode"),
		EmploymentType: query.Get("employment_type"),
		Experience:     query.Get("experience"),
		Skills:         splitSkills(query.Get("skills")),
		Limit:          limit,
		Offset:         offset,
	}
	for _, filter := range []struct{ value, field string }{
		{search.WorkMode, "work_mode"},
		{search.EmploymentType, "employment_type"},
		{search.Experience, "experience"},
	} {
		if filter.value != "" && !validJobFilter(filter.field, filter.value) {
			httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "validation_failed",
				"one of the search filters is not a known value")
			return
		}
	}

	jobs, total, err := c.stores.SearchJobs(r.Context(), search)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not search jobs")
		return
	}

	// The match score needs the caller's skills, which is one cheap query.
	candidateSkills, err := c.stores.ListCandidateSkills(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your skills")
		return
	}
	applied, err := c.appliedJobIDs(r, user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your applications")
		return
	}

	views := make([]jobView, 0, len(jobs))
	for _, job := range jobs {
		view := jobViewOf(job)
		view.MatchScore = matchScore(candidateSkills, job.Skills)
		view.HasApplied = applied[job.ID]
		views = append(views, view)
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"jobs":   views,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// GetJob returns one open listing with the caller's application state.
func (c *Candidate) GetJob(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	job, err := c.stores.GetJob(r.Context(), id)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "that job listing is not available")
		return
	}
	if job.Status != store.StatusOpen {
		httpx.ErrorFromRequest(w, r, http.StatusNotFound, "not_found",
			"that job listing is not accepting applications")
		return
	}

	candidateSkills, err := c.stores.ListCandidateSkills(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your skills")
		return
	}
	hasApplied, err := c.stores.HasApplied(r.Context(), user.ID, id)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not check your applications")
		return
	}

	view := jobViewOf(job)
	view.MatchScore = matchScore(candidateSkills, job.Skills)
	view.HasApplied = hasApplied
	httpx.JSON(w, http.StatusOK, map[string]any{"job": view})
}

// appliedJobIDs builds the set of listings the candidate already applied to.
func (c *Candidate) appliedJobIDs(r *http.Request, userID int64) (map[int64]bool, error) {
	apps, err := c.stores.ListCandidateApplications(r.Context(), userID, "")
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(apps))
	for _, app := range apps {
		out[app.JobID] = true
	}
	return out, nil
}

// matchScore is the share of the listing's required skills the candidate
// holds. It is a real skill-overlap calculation, and nil when the listing
// specifies no skills (there is nothing to compare against).
func matchScore(candidate []store.CandidateSkill, required []store.Skill) *int {
	if len(required) == 0 {
		return nil
	}
	held := make(map[string]bool, len(candidate))
	for _, skill := range candidate {
		held[skill.Skill.Slug] = true
	}
	matched := 0
	for _, skill := range required {
		if held[skill.Slug] {
			matched++
		}
	}
	score := matched * 100 / len(required)
	return &score
}

// splitSkills turns the comma-separated skills filter into a list.
func splitSkills(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := cleanText(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func validJobFilter(field, value string) bool {
	switch field {
	case "work_mode":
		return value == "Remote" || value == "Hybrid" || value == "On-site"
	case "employment_type":
		return value == "Full-time" || value == "Part-time" || value == "Contract" || value == "Internship"
	case "experience":
		return value == "Junior" || value == "Mid" || value == "Senior" || value == "Lead"
	}
	return false
}
