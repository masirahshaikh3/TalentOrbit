package handlers

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"talentorbit/backend/internal/extract"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// maxExperienceEntries and friends bound how large one profile can grow.
const (
	maxHeadlineLen     = 140
	maxSummaryLen      = 5000
	maxLocationLen     = 160
	maxPortfolioLen    = 300
	maxNoticePeriodLen = 40
	maxDesiredRoles    = 10
	maxRoleNameLen     = 140
	maxCompanyNameLen  = 160
	maxInstitutionLen  = 200
	maxDegreeLen       = 140
	maxFieldLen        = 160
	maxHighlights      = 10
	maxHighlightLen    = 300
	maxDescriptionLen  = 2000
)

// Candidate serves the candidate-facing endpoints: profile, skills, CVs, job
// search and applications.
type Candidate struct {
	stores DomainStore
	files  FileStore
	skills extract.SkillExtractor
	logger *slog.Logger
}

// FileStore is the subset of *cvfiles.Store the handlers use, so tests can
// supply an in-memory filesystem instead of touching disk.
type FileStore interface {
	Save(extension string, data []byte) (string, error)
	Open(relative string) (io.ReadCloser, error)
	Remove(relative string) error
	Dir() string
}

// NewCandidate constructs the candidate handler set.
func NewCandidate(st DomainStore, files FileStore, skills extract.SkillExtractor, logger *slog.Logger) *Candidate {
	if logger == nil {
		logger = slog.Default()
	}
	if skills == nil {
		skills = extract.NewDictionary()
	}
	return &Candidate{stores: st, files: files, skills: skills, logger: logger}
}

// ------------------------------------------------------------------ profile --

type profileRequest struct {
	Headline       string   `json:"headline"`
	Summary        string   `json:"summary"`
	Location       string   `json:"location"`
	PortfolioURL   string   `json:"portfolio_url"`
	OpenToWork     bool     `json:"open_to_work"`
	DesiredRoles   []string `json:"desired_roles"`
	WorkMode       string   `json:"work_mode"`
	NoticePeriod   string   `json:"notice_period"`
	SalaryMin      *int     `json:"salary_min"`
	SalaryMax      *int     `json:"salary_max"`
	SalaryCurrency string   `json:"salary_currency"`
}

type profileView struct {
	Headline       string   `json:"headline"`
	Summary        string   `json:"summary"`
	Location       string   `json:"location"`
	PortfolioURL   string   `json:"portfolio_url"`
	OpenToWork     bool     `json:"open_to_work"`
	DesiredRoles   []string `json:"desired_roles"`
	WorkMode       string   `json:"work_mode"`
	NoticePeriod   string   `json:"notice_period"`
	SalaryMin      *int     `json:"salary_min"`
	SalaryMax      *int     `json:"salary_max"`
	SalaryCurrency string   `json:"salary_currency"`
	UpdatedAt      string   `json:"updated_at"`
}

type experienceView struct {
	ID         int64    `json:"id"`
	Role       string   `json:"role"`
	Company    string   `json:"company"`
	Location   string   `json:"location"`
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	IsCurrent  bool     `json:"is_current"`
	Highlights []string `json:"highlights"`
	SortOrder  int      `json:"sort_order"`
}

