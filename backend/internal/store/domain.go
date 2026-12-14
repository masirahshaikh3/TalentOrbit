package store

import (
	"context"
	"time"
)

// Domain statuses. The database CHECK constraints mirror these values.
const (
	StatusDraft  = "draft"
	StatusOpen   = "open"
	StatusClosed = "closed"

	// Application stages, in pipeline order.
	StageApplied   = "applied"
	StageScreening = "screening"
	StageInterview = "interview"
	StageOffer     = "offer"
	StageRejected  = "rejected"
)

// ApplicationStages lists every valid stage in pipeline order.
var ApplicationStages = []string{
	StageApplied, StageScreening, StageInterview, StageOffer, StageRejected,
}

// ValidStage reports whether s is an application stage the API accepts.
func ValidStage(s string) bool {
	for _, stage := range ApplicationStages {
		if stage == s {
			return true
		}
	}
	return false
}

// ValidJobStatus reports whether s is a job status the API accepts.
func ValidJobStatus(s string) bool {
	return s == StatusDraft || s == StatusOpen || s == StatusClosed
}

// Skill provenance.
const (
	SkillSourceManual = "manual"
	SkillSourceCV     = "cv"
)

// CV extraction outcomes.
const (
	ExtractionPending  = "pending"
	ExtractionComplete = "complete"
	ExtractionFailed   = "failed"
)

// ------------------------------------------------------------- profiles ----

