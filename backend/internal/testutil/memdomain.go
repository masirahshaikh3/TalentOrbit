package testutil

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"talentorbit/backend/internal/store"
)

// MemDomain is an in-memory implementation of the Phase 3 domain stores
// (profiles, skills, CVs, jobs and applications).
//
// Like MemStore, it exists so HTTP tests can exercise the real handlers,
// routing, role checks and ownership rules without a running PostgreSQL. The
// SQL implementations are covered separately by the integration tests in
// internal/store.
type MemDomain struct {
	mu sync.Mutex

	profiles        map[int64]store.CandidateProfile
	experience      map[int64][]store.ExperienceEntry
	education       map[int64][]store.EducationEntry
	skills          map[string]store.Skill
	candidateSkills map[int64][]store.CandidateSkill
	cvs             map[int64]store.CV
	jobs            map[int64]store.Job
	jobSkills       map[int64][]store.Skill
	applications    map[int64]store.Application
	events          []store.ActivityEvent

	nextExperience  int64
	nextEducation   int64
	nextSkill       int64
	nextCV          int64
	nextJob         int64
	nextApplication int64
	nextEvent       int64

	// users resolves account names for joined responses, because the domain
	// double does not own the user table.
	users func(id int64) (store.User, bool)
}

// NewMemDomain builds an empty in-memory domain store.
func NewMemDomain() *MemDomain {
	return &MemDomain{
		profiles:        map[int64]store.CandidateProfile{},
		experience:      map[int64][]store.ExperienceEntry{},
		education:       map[int64][]store.EducationEntry{},
		skills:          map[string]store.Skill{},
		candidateSkills: map[int64][]store.CandidateSkill{},
		cvs:             map[int64]store.CV{},
		jobs:            map[int64]store.Job{},
		jobSkills:       map[int64][]store.Skill{},
		applications:    map[int64]store.Application{},
	}
}

// SetUserLookup installs the callback used to resolve account names.
func (m *MemDomain) SetUserLookup(lookup func(id int64) (store.User, bool)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users = lookup
}

func (m *MemDomain) userName(id int64) string {
	if m.users == nil {
		return ""
	}
	user, ok := m.users(id)
	if !ok {
		return ""
	}
	return user.FullName
}

func (m *MemDomain) userEmail(id int64) string {
	if m.users == nil {
		return ""
	}
	user, ok := m.users(id)
	if !ok {
		return ""
	}
	return user.Email
}

// ------------------------------------------------------------- profiles ----

// GetProfile returns the caller's profile row or ErrNotFound.
func (m *MemDomain) GetProfile(_ context.Context, userID int64) (store.CandidateProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	profile, ok := m.profiles[userID]
	if !ok {
		return store.CandidateProfile{}, store.ErrNotFound
	}
	return profile, nil
}

// UpsertProfile creates or fully replaces the caller's profile row.
func (m *MemDomain) UpsertProfile(_ context.Context, userID int64, in store.ProfileUpdate) (store.CandidateProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	profile, existed := m.profiles[userID]
	profile.UserID = userID
	profile.Headline = in.Headline
	profile.Summary = in.Summary
	profile.Location = in.Location
	profile.PortfolioURL = in.PortfolioURL
	profile.OpenToWork = in.OpenToWork
	profile.DesiredRoles = append([]string{}, in.DesiredRoles...)
	profile.WorkMode = in.WorkMode
	profile.NoticePeriod = in.NoticePeriod
	profile.SalaryMin = in.SalaryMin
	profile.SalaryMax = in.SalaryMax
	profile.SalaryCurrency = in.SalaryCurrency
	profile.UpdatedAt = now
	if !existed {
		profile.CreatedAt = now
	}
	m.profiles[userID] = profile
	return profile, nil
}

// ListExperience returns the caller's work history, newest first.
func (m *MemDomain) ListExperience(_ context.Context, userID int64) ([]store.ExperienceEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := append([]store.ExperienceEntry{}, m.experience[userID]...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder > out[j].SortOrder
		}
		return out[i].StartDate.After(out[j].StartDate)
	})
	return out, nil
}