type educationView struct {
	ID           int64  `json:"id"`
	Institution  string `json:"institution"`
	Degree       string `json:"degree"`
	FieldOfStudy string `json:"field_of_study"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Description  string `json:"description"`
	SortOrder    int    `json:"sort_order"`
}

// GetProfile returns the caller's profile with its entries, skills and a
// completion checklist. A candidate who never filled a profile in gets an
// empty profile rather than a 404.
func (c *Candidate) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	ctx := r.Context()

	profile, err := c.stores.GetProfile(ctx, user.ID)
	if err != nil && !isNotFound(err) {
		writeDomainError(w, r, c.logger, err, "could not load the profile")
		return
	}
	if isNotFound(err) {
		profile = store.CandidateProfile{UserID: user.ID, OpenToWork: true}
	}

	experience, err := c.stores.ListExperience(ctx, user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your experience")
		return
	}
	education, err := c.stores.ListEducation(ctx, user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your education")
		return
	}
	skills, err := c.stores.ListCandidateSkills(ctx, user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your skills")
		return
	}
	cvs, err := c.stores.ListCVs(ctx, user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your CVs")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"profile":    profileViewOf(profile),
		"experience": experienceViews(experience),
		"education":  educationViews(education),
		"skills":     skillViews(skills),
		"cv_count":   len(cvs),
		"completion": profileCompletion(profile, len(experience), len(education), len(skills), len(cvs)),
	})
}

// UpdateProfile replaces the caller's own profile row.
func (c *Candidate) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	var req profileRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	fields := validateProfile(req)
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	profile, err := c.stores.UpsertProfile(r.Context(), user.ID, store.ProfileUpdate{
		Headline:       cleanText(truncateRunes(req.Headline, maxHeadlineLen)),
		Summary:        cleanMultiline(truncateRunes(req.Summary, maxSummaryLen)),
		Location:       cleanText(truncateRunes(req.Location, maxLocationLen)),
		PortfolioURL:   strings.TrimRight(strings.TrimSpace(req.PortfolioURL), "/"),
		OpenToWork:     req.OpenToWork,
		DesiredRoles:   cleanList(req.DesiredRoles, maxRoleNameLen, maxDesiredRoles),
		WorkMode:       req.WorkMode,
		NoticePeriod:   cleanText(truncateRunes(req.NoticePeriod, maxNoticePeriodLen)),
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		SalaryCurrency: strings.ToUpper(strings.TrimSpace(req.SalaryCurrency)),
	})
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not save the profile")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"profile": profileViewOf(profile)})
}

func validateProfile(req profileRequest) fieldErrors {
	fields := fieldErrors{}

	if len([]rune(req.Headline)) > maxHeadlineLen {
		fields.add("headline", "Headline must be at most 140 characters.")
	}
	if len([]rune(req.Summary)) > maxSummaryLen {
		fields.add("summary", "Summary must be at most 5000 characters.")
	}
	if len([]rune(req.Location)) > maxLocationLen {
		fields.add("location", "Location must be at most 160 characters.")
	}
	if trimmed := strings.TrimSpace(req.PortfolioURL); trimmed != "" {
		if len(trimmed) > maxPortfolioLen {
			fields.add("portfolio_url", "Website must be at most 300 characters.")
		} else if parsed, err := url.Parse(trimmed); err != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			fields.add("portfolio_url", "Enter a valid link starting with http:// or https://.")
		}
	}
	if len(req.DesiredRoles) > maxDesiredRoles {
		fields.add("desired_roles", "List at most 10 desired roles.")
	} else {
		for _, role := range req.DesiredRoles {
			if len([]rune(strings.TrimSpace(role))) > maxRoleNameLen {
				fields.add("desired_roles", "Each role must be at most 140 characters.")
				break
			}
		}
	}
	switch req.WorkMode {
	case "", "Remote", "Hybrid", "On-site":
	default:
		fields.add("work_mode", "Choose remote, hybrid or on-site.")
	}
	if len([]rune(req.NoticePeriod)) > maxNoticePeriodLen {
		fields.add("notice_period", "Notice period must be at most 40 characters.")
	}
	if currency := strings.ToUpper(strings.TrimSpace(req.SalaryCurrency)); currency != "" {
		if !currencyPattern(currency) {
			fields.add("salary_currency", "Use a three-letter currency code such as EUR.")
		}
	}
	if req.SalaryMin != nil && *req.SalaryMin < 0 {
		fields.add("salary_min", "Minimum salary cannot be negative.")
	}
	if req.SalaryMax != nil && *req.SalaryMax < 0 {
		fields.add("salary_max", "Maximum salary cannot be negative.")
	}
	if req.SalaryMin != nil && req.SalaryMax != nil && *req.SalaryMin > *req.SalaryMax {
		fields.add("salary_max", "Maximum salary must be greater than or equal to the minimum.")
	}
	return fields
}

// ------------------------------------------------------------ experience -----

type experienceRequest struct {
	Role       string   `json:"role"`
	Company    string   `json:"company"`
	Location   string   `json:"location"`
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	IsCurrent  bool     `json:"is_current"`
	Highlights []string `json:"highlights"`
}

// CreateExperience appends an entry to the caller's own history.
func (c *Candidate) CreateExperience(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	var req experienceRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	in, fields, ok := c.buildExperience(req)
	if !ok {
		writeValidation(w, r, fields)
		return
	}

	entry, err := c.stores.CreateExperience(r.Context(), user.ID, in)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not save the experience entry")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"experience": experienceViewOf(entry)})
}

// UpdateExperience rewrites one of the caller's entries.
func (c *Candidate) UpdateExperience(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req experienceRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	in, fields, valid := c.buildExperience(req)
	if !valid {
		writeValidation(w, r, fields)
		return
	}

	entry, err := c.stores.UpdateExperience(r.Context(), user.ID, id, in)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not update the experience entry")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"experience": experienceViewOf(entry)})
}

// DeleteExperience removes one of the caller's entries.
func (c *Candidate) DeleteExperience(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.stores.DeleteExperience(r.Context(), user.ID, id); err != nil {
		writeDomainError(w, r, c.logger, err, "could not delete the experience entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Candidate) buildExperience(req experienceRequest) (store.ExperienceInput, fieldErrors, bool) {
	fields := fieldErrors{}

	role := cleanText(req.Role)
	company := cleanText(req.Company)
	if role == "" {
		fields.add("role", "Job title is required.")
	} else if len([]rune(role)) > maxRoleNameLen {
		fields.add("role", "Job title must be at most 140 characters.")
	}
	if company == "" {
		fields.add("company", "Company is required.")
	} else if len([]rune(company)) > maxCompanyNameLen {
		fields.add("company", "Company must be at most 160 characters.")
	}
	if len(cleanList(req.Highlights, maxHighlightLen, maxHighlights)) != len(req.Highlights) {
		fields.add("highlights", "Keep at most 10 highlights of 300 characters each.")
	}

	start, err := parseDate(req.StartDate)
	if err != nil {
		fields.add("start_date", "Start date must be a valid date (YYYY-MM-DD).")
	}
	var end *time.Time
	if !req.IsCurrent && strings.TrimSpace(req.EndDate) != "" {
		parsed, err := parseDate(req.EndDate)
		if err != nil {
			fields.add("end_date", "End date must be a valid date (YYYY-MM-DD).")
		} else {
			end = &parsed
		}
	}
	if fields.any() {
		return store.ExperienceInput{}, fields, false
	}
	if end != nil && end.Before(start) {
		fields.add("end_date", "End date cannot be before the start date.")
		return store.ExperienceInput{}, fields, false
	}

	return store.ExperienceInput{
		Role:       role,
		Company:    company,
		Location:   cleanText(truncateRunes(req.Location, maxLocationLen)),
		StartDate:  start,
		EndDate:    end,
		IsCurrent:  req.IsCurrent,
		Highlights: cleanList(req.Highlights, maxHighlightLen, maxHighlights),
	}, fields, true
}

// ------------------------------------------------------------- education -----

type educationRequest struct {
	Institution  string `json:"institution"`
	Degree       string `json:"degree"`
	FieldOfStudy string `json:"field_of_study"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Description  string `json:"description"`
}