// CandidateProfile is the candidate_profiles row owned by one account.
// Zero-value strings mean "not filled in yet".
type CandidateProfile struct {
	UserID         int64
	Headline       string
	Summary        string
	Location       string
	PortfolioURL   string
	OpenToWork     bool
	DesiredRoles   []string
	WorkMode       string
	NoticePeriod   string
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ProfileUpdate carries the writable profile fields and is applied as a full
// replacement: the caller sends the whole profile, empty strings clear a field.
// Salary bounds use pointers because 0 is a legitimate value while "unset" is
// expressed as NULL.
type ProfileUpdate struct {
	Headline       string
	Summary        string
	Location       string
	PortfolioURL   string
	OpenToWork     bool
	DesiredRoles   []string
	WorkMode       string // "" clears
	NoticePeriod   string
	SalaryMin      *int
	SalaryMax      *int
	SalaryCurrency string // "" clears
}

// ExperienceEntry is one row of profile_experience.
type ExperienceEntry struct {
	ID         int64
	UserID     int64
	Role       string
	Company    string
	Location   string
	StartDate  time.Time
	EndDate    *time.Time
	IsCurrent  bool
	Highlights []string
	SortOrder  int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ExperienceInput is the writable subset of ExperienceEntry.
type ExperienceInput struct {
	Role       string
	Company    string
	Location   string
	StartDate  time.Time
	EndDate    *time.Time
	IsCurrent  bool
	Highlights []string
}

// EducationEntry is one row of profile_education.
type EducationEntry struct {
	ID           int64
	UserID       int64
	Institution  string
	Degree       string
	FieldOfStudy string
	StartDate    *time.Time
	EndDate      *time.Time
	Description  string
	SortOrder    int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// EducationInput is the writable subset of EducationEntry.
type EducationInput struct {
	Institution  string
	Degree       string
	FieldOfStudy string
	StartDate    *time.Time
	EndDate      *time.Time
	Description  string
}

// ProfileStore persists everything under the candidate profile page.
type ProfileStore interface {
	// GetProfile returns ErrNotFound when the account has no profile row yet.
	GetProfile(ctx context.Context, userID int64) (CandidateProfile, error)
	// UpsertProfile creates or updates the caller's own profile row.
	UpsertProfile(ctx context.Context, userID int64, in ProfileUpdate) (CandidateProfile, error)

	ListExperience(ctx context.Context, userID int64) ([]ExperienceEntry, error)
	CreateExperience(ctx context.Context, userID int64, in ExperienceInput) (ExperienceEntry, error)
	// UpdateExperience and DeleteExperience return ErrNotFound when the entry
	// belongs to a different account, so ownership never leaks existence.
	UpdateExperience(ctx context.Context, userID, id int64, in ExperienceInput) (ExperienceEntry, error)
	DeleteExperience(ctx context.Context, userID, id int64) error

	ListEducation(ctx context.Context, userID int64) ([]EducationEntry, error)
	CreateEducation(ctx context.Context, userID int64, in EducationInput) (EducationEntry, error)
	UpdateEducation(ctx context.Context, userID, id int64, in EducationInput) (EducationEntry, error)
	DeleteEducation(ctx context.Context, userID, id int64) error
}

// ---------------------------------------------------------------- skills ----

// Skill is one row of the shared taxonomy.
type Skill struct {
	ID   int64
	Name string
	Slug string
}

// CandidateSkill is a skill assigned to a candidate account.
type CandidateSkill struct {
	Skill       Skill
	Source      string
	Proficiency *int
	CreatedAt   time.Time
}

// SkillStore persists the taxonomy and its assignments.
type SkillStore interface {
	ListCandidateSkills(ctx context.Context, userID int64) ([]CandidateSkill, error)
	// AddCandidateSkill is idempotent: adding a skill the account already has
	// returns the existing row instead of failing.
	AddCandidateSkill(ctx context.Context, userID int64, name string, proficiency *int, source string) (CandidateSkill, error)
	// UpdateCandidateSkillProficiency changes only the self-assessed level.
	UpdateCandidateSkillProficiency(ctx context.Context, userID, skillID int64, proficiency *int) (CandidateSkill, error)
	RemoveCandidateSkill(ctx context.Context, userID, skillID int64) error
	// EnsureSkills upserts taxonomy rows and returns them ordered like input.
	EnsureSkills(ctx context.Context, names []string) ([]Skill, error)
	ListJobSkills(ctx context.Context, jobID int64) ([]Skill, error)
	// ReplaceJobSkills swaps a listing's skills in one statement set.
	ReplaceJobSkills(ctx context.Context, jobID int64, names []string) error
}

// ------------------------------------------------------------------- cvs ----

// CV is one uploaded resume. ExtractedText is only populated by GetCV;
// list queries leave it empty to keep responses small.
type CV struct {
	ID               int64
	UserID           int64
	OriginalName     string
	StoredPath       string
	MimeType         string
	SizeBytes        int64
	Checksum         string
	ExtractedText    string
	ExtractionStatus string
	ExtractionError  string
	ExtractedAt      *time.Time
	CreatedAt        time.Time
}

// CVStore persists uploaded resumes and their extracted text.
type CVStore interface {
	CreateCV(ctx context.Context, cv CV) (CV, error)
	ListCVs(ctx context.Context, userID int64) ([]CV, error)
	// GetCV enforces ownership: another account's row is ErrNotFound.
	GetCV(ctx context.Context, userID, id int64) (CV, error)
	SaveCVExtraction(ctx context.Context, id int64, text, status, errMsg string, at *time.Time) error
	// DeleteCV removes the row and returns its stored path so the caller can
	// unlink the file; a mismatched owner yields ErrNotFound.
	DeleteCV(ctx context.Context, userID, id int64) (string, error)
}

// ------------------------------------------------------------------ jobs ----

// Job is a listing. OwnerUserID is the recruiter who created it.
type Job struct {
	ID              int64
	OwnerUserID     int64
	Company         string
	Title           string
	Description     string
	Requirements    []string
	Location        string
	WorkMode        string
	EmploymentType  string
	ExperienceLevel string
	SalaryMin       *int
	SalaryMax       *int
	SalaryCurrency  string
	Status          string
	PublishedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time

	// Populated by list/search queries, zero otherwise.
	Skills     []Skill
	Applicants int
	OwnerName  string
}

// JobInput is the writable subset of Job.
type JobInput struct {
	Company         string
	Title           string
	Description     string
	Requirements    []string
	Location        string
	WorkMode        string
	EmploymentType  string
	ExperienceLevel string
	SalaryMin       *int
	SalaryMax       *int
	SalaryCurrency  string
	Skills          []string
}

// JobSearch describes a candidate-facing job board query. Only listings with
// status "open" are ever returned.
type JobSearch struct {
	Query          string
	Location       string
	WorkMode       string
	EmploymentType string
	Experience     string
	Skills         []string
	Limit          int
	Offset         int
}

// JobStore persists listings.
type JobStore interface {
	CreateJob(ctx context.Context, ownerID int64, in JobInput) (Job, error)
	UpdateJob(ctx context.Context, ownerID, jobID int64, in JobInput) (Job, error)
	// SetJobStatus publishes, closes or reopens an owned listing.
	SetJobStatus(ctx context.Context, ownerID, jobID int64, status string) (Job, error)
	// GetOwnedJob scopes to the recruiter; someone else's job is ErrNotFound.
	GetOwnedJob(ctx context.Context, ownerID, jobID int64) (Job, error)
	// GetJob loads a listing regardless of owner (used for public reads).
	GetJob(ctx context.Context, jobID int64) (Job, error)
	// ListOwnedJobs returns the recruiter's listings with applicant counts.
	ListOwnedJobs(ctx context.Context, ownerID int64, status string) ([]Job, error)
	// SearchJobs returns open listings matching the filters plus the total
	// count before limit/offset, so the UI can paginate.
	SearchJobs(ctx context.Context, search JobSearch) ([]Job, int, error)
	// ListOpenJobs returns open listings ordered by recency (dashboards).
	ListOpenJobs(ctx context.Context, limit int) ([]Job, error)
}

// ---------------------------------------------------------- applications ----

// Application is one application row. The joined fields (JobTitle, ...) are
// filled by the list queries and left empty by CreateApplication.
type Application struct {
	ID          int64
	JobID       int64
	CandidateID int64
	CVID        *int64
	Status      string
	CoverNote   string
	AppliedAt   time.Time
	UpdatedAt   time.Time

	// Joined projections, populated by list queries.
	JobTitle       string
	JobLocation    string
	JobCompany     string
	JobStatus      string
	CandidateName  string
	CandidateEmail string
	CVName         string
	// Skills holds the candidate's skills (list queries only).
	Skills []CandidateSkill
}

// ApplicationFilter narrows a recruiter's application list.
type ApplicationFilter struct {
	Status string
	JobID  int64
	Query  string
	Limit  int
	Offset int
}

// StageCount is one funnel bucket for the pipeline view.
type StageCount struct {
	Stage      string
	Count      int
	Conversion *int // share of the previous stage that reached this one
}

// ApplicationStore persists applications and their event history.
type ApplicationStore interface {
	// CreateApplication rejects a second application to the same job with
	// ErrDuplicateApplication.
	CreateApplication(ctx context.Context, jobID, candidateID int64, cvID *int64, coverNote string) (Application, error)
	// ListCandidateApplications returns the candidate's own applications,
	// newest first, optionally filtered by stage.
	ListCandidateApplications(ctx context.Context, candidateID int64, status string) ([]Application, error)
	HasApplied(ctx context.Context, candidateID, jobID int64) (bool, error)
	// GetCandidateApplication returns the caller's application for a job.
	GetCandidateApplication(ctx context.Context, candidateID, jobID int64) (Application, error)

	// ListJobApplications returns applications for one owned listing.
	ListJobApplications(ctx context.Context, ownerID, jobID int64, status string) ([]Application, error)
	// ListRecruiterApplications aggregates across all listings the recruiter owns.
	ListRecruiterApplications(ctx context.Context, ownerID int64, filter ApplicationFilter) ([]Application, error)
	// UpdateApplicationStatus moves an application on an owned listing and
	// records an application_events row.
	UpdateApplicationStatus(ctx context.Context, ownerID, applicationID int64, status string) (Application, error)

	// PipelineCounts returns stage buckets for the recruiter's own jobs.
	PipelineCounts(ctx context.Context, ownerID int64) ([]StageCount, error)
	// RecentEvents returns the newest activity rows across owned jobs.
	RecentEvents(ctx context.Context, ownerID int64, limit int) ([]ActivityEvent, error)
}

// ActivityEvent is one row of the recruiter activity feed.
type ActivityEvent struct {
	ID            int64
	Kind          string // "applied" | "status_changed"
	ActorName     string
	ActorID       *int64
	FromStatus    string
	ToStatus      string
	JobTitle      string
	CandidateName string
	ApplicationID int64
	CreatedAt     time.Time
}