// CreateExperience appends an entry to the caller's history.
func (m *MemDomain) CreateExperience(_ context.Context, userID int64, in store.ExperienceInput) (store.ExperienceEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextExperience++
	entry := store.ExperienceEntry{
		ID:         m.nextExperience,
		UserID:     userID,
		Role:       in.Role,
		Company:    in.Company,
		Location:   in.Location,
		StartDate:  in.StartDate,
		EndDate:    in.EndDate,
		IsCurrent:  in.IsCurrent,
		Highlights: append([]string{}, in.Highlights...),
		SortOrder:  len(m.experience[userID]) + 1,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	m.experience[userID] = append(m.experience[userID], entry)
	return entry, nil
}

// UpdateExperience rewrites an entry owned by the caller.
func (m *MemDomain) UpdateExperience(_ context.Context, userID, id int64, in store.ExperienceInput) (store.ExperienceEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, entry := range m.experience[userID] {
		if entry.ID != id {
			continue
		}
		entry.Role = in.Role
		entry.Company = in.Company
		entry.Location = in.Location
		entry.StartDate = in.StartDate
		entry.EndDate = in.EndDate
		entry.IsCurrent = in.IsCurrent
		entry.Highlights = append([]string{}, in.Highlights...)
		entry.UpdatedAt = time.Now().UTC()
		m.experience[userID][i] = entry
		return entry, nil
	}
	return store.ExperienceEntry{}, store.ErrNotFound
}

// DeleteExperience removes an entry owned by the caller.
func (m *MemDomain) DeleteExperience(_ context.Context, userID, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	entries := m.experience[userID]
	for i, entry := range entries {
		if entry.ID == id {
			m.experience[userID] = append(entries[:i], entries[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

// ListEducation returns the caller's education entries.
func (m *MemDomain) ListEducation(_ context.Context, userID int64) ([]store.EducationEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := append([]store.EducationEntry{}, m.education[userID]...)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SortOrder > out[j].SortOrder
	})
	return out, nil
}

// CreateEducation appends an entry to the caller's education history.
func (m *MemDomain) CreateEducation(_ context.Context, userID int64, in store.EducationInput) (store.EducationEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextEducation++
	entry := store.EducationEntry{
		ID:           m.nextEducation,
		UserID:       userID,
		Institution:  in.Institution,
		Degree:       in.Degree,
		FieldOfStudy: in.FieldOfStudy,
		StartDate:    in.StartDate,
		EndDate:      in.EndDate,
		Description:  in.Description,
		SortOrder:    len(m.education[userID]) + 1,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	m.education[userID] = append(m.education[userID], entry)
	return entry, nil
}

// UpdateEducation rewrites an entry owned by the caller.
func (m *MemDomain) UpdateEducation(_ context.Context, userID, id int64, in store.EducationInput) (store.EducationEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, entry := range m.education[userID] {
		if entry.ID != id {
			continue
		}
		entry.Institution = in.Institution
		entry.Degree = in.Degree
		entry.FieldOfStudy = in.FieldOfStudy
		entry.StartDate = in.StartDate
		entry.EndDate = in.EndDate
		entry.Description = in.Description
		entry.UpdatedAt = time.Now().UTC()
		m.education[userID][i] = entry
		return entry, nil
	}
	return store.EducationEntry{}, store.ErrNotFound
}

// DeleteEducation removes an entry owned by the caller.
func (m *MemDomain) DeleteEducation(_ context.Context, userID, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	entries := m.education[userID]
	for i, entry := range entries {
		if entry.ID == id {
			m.education[userID] = append(entries[:i], entries[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

// ---------------------------------------------------------------- skills ----

// ListCandidateSkills returns a candidate's assigned skills.
func (m *MemDomain) ListCandidateSkills(_ context.Context, userID int64) ([]store.CandidateSkill, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]store.CandidateSkill{}, m.candidateSkills[userID]...), nil
}

// AddCandidateSkill assigns a skill idempotently, creating the taxonomy row.
func (m *MemDomain) AddCandidateSkill(_ context.Context, userID int64, name string, proficiency *int, source string) (store.CandidateSkill, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	skill := m.ensureSkillLocked(name)
	for i, existing := range m.candidateSkills[userID] {
		if existing.Skill.ID == skill.ID {
			if source == store.SkillSourceManual {
				existing.Source = store.SkillSourceManual
			}
			if existing.Proficiency == nil {
				existing.Proficiency = proficiency
			}
			m.candidateSkills[userID][i] = existing
			return existing, nil
		}
	}

	assigned := store.CandidateSkill{
		Skill:       skill,
		Source:      source,
		Proficiency: proficiency,
		CreatedAt:   time.Now().UTC(),
	}
	m.candidateSkills[userID] = append(m.candidateSkills[userID], assigned)
	return assigned, nil
}

// UpdateCandidateSkillProficiency changes the level of a held skill.
func (m *MemDomain) UpdateCandidateSkillProficiency(_ context.Context, userID, skillID int64, proficiency *int) (store.CandidateSkill, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, existing := range m.candidateSkills[userID] {
		if existing.Skill.ID == skillID {
			existing.Proficiency = proficiency
			m.candidateSkills[userID][i] = existing
			return existing, nil
		}
	}
	return store.CandidateSkill{}, store.ErrNotFound
}

// RemoveCandidateSkill detaches a skill from a candidate.
func (m *MemDomain) RemoveCandidateSkill(_ context.Context, userID, skillID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	entries := m.candidateSkills[userID]
	for i, existing := range entries {
		if existing.Skill.ID == skillID {
			m.candidateSkills[userID] = append(entries[:i], entries[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

// EnsureSkills upserts taxonomy rows and returns them in input order.
func (m *MemDomain) EnsureSkills(_ context.Context, names []string) ([]store.Skill, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]store.Skill, 0, len(names))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		out = append(out, m.ensureSkillLocked(name))
	}
	return out, nil
}

// ListJobSkills returns the skills required by a listing.
func (m *MemDomain) ListJobSkills(_ context.Context, jobID int64) ([]store.Skill, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]store.Skill{}, m.jobSkills[jobID]...), nil
}

// ReplaceJobSkills swaps a listing's required skills.
func (m *MemDomain) ReplaceJobSkills(_ context.Context, jobID int64, names []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.replaceJobSkillsLocked(jobID, names)
	return nil
}

func (m *MemDomain) ensureSkillLocked(name string) store.Skill {
	slug := store.SkillSlug(name)
	if existing, ok := m.skills[slug]; ok {
		return existing
	}
	m.nextSkill++
	skill := store.Skill{ID: m.nextSkill, Name: strings.TrimSpace(name), Slug: slug}
	m.skills[slug] = skill
	return skill
}

func (m *MemDomain) replaceJobSkillsLocked(jobID int64, names []string) {
	seen := map[string]bool{}
	out := make([]store.Skill, 0, len(names))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		skill := m.ensureSkillLocked(name)
		if seen[skill.Slug] {
			continue
		}
		seen[skill.Slug] = true
		out = append(out, skill)
	}
	m.jobSkills[jobID] = out
}

// ------------------------------------------------------------------- cvs ----

// CreateCV records an upload, rejecting byte-identical repeats.
func (m *MemDomain) CreateCV(_ context.Context, cv store.CV) (store.CV, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, existing := range m.cvs {
		if existing.UserID == cv.UserID && existing.Checksum == cv.Checksum {
			return store.CV{}, store.ErrDuplicateCV
		}
	}
	m.nextCV++
	cv.ID = m.nextCV
	cv.ExtractionStatus = store.ExtractionPending
	cv.CreatedAt = time.Now().UTC()
	m.cvs[cv.ID] = cv
	return cv, nil
}

// ListCVs returns a candidate's uploads, newest first.
func (m *MemDomain) ListCVs(_ context.Context, userID int64) ([]store.CV, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []store.CV
	for _, cv := range m.cvs {
		if cv.UserID == userID {
			out = append(out, cv)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// GetCV loads one upload owned by the caller.
func (m *MemDomain) GetCV(_ context.Context, userID, id int64) (store.CV, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cv, ok := m.cvs[id]
	if !ok || cv.UserID != userID {
		return store.CV{}, store.ErrNotFound
	}
	return cv, nil
}

// SaveCVExtraction stores the extracted text for a CV the caller owns.
func (m *MemDomain) SaveCVExtraction(ctx context.Context, id int64, text, status, errMsg string, at *time.Time) error {
	// Ownership is not part of the store contract here; the handler has
	// already loaded the row through GetCV.
	m.mu.Lock()
	defer m.mu.Unlock()

	cv, ok := m.cvs[id]
	if !ok {
		return store.ErrNotFound
	}
	cv.ExtractedText = text
	cv.ExtractionStatus = status
	cv.ExtractionError = errMsg
	cv.ExtractedAt = at
	m.cvs[id] = cv
	return nil
}

// DeleteCV removes a CV owned by the caller and returns its stored path.
func (m *MemDomain) DeleteCV(_ context.Context, userID, id int64) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cv, ok := m.cvs[id]
	if !ok || cv.UserID != userID {
		return "", store.ErrNotFound
	}
	delete(m.cvs, id)
	return cv.StoredPath, nil
}

// ------------------------------------------------------------------ jobs ----

// CreateJob inserts a draft listing for the recruiter.
func (m *MemDomain) CreateJob(_ context.Context, ownerID int64, in store.JobInput) (store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextJob++
	now := time.Now().UTC()
	job := store.Job{
		ID:              m.nextJob,
		OwnerUserID:     ownerID,
		Company:         in.Company,
		Title:           in.Title,
		Description:     in.Description,
		Requirements:    append([]string{}, in.Requirements...),
		Location:        in.Location,
		WorkMode:        in.WorkMode,
		EmploymentType:  in.EmploymentType,
		ExperienceLevel: in.ExperienceLevel,
		SalaryMin:       in.SalaryMin,
		SalaryMax:       in.SalaryMax,
		SalaryCurrency:  in.SalaryCurrency,
		Status:          store.StatusDraft,
		CreatedAt:       now,
		UpdatedAt:       now,
		OwnerName:       m.userName(ownerID),
	}
	m.jobs[job.ID] = job
	m.replaceJobSkillsLocked(job.ID, in.Skills)
	return m.hydrateLocked(job), nil
}

// UpdateJob rewrites an owned listing.
func (m *MemDomain) UpdateJob(_ context.Context, ownerID, jobID int64, in store.JobInput) (store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[jobID]
	if !ok || job.OwnerUserID != ownerID {
		return store.Job{}, store.ErrNotFound
	}
	job.Company = in.Company
	job.Title = in.Title
	job.Description = in.Description
	job.Requirements = append([]string{}, in.Requirements...)
	job.Location = in.Location
	job.WorkMode = in.WorkMode
	job.EmploymentType = in.EmploymentType
	job.ExperienceLevel = in.ExperienceLevel
	job.SalaryMin = in.SalaryMin
	job.SalaryMax = in.SalaryMax
	job.SalaryCurrency = in.SalaryCurrency
	job.UpdatedAt = time.Now().UTC()
	m.jobs[jobID] = job
	m.replaceJobSkillsLocked(jobID, in.Skills)
	return m.hydrateLocked(job), nil
}

// SetJobStatus publishes, closes or reopens an owned listing.
func (m *MemDomain) SetJobStatus(_ context.Context, ownerID, jobID int64, status string) (store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[jobID]
	if !ok || job.OwnerUserID != ownerID {
		return store.Job{}, store.ErrNotFound
	}
	job.Status = status
	if status == store.StatusOpen && job.PublishedAt == nil {
		now := time.Now().UTC()
		job.PublishedAt = &now
	}
	job.UpdatedAt = time.Now().UTC()
	m.jobs[jobID] = job
	return m.hydrateLocked(job), nil
}

// GetOwnedJob loads a listing only when the recruiter owns it.
func (m *MemDomain) GetOwnedJob(_ context.Context, ownerID, jobID int64) (store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[jobID]
	if !ok || job.OwnerUserID != ownerID {
		return store.Job{}, store.ErrNotFound
	}
	return m.hydrateLocked(job), nil
}

// GetJob loads a listing regardless of owner.
func (m *MemDomain) GetJob(_ context.Context, jobID int64) (store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[jobID]
	if !ok {
		return store.Job{}, store.ErrNotFound
	}
	return m.hydrateLocked(job), nil
}

// ListOwnedJobs returns a recruiter's listings with applicant counts.
func (m *MemDomain) ListOwnedJobs(_ context.Context, ownerID int64, status string) ([]store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []store.Job
	for _, job := range m.jobs {
		if job.OwnerUserID != ownerID {
			continue
		}
		if status != "" && job.Status != status {
			continue
		}
		out = append(out, m.hydrateLocked(job))
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// ListOpenJobs returns published listings, newest first.
func (m *MemDomain) ListOpenJobs(_ context.Context, limit int) ([]store.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if limit <= 0 {
		limit = 20
	}
	var out []store.Job
	for _, job := range m.jobs {
		if job.Status == store.StatusOpen {
			out = append(out, m.hydrateLocked(job))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SearchJobs returns open listings matching the filters plus the total count.
func (m *MemDomain) SearchJobs(_ context.Context, search store.JobSearch) ([]store.Job, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	limit := search.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := search.Offset
	if offset < 0 {
		offset = 0
	}

	tokens := strings.Fields(strings.ToLower(search.Query))
	skillFilter := make([]string, 0, len(search.Skills))
	for _, skill := range search.Skills {
		if slug := store.SkillSlug(skill); slug != "" {
			skillFilter = append(skillFilter, slug)
		}
	}

	var matches []store.Job
	for _, raw := range m.jobs {
		job := m.hydrateLocked(raw)
		if job.Status != store.StatusOpen {
			continue
		}
		if search.Location != "" &&
			!strings.Contains(strings.ToLower(job.Location), strings.ToLower(search.Location)) {
			continue
		}
		if search.WorkMode != "" && job.WorkMode != search.WorkMode {
			continue
		}
		if search.EmploymentType != "" && job.EmploymentType != search.EmploymentType {
			continue
		}
		if search.Experience != "" && job.ExperienceLevel != search.Experience {
			continue
		}
		if len(skillFilter) > 0 && !jobMatchesSkills(job, skillFilter) {
			continue
		}
		if !matchesTokens(job, tokens) {
			continue
		}
		matches = append(matches, m.hydrateLocked(job))
	}

	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].CreatedAt.After(matches[j].CreatedAt)
	})
	total := len(matches)
	if offset >= total {
		return []store.Job{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matches[offset:end], total, nil
}

func jobMatchesSkills(job store.Job, slugs []string) bool {
	held := map[string]bool{}
	for _, skill := range job.Skills {
		held[skill.Slug] = true
	}
	for _, slug := range slugs {
		if held[slug] {
			return true
		}
	}
	return false
}

func matchesTokens(job store.Job, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	haystack := strings.ToLower(strings.Join([]string{
		job.Title, job.Company, job.Description, job.Location,
	}, " "))
	for _, skill := range job.Skills {
		haystack += " " + strings.ToLower(skill.Name)
	}
	for _, token := range tokens {
		if !strings.Contains(haystack, token) {
			return false
		}
	}
	return true
}

// hydrateLocked fills the derived fields (skills, applicant count, owner name)
// while the caller already holds the lock.
func (m *MemDomain) hydrateLocked(job store.Job) store.Job {
	job.Skills = append([]store.Skill{}, m.jobSkills[job.ID]...)
	job.OwnerName = m.userName(job.OwnerUserID)

	applicants := 0
	for _, app := range m.applications {
		if app.JobID == job.ID {
			applicants++
		}
	}
	job.Applicants = applicants
	return job
}

// ---------------------------------------------------------- applications ----

// CreateApplication files an application, rejecting duplicates.
func (m *MemDomain) CreateApplication(_ context.Context, jobID, candidateID int64, cvID *int64, coverNote string) (store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, existing := range m.applications {
		if existing.JobID == jobID && existing.CandidateID == candidateID {
			return store.Application{}, store.ErrDuplicateApplication
		}
	}
	job, ok := m.jobs[jobID]
	if !ok {
		return store.Application{}, store.ErrNotFound
	}

	m.nextApplication++
	now := time.Now().UTC()
	app := store.Application{
		ID:             m.nextApplication,
		JobID:          jobID,
		CandidateID:    candidateID,
		CVID:           cvID,
		Status:         store.StageApplied,
		CoverNote:      coverNote,
		AppliedAt:      now,
		UpdatedAt:      now,
		JobTitle:       job.Title,
		JobLocation:    job.Location,
		JobCompany:     job.Company,
		JobStatus:      job.Status,
		CandidateName:  m.userName(candidateID),
		CandidateEmail: m.userEmail(candidateID),
	}
	m.applications[app.ID] = app
	m.recordEventLocked(app.ID, candidateID, "applied", "", app.Status, now)
	return m.hydrateApplicationLocked(app), nil
}

// ListCandidateApplications returns a candidate's applications, newest first.
func (m *MemDomain) ListCandidateApplications(_ context.Context, candidateID int64, status string) ([]store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []store.Application
	for _, app := range m.applications {
		if app.CandidateID != candidateID {
			continue
		}
		if status != "" && app.Status != status {
			continue
		}
		out = append(out, m.hydrateApplicationLocked(app))
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].AppliedAt.After(out[j].AppliedAt)
	})
	return out, nil
}

// HasApplied reports whether the candidate already applied to the job.
func (m *MemDomain) HasApplied(_ context.Context, candidateID, jobID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, app := range m.applications {
		if app.CandidateID == candidateID && app.JobID == jobID {
			return true, nil
		}
	}
	return false, nil
}

// GetCandidateApplication loads the caller's application for a job.
func (m *MemDomain) GetCandidateApplication(_ context.Context, candidateID, jobID int64) (store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, app := range m.applications {
		if app.CandidateID == candidateID && app.JobID == jobID {
			return m.hydrateApplicationLocked(app), nil
		}
	}
	return store.Application{}, store.ErrNotFound
}

// ListJobApplications returns applications for one owned listing.
func (m *MemDomain) ListJobApplications(_ context.Context, ownerID, jobID int64, status string) ([]store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[jobID]
	if !ok || job.OwnerUserID != ownerID {
		return nil, store.ErrNotFound
	}

	var out []store.Application
	for _, app := range m.applications {
		if app.JobID != jobID {
			continue
		}
		if status != "" && app.Status != status {
			continue
		}
		out = append(out, m.hydrateApplicationLocked(app))
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].AppliedAt.After(out[j].AppliedAt)
	})
	return out, nil
}

// ListRecruiterApplications aggregates applications across owned listings.
func (m *MemDomain) ListRecruiterApplications(_ context.Context, ownerID int64, filter store.ApplicationFilter) ([]store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ownedJobs := map[int64]bool{}
	for _, job := range m.jobs {
		if job.OwnerUserID == ownerID {
			ownedJobs[job.ID] = true
		}
	}

	needle := strings.ToLower(strings.TrimSpace(filter.Query))
	var out []store.Application
	for _, app := range m.applications {
		if !ownedJobs[app.JobID] {
			continue
		}
		if filter.Status != "" && app.Status != filter.Status {
			continue
		}
		if filter.JobID > 0 && app.JobID != filter.JobID {
			continue
		}
		hydrated := m.hydrateApplicationLocked(app)
		if needle != "" && !applicationMatchesQuery(hydrated, needle) {
			continue
		}
		out = append(out, hydrated)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].AppliedAt.After(out[j].AppliedAt)
	})

	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	if offset >= len(out) {
		return []store.Application{}, nil
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end], nil
}

func applicationMatchesQuery(app store.Application, needle string) bool {
	fields := []string{app.CandidateName, app.CandidateEmail, app.JobTitle}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	for _, skill := range app.Skills {
		if strings.Contains(strings.ToLower(skill.Skill.Name), needle) {
			return true
		}
	}
	return false
}

// UpdateApplicationStatus moves an application on an owned listing.
func (m *MemDomain) UpdateApplicationStatus(_ context.Context, ownerID, applicationID int64, status string) (store.Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	app, ok := m.applications[applicationID]
	if !ok {
		return store.Application{}, store.ErrNotFound
	}
	job, ok := m.jobs[app.JobID]
	if !ok || job.OwnerUserID != ownerID {
		return store.Application{}, store.ErrNotFound
	}

	previous := app.Status
	app.Status = status
	app.UpdatedAt = time.Now().UTC()
	m.applications[applicationID] = app
	if previous != status {
		m.recordEventLocked(app.ID, ownerID, "status_changed", previous, status, app.UpdatedAt)
	}
	return m.hydrateApplicationLocked(app), nil
}

// PipelineCounts returns the funnel with stage-to-stage conversions.
func (m *MemDomain) PipelineCounts(_ context.Context, ownerID int64) ([]store.StageCount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	counts := map[string]int{}
	for _, app := range m.applications {
		job, ok := m.jobs[app.JobID]
		if !ok || job.OwnerUserID != ownerID {
			continue
		}
		counts[app.Status]++
	}

	order := store.ApplicationStages
	out := make([]store.StageCount, 0, len(order))
	for i, stage := range order {
		entry := store.StageCount{Stage: stage, Count: counts[stage]}
		switch {
		case i == 0:
		case stage == store.StageRejected:
			if counts[store.StageApplied] > 0 {
				value := counts[stage] * 100 / counts[store.StageApplied]
				entry.Conversion = &value
			}
		default:
			if previous := counts[order[i-1]]; previous > 0 {
				value := counts[stage] * 100 / previous
				entry.Conversion = &value
			}
		}
		out = append(out, entry)
	}
	return out, nil
}

// RecentEvents returns the newest activity across a recruiter's listings.
func (m *MemDomain) RecentEvents(_ context.Context, ownerID int64, limit int) ([]store.ActivityEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	ownedJobs := map[int64]bool{}
	for _, job := range m.jobs {
		if job.OwnerUserID == ownerID {
			ownedJobs[job.ID] = true
		}
	}

	out := make([]store.ActivityEvent, 0, limit)
	for i := len(m.events) - 1; i >= 0 && len(out) < limit; i-- {
		event := m.events[i]
		app, ok := m.applications[event.ApplicationID]
		if !ok || !ownedJobs[app.JobID] {
			continue
		}
		if job, ok := m.jobs[app.JobID]; ok {
			event.JobTitle = job.Title
		}
		event.CandidateName = m.userName(app.CandidateID)
		out = append(out, event)
	}
	return out, nil
}

// hydrateApplicationLocked fills joined projections while holding the lock.
func (m *MemDomain) hydrateApplicationLocked(app store.Application) store.Application {
	if job, ok := m.jobs[app.JobID]; ok {
		app.JobTitle = job.Title
		app.JobLocation = job.Location
		app.JobCompany = job.Company
		app.JobStatus = job.Status
	}
	app.CandidateName = m.userName(app.CandidateID)
	app.CandidateEmail = m.userEmail(app.CandidateID)
	app.Skills = append([]store.CandidateSkill{}, m.candidateSkills[app.CandidateID]...)
	if app.CVID != nil {
		if cv, ok := m.cvs[*app.CVID]; ok {
			app.CVName = cv.OriginalName
		}
	}
	return app
}

func (m *MemDomain) recordEventLocked(applicationID, actorID int64, kind, from, to string, at time.Time) {
	m.nextEvent++
	m.events = append(m.events, store.ActivityEvent{
		ID:            m.nextEvent,
		Kind:          kind,
		ActorName:     m.userName(actorID),
		ActorID:       &actorID,
		FromStatus:    from,
		ToStatus:      to,
		ApplicationID: applicationID,
		CreatedAt:     at,
	})
}