// CreateEducation appends an entry to the caller's own education history.
func (c *Candidate) CreateEducation(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	var req educationRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	in, fields, valid := buildEducation(req)
	if !valid {
		writeValidation(w, r, fields)
		return
	}

	entry, err := c.stores.CreateEducation(r.Context(), user.ID, in)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not save the education entry")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"education": educationViewOf(entry)})
}

// UpdateEducation rewrites one of the caller's entries.
func (c *Candidate) UpdateEducation(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req educationRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	in, fields, valid := buildEducation(req)
	if !valid {
		writeValidation(w, r, fields)
		return
	}

	entry, err := c.stores.UpdateEducation(r.Context(), user.ID, id, in)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not update the education entry")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"education": educationViewOf(entry)})
}

// DeleteEducation removes one of the caller's entries.
func (c *Candidate) DeleteEducation(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.stores.DeleteEducation(r.Context(), user.ID, id); err != nil {
		writeDomainError(w, r, c.logger, err, "could not delete the education entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func buildEducation(req educationRequest) (store.EducationInput, fieldErrors, bool) {
	fields := fieldErrors{}

	in := store.EducationInput{
		Institution:  cleanText(req.Institution),
		Degree:       cleanText(req.Degree),
		FieldOfStudy: cleanText(truncateRunes(req.FieldOfStudy, maxFieldLen)),
		Description:  cleanMultiline(truncateRunes(req.Description, maxDescriptionLen)),
	}
	if in.Institution == "" {
		fields.add("institution", "Institution is required.")
	} else if len([]rune(in.Institution)) > maxInstitutionLen {
		fields.add("institution", "Institution must be at most 200 characters.")
	}
	if in.Degree == "" {
		fields.add("degree", "Degree is required.")
	} else if len([]rune(in.Degree)) > maxDegreeLen {
		fields.add("degree", "Degree must be at most 140 characters.")
	}

	if strings.TrimSpace(req.StartDate) != "" {
		start, err := parseDate(req.StartDate)
		if err != nil {
			fields.add("start_date", "Start date must be a valid date (YYYY-MM-DD).")
		} else {
			in.StartDate = &start
		}
	}
	if strings.TrimSpace(req.EndDate) != "" {
		end, err := parseDate(req.EndDate)
		if err != nil {
			fields.add("end_date", "End date must be a valid date (YYYY-MM-DD).")
		} else {
			in.EndDate = &end
		}
	}
	if fields.any() {
		return store.EducationInput{}, fields, false
	}
	if in.StartDate != nil && in.EndDate != nil && in.EndDate.Before(*in.StartDate) {
		fields.add("end_date", "End date cannot be before the start date.")
		return store.EducationInput{}, fields, false
	}
	return in, fields, true
}

// --------------------------------------------------------------- shared ------

func profileViewOf(p store.CandidateProfile) profileView {
	roles := p.DesiredRoles
	if roles == nil {
		roles = []string{}
	}
	return profileView{
		Headline:       p.Headline,
		Summary:        p.Summary,
		Location:       p.Location,
		PortfolioURL:   p.PortfolioURL,
		OpenToWork:     p.OpenToWork,
		DesiredRoles:   roles,
		WorkMode:       p.WorkMode,
		NoticePeriod:   p.NoticePeriod,
		SalaryMin:      p.SalaryMin,
		SalaryMax:      p.SalaryMax,
		SalaryCurrency: p.SalaryCurrency,
		UpdatedAt:      p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func experienceViewOf(e store.ExperienceEntry) experienceView {
	highlights := e.Highlights
	if highlights == nil {
		highlights = []string{}
	}
	return experienceView{
		ID:         e.ID,
		Role:       e.Role,
		Company:    e.Company,
		Location:   e.Location,
		StartDate:  store.DateOnly(e.StartDate),
		EndDate:    store.DateOnlyPtr(e.EndDate),
		IsCurrent:  e.IsCurrent,
		Highlights: highlights,
		SortOrder:  e.SortOrder,
	}
}

func experienceViews(entries []store.ExperienceEntry) []experienceView {
	out := make([]experienceView, 0, len(entries))
	for _, entry := range entries {
		out = append(out, experienceViewOf(entry))
	}
	return out
}

func educationViewOf(e store.EducationEntry) educationView {
	return educationView{
		ID:           e.ID,
		Institution:  e.Institution,
		Degree:       e.Degree,
		FieldOfStudy: e.FieldOfStudy,
		StartDate:    store.DateOnlyPtr(e.StartDate),
		EndDate:      store.DateOnlyPtr(e.EndDate),
		Description:  e.Description,
		SortOrder:    e.SortOrder,
	}
}

func educationViews(entries []store.EducationEntry) []educationView {
	out := make([]educationView, 0, len(entries))
	for _, entry := range entries {
		out = append(out, educationViewOf(entry))
	}
	return out
}

// parseDate accepts the "YYYY-MM-DD" format the date inputs produce.
func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(value))
}

// cleanList trims, drops empties, de-duplicates and caps a list of strings.
func cleanList(values []string, maxLen, maxItems int) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := cleanText(truncateRunes(value, maxLen))
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
		if len(out) >= maxItems {
			break
		}
	}
	return out
}

// currencyPattern matches a three-letter ISO-4217 style code.
func currencyPattern(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// isNotFound reports the store's not-found sentinel.
func isNotFound(err error) bool {
	return errors.Is(err, store.ErrNotFound)
}

func unauthorized(w http.ResponseWriter, r *http.Request) {
	httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "unauthorized",
		"authentication required")
}
