package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// publishJobFor is the common setup: a recruiter with one open listing.
func publishJobFor(t *testing.T, env *testEnv) (recruiter []*http.Cookie, jobID float64) {
	t.Helper()
	recruiter = registerAndLogin(t, env, recruiterRegistration("grace"))
	jobID = createJob(t, env, recruiter, jobPayload("Backend Engineer", "Lisbon", "Full-time"))
	publishJob(t, env, recruiter, jobID)
	return recruiter, jobID
}

// applyWithCV uploads a CV for the candidate and applies to the job.
func applyWithCV(t *testing.T, env *testEnv, candidate []*http.Cookie, jobID float64) *applyResult {
	t.Helper()

	upload := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", candidate,
		"file", "resume.docx", buildDOCX("Skills: Go, PostgreSQL"))
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status = %d (body: %s)", upload.Code, upload.Body.String())
	}
	cvID := int64(decodeBody(t, upload)["cv"].(map[string]any)["id"].(float64))

	return applyWithExistingCV(t, env, candidate, jobID, cvID)
}

// applyWithExistingCV files an application using an already-uploaded CV.
func applyWithExistingCV(t *testing.T, env *testEnv, candidate []*http.Cookie,
	jobID float64, cvID int64) *applyResult {
	t.Helper()

	rec := authedJSON(env, http.MethodPost,
		"/api/v1/candidate/jobs/"+formatID(jobID)+"/apply", candidate,
		map[string]any{"cv_id": cvID, "cover_note": "I would love to work on your payments team."})
	return &applyResult{rec: rec}
}

// applyResult carries the response of an application attempt.
type applyResult struct {
	rec *httptest.ResponseRecorder
}

func TestApplyToListingAndTrackStatus(t *testing.T) {
	env := newTestEnv(t)
	recruiter, jobID := publishJobFor(t, env)
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	result := applyWithCV(t, env, candidate, jobID)
	if result.rec.Code != http.StatusCreated {
		t.Fatalf("apply status = %d, want %d (body: %s)", result.rec.Code, http.StatusCreated, result.rec.Body.String())
	}
	application := decodeBody(t, result.rec)["application"].(map[string]any)
	if application["status"] != "applied" {
		t.Errorf("status = %v, want applied", application["status"])
	}
	if application["cv_name"] != "resume.docx" {
		t.Errorf("cv_name = %v", application["cv_name"])
	}
	if application["job_title"] != "Backend Engineer" {
		t.Errorf("job_title = %v", application["job_title"])
	}

	// The job detail now reports the application.
	detail := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs/"+formatID(jobID), candidate))
	if detail["job"].(map[string]any)["has_applied"] != true {
		t.Error("has_applied should be true after applying")
	}

	// The candidate sees it in their list.
	mine := decodeBody(t, authedGET(env, "/api/v1/candidate/applications", candidate))
	apps := mine["applications"].([]any)
	if len(apps) != 1 {
		t.Fatalf("application count = %d, want 1", len(apps))
	}

	// The recruiter sees it too, with the candidate's skills attached.
	theirs := decodeBody(t, authedGET(env,
		"/api/v1/recruiter/jobs/"+formatID(jobID)+"/applications", recruiter))
	apps = theirs["applications"].([]any)
	if len(apps) != 1 {
		t.Fatalf("recruiter sees %d applications, want 1", len(apps))
	}
	entry := apps[0].(map[string]any)
	if entry["candidate_name"] != "Ada Lovelace" {
		t.Errorf("candidate_name = %v", entry["candidate_name"])
	}
	if skills := entry["skills"].([]any); len(skills) == 0 {
		t.Error("expected the candidate's skills on the recruiter view")
	}

	// Move the candidate through the pipeline.
	update := authedJSON(env, http.MethodPatch,
		"/api/v1/recruiter/applications/"+formatID(entry["id"].(float64)), recruiter,
		map[string]any{"status": "interview"})
	if update.Code != http.StatusOK {
		t.Fatalf("status update = %d (body: %s)", update.Code, update.Body.String())
	}
	if status := decodeBody(t, update)["application"].(map[string]any)["status"]; status != "interview" {
		t.Errorf("status = %v, want interview", status)
	}

	// The pipeline reflects it.
	pipeline := decodeBody(t, authedGET(env, "/api/v1/recruiter/pipeline", recruiter))
	stages := pipeline["stages"].([]any)
	counts := map[string]float64{}
	for _, raw := range stages {
		stage := raw.(map[string]any)
		counts[stage["stage"].(string)] = stage["count"].(float64)
	}
	if counts["interview"] != 1 || counts["applied"] != 0 {
		t.Errorf("pipeline counts = %v", counts)
	}
	if pipeline["total"].(float64) != 1 {
		t.Errorf("total = %v, want 1", pipeline["total"])
	}
}

func TestDuplicateApplicationIsRejected(t *testing.T) {
	env := newTestEnv(t)
	_, jobID := publishJobFor(t, env)
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	upload := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", candidate,
		"file", "resume.docx", buildDOCX("Skills: Go, PostgreSQL"))
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status = %d (body: %s)", upload.Code, upload.Body.String())
	}
	cvID := int64(decodeBody(t, upload)["cv"].(map[string]any)["id"].(float64))

	applyWithExistingCV(t, env, candidate, jobID, cvID)
	second := applyWithExistingCV(t, env, candidate, jobID, cvID)

	if second.rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want %d (body: %s)", second.rec.Code, http.StatusConflict, second.rec.Body.String())
	}
	if got := decodeError(t, second.rec).Error.Code; got != "already_applied" {
		t.Errorf("error.code = %q, want already_applied", got)
	}

	apps := decodeBody(t, authedGET(env, "/api/v1/candidate/applications", candidate))["applications"].([]any)
	if len(apps) != 1 {
		t.Errorf("application count = %d, want 1", len(apps))
	}
}

func TestApplyToClosedJobIsRejected(t *testing.T) {
	env := newTestEnv(t)
	recruiter, jobID := publishJobFor(t, env)
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	authedJSON(env, http.MethodPost,
		"/api/v1/recruiter/jobs/"+formatID(jobID)+"/close", recruiter, map[string]any{})

	result := applyWithCV(t, env, candidate, jobID)
	if result.rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d (body: %s)", result.rec.Code, http.StatusConflict, result.rec.Body.String())
	}
	if got := decodeError(t, result.rec).Error.Code; got != "job_closed" {
		t.Errorf("error.code = %q, want job_closed", got)
	}
}

func TestApplyRequiresOwnedCVAndCoverNote(t *testing.T) {
	env := newTestEnv(t)
	_, jobID := publishJobFor(t, env)
	ada := registerAndLogin(t, env, candidateRegistration("ada"))
	bob := registerAndLogin(t, env, candidateRegistration("bob"))

	// Bob's CV cannot be used by Ada.
	upload := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", bob,
		"file", "bob.docx", buildDOCX("Bob's CV"))
	bobCV := int64(decodeBody(t, upload)["cv"].(map[string]any)["id"].(float64))

	rec := authedJSON(env, http.MethodPost,
		"/api/v1/candidate/jobs/"+formatID(jobID)+"/apply", ada,
		map[string]any{"cv_id": bobCV, "cover_note": "please"})
	if rec.Code != http.StatusNotFound {
		t.Errorf("foreign cv status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	// A cover note is required.
	upload = env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", ada,
		"file", "ada.docx", buildDOCX("Ada's CV"))
	adaCV := int64(decodeBody(t, upload)["cv"].(map[string]any)["id"].(float64))

	rec = authedJSON(env, http.MethodPost,
		"/api/v1/candidate/jobs/"+formatID(jobID)+"/apply", ada,
		map[string]any{"cv_id": adaCV, "cover_note": ""})
	fields := fieldErrorsFrom(t, rec)
	if _, ok := fields["cover_note"]; !ok {
		t.Errorf("expected cover_note error, got %v", fields)
	}
}

func TestRecruiterApplicationVisibilityIsScopedToOwnJobs(t *testing.T) {
	env := newTestEnv(t)
	grace, jobID := publishJobFor(t, env)
	katherine := registerAndLogin(t, env, recruiterRegistration("katherine"))
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))
	applyWithCV(t, env, candidate, jobID)

	// Another recruiter cannot read the listing's applications...
	rec := authedGET(env, "/api/v1/recruiter/jobs/"+formatID(jobID)+"/applications", katherine)
	if rec.Code != http.StatusNotFound {
		t.Errorf("foreign job applications status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	// ...and their aggregate list stays empty.
	list := decodeBody(t, authedGET(env, "/api/v1/recruiter/applications", katherine))
	if apps := list["applications"].([]any); len(apps) != 0 {
		t.Errorf("foreign applications = %v, want none", apps)
	}
	// ...and they cannot move the status.
	update := authedJSON(env, http.MethodPatch,
		"/api/v1/recruiter/applications/"+formatID(firstApplicationID(t, env, grace)), katherine,
		map[string]any{"status": "rejected"})
	if update.Code != http.StatusNotFound {
		t.Errorf("foreign status update = %d, want %d", update.Code, http.StatusNotFound)
	}
}

func TestApplicationRoleGuards(t *testing.T) {
	env := newTestEnv(t)
	_, jobID := publishJobFor(t, env)
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	// Candidates cannot touch recruiter endpoints.
	for _, target := range []string{
		"/api/v1/recruiter/applications",
		"/api/v1/recruiter/pipeline",
		"/api/v1/recruiter/candidates",
	} {
		if rec := authedGET(env, target, candidate); rec.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusForbidden)
		}
	}
	rec := authedJSON(env, http.MethodPost, "/api/v1/recruiter/jobs", candidate, jobPayload("x", "y", "Full-time"))
	if rec.Code != http.StatusForbidden {
		t.Errorf("candidate creating a job: status = %d, want %d", rec.Code, http.StatusForbidden)
	}

	// Recruiters cannot apply or read the candidate's own applications.
	recruiter := registerAndLogin(t, env, recruiterRegistration("grace2"))
	apply := authedJSON(env, http.MethodPost,
		"/api/v1/candidate/jobs/"+formatID(jobID)+"/apply", recruiter,
		map[string]any{"cover_note": "hi"})
	if apply.Code != http.StatusForbidden {
		t.Errorf("recruiter applying: status = %d, want %d", apply.Code, http.StatusForbidden)
	}
}

func TestRecruiterTalentPoolAndDashboards(t *testing.T) {
	env := newTestEnv(t)
	recruiter, jobID := publishJobFor(t, env)
	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	// Give the candidate skills, then apply.
	for _, name := range []string{"Go", "Kubernetes"} {
		if rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", candidate,
			map[string]any{"name": name}); rec.Code != http.StatusCreated {
			t.Fatalf("add skill status = %d", rec.Code)
		}
	}
	applyWithCV(t, env, candidate, jobID)

	// Talent pool lists the candidate with their skills.
	pool := decodeBody(t, authedGET(env, "/api/v1/recruiter/candidates", recruiter))
	entries := pool["candidates"].([]any)
	if len(entries) != 1 {
		t.Fatalf("pool size = %d, want 1", len(entries))
	}
	entry := entries[0].(map[string]any)
	if entry["name"] != "Ada Lovelace" {
		t.Errorf("name = %v", entry["name"])
	}
	// Go and Kubernetes were added by hand; PostgreSQL came out of the CV the
	// candidate applied with.
	if skills := entry["skills"].([]any); len(skills) != 3 {
		t.Errorf("skills = %v, want 3", skills)
	}

	// Recruiter dashboard reports real counts and recent activity.
	dashboard := decodeBody(t, authedGET(env, "/api/v1/recruiter/dashboard", recruiter))
	counts := dashboard["counts"].(map[string]any)
	if counts["open_jobs"].(float64) != 1 {
		t.Errorf("open_jobs = %v", counts["open_jobs"])
	}
	if counts["total_applicants"].(float64) != 1 {
		t.Errorf("total_applicants = %v", counts["total_applicants"])
	}
	activity := dashboard["recent_activity"].([]any)
	if len(activity) == 0 {
		t.Error("expected activity entries after an application")
	}

	// Candidate dashboard reports completion and a matching recommendation.
	candidateDashboard := decodeBody(t, authedGET(env, "/api/v1/candidate/dashboard", candidate))
	if _, ok := candidateDashboard["completion"].(map[string]any); !ok {
		t.Error("candidate dashboard is missing completion")
	}
	recommended := candidateDashboard["recommended_jobs"].([]any)
	if len(recommended) != 1 {
		t.Fatalf("recommended jobs = %d, want 1", len(recommended))
	}
	// The candidate holds every skill the listing asks for.
	if score := recommended[0].(map[string]any)["match_score"].(float64); score != 100 {
		t.Errorf("match_score = %v, want 100", score)
	}
	counts = candidateDashboard["counts"].(map[string]any)
	if counts["applications"].(float64) != 1 {
		t.Errorf("applications = %v", counts["applications"])
	}
}

// firstApplicationID returns the id of the recruiter's first application.
func firstApplicationID(t *testing.T, env *testEnv, recruiter []*http.Cookie) float64 {
	t.Helper()
	list := decodeBody(t, authedGET(env, "/api/v1/recruiter/applications", recruiter))
	apps := list["applications"].([]any)
	if len(apps) == 0 {
		t.Fatal("expected at least one application")
	}
	return apps[0].(map[string]any)["id"].(float64)
}
