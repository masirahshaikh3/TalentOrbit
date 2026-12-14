package server

import (
	"net/http"
	"testing"
)

func jobPayload(title, location, employmentType string) map[string]any {
	return map[string]any{
		"company":          "Acme Corp",
		"title":            title,
		"description":      "Build and maintain reliable services with the team.",
		"requirements":     []string{"5+ years experience", "Strong communication"},
		"location":         location,
		"work_mode":        "Hybrid",
		"employment_type":  employmentType,
		"experience_level": "Senior",
		"salary_min":       80000,
		"salary_max":       110000,
		"salary_currency":  "EUR",
		"skills":           []string{"Go", "PostgreSQL", "Kubernetes"},
	}
}

func createJob(t *testing.T, env *testEnv, cookies []*http.Cookie, payload map[string]any) float64 {
	t.Helper()
	rec := authedJSON(env, http.MethodPost, "/api/v1/recruiter/jobs", cookies, payload)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	return decodeBody(t, rec)["job"].(map[string]any)["id"].(float64)
}

func publishJob(t *testing.T, env *testEnv, cookies []*http.Cookie, id float64) {
	t.Helper()
	rec := authedJSON(env, http.MethodPost,
		"/api/v1/recruiter/jobs/"+formatID(id)+"/publish", cookies, map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("publish status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	if status := decodeBody(t, rec)["job"].(map[string]any)["status"]; status != "open" {
		t.Fatalf("status = %v, want open", status)
	}
}

func TestRecruiterJobLifecycle(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, recruiterRegistration("grace"))

	id := createJob(t, env, cookies, jobPayload("Backend Engineer", "Lisbon", "Full-time"))

	// A new listing is a draft: visible to the recruiter, invisible to search.
	owned := decodeBody(t, authedGET(env, "/api/v1/recruiter/jobs", cookies))["jobs"].([]any)
	if len(owned) != 1 {
		t.Fatalf("recruiter job count = %d, want 1", len(owned))
	}
	if status := owned[0].(map[string]any)["status"]; status != "draft" {
		t.Errorf("status = %v, want draft", status)
	}

	board := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs", asCandidate(t, env)))["jobs"].([]any)
	if len(board) != 0 {
		t.Errorf("draft listings must not appear on the board, got %d", len(board))
	}

	// Edit it.
	edited := jobPayload("Staff Backend Engineer", "Lisbon", "Full-time")
	edited["skills"] = []string{"Go", "Terraform"}
	rec := authedJSON(env, http.MethodPut, "/api/v1/recruiter/jobs/"+formatID(id), cookies, edited)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	job := decodeBody(t, rec)["job"].(map[string]any)
	if job["title"] != "Staff Backend Engineer" {
		t.Errorf("title = %v", job["title"])
	}
	skills := job["skills"].([]any)
	if len(skills) != 2 {
		t.Errorf("skills = %v, want 2 entries", skills)
	}

	// Publish, then close.
	publishJob(t, env, cookies, id)
	closeRec := authedJSON(env, http.MethodPost,
		"/api/v1/recruiter/jobs/"+formatID(id)+"/close", cookies, map[string]any{})
	if closeRec.Code != http.StatusOK {
		t.Fatalf("close status = %d (body: %s)", closeRec.Code, closeRec.Body.String())
	}
	if status := decodeBody(t, closeRec)["job"].(map[string]any)["status"]; status != "closed" {
		t.Errorf("status = %v, want closed", status)
	}
}

// asCandidate registers a fresh candidate and returns their cookies.
func asCandidate(t *testing.T, env *testEnv) []*http.Cookie {
	t.Helper()
	return registerAndLogin(t, env, candidateRegistration("cand"+randomSuffix()))
}

var suffixCounter int

func randomSuffix() string {
	suffixCounter++
	return string(rune('a'+suffixCounter%26)) + string(rune('a'+suffixCounter/26%26))
}

func TestRecruiterJobOwnership(t *testing.T) {
	env := newTestEnv(t)
	grace := registerAndLogin(t, env, recruiterRegistration("grace"))
	katherine := registerAndLogin(t, env, recruiterRegistration("katherine"))

	id := createJob(t, env, grace, jobPayload("Backend Engineer", "Lisbon", "Full-time"))
	path := "/api/v1/recruiter/jobs/" + formatID(id)

	if rec := authedGET(env, path, katherine); rec.Code != http.StatusNotFound {
		t.Errorf("foreign get status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	update := authedJSON(env, http.MethodPut, path, katherine, jobPayload("Hijacked", "Berlin", "Contract"))
	if update.Code != http.StatusNotFound {
		t.Errorf("foreign update status = %d, want %d", update.Code, http.StatusNotFound)
	}
	publish := authedJSON(env, http.MethodPost, path+"/publish", katherine, map[string]any{})
	if publish.Code != http.StatusNotFound {
		t.Errorf("foreign publish status = %d, want %d", publish.Code, http.StatusNotFound)
	}

	// The original owner still sees the untouched listing.
	job := decodeBody(t, authedGET(env, path, grace))["job"].(map[string]any)
	if job["title"] != "Backend Engineer" {
		t.Errorf("title = %v, want the original", job["title"])
	}
}

func TestJobValidation(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, recruiterRegistration("grace"))

	bad := jobPayload("", "Lisbon", "Full-time")
	bad["title"] = ""
	bad["work_mode"] = "Telepathic"
	bad["employment_type"] = "Full-time"
	bad["experience_level"] = "Wizard"
	bad["salary_min"] = 10
	bad["salary_max"] = 5

	rec := authedJSON(env, http.MethodPost, "/api/v1/recruiter/jobs", cookies, bad)
	fields := fieldErrorsFrom(t, rec)
	for _, key := range []string{"title", "work_mode", "experience_level", "salary_max"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("expected an error for %q, got %v", key, fields)
		}
	}
}

func TestCandidateJobSearchAndFilters(t *testing.T) {
	env := newTestEnv(t)
	recruiter := registerAndLogin(t, env, recruiterRegistration("grace"))

	backend := jobPayload("Backend Engineer", "Lisbon", "Full-time")
	frontend := jobPayload("Frontend Engineer", "Berlin", "Contract")
	frontend["skills"] = []string{"React", "TypeScript"}
	frontend["experience_level"] = "Junior"
	frontend["work_mode"] = "Remote"
	frontend["location"] = "Berlin"

	backendID := createJob(t, env, recruiter, backend)
	frontendID := createJob(t, env, recruiter, frontend)
	publishJob(t, env, recruiter, backendID)
	publishJob(t, env, recruiter, frontendID)

	candidate := registerAndLogin(t, env, candidateRegistration("ada"))

	// Keyword search matches title, description and skills.
	kw := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs?query=backend", candidate))
	if jobs := kw["jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["title"] != "Backend Engineer" {
		t.Errorf("keyword search returned %v", jobs)
	}

	// Location filter.
	loc := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs?location=berlin", candidate))
	if jobs := loc["jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["location"] != "Berlin" {
		t.Errorf("location filter returned %v", jobs)
	}

	// Employment type + experience filters.
	filters := decodeBody(t, authedGET(env,
		"/api/v1/candidate/jobs?employment_type=Contract&experience=Junior", candidate))
	if jobs := filters["jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["title"] != "Frontend Engineer" {
		t.Errorf("filter search returned %v", jobs)
	}

	// Skills filter matches against the listing's required skills.
	skills := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs?skills=React", candidate))
	if jobs := skills["jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["title"] != "Frontend Engineer" {
		t.Errorf("skills filter returned %v", jobs)
	}

	// Unknown enum values are rejected rather than silently ignored.
	rec := authedGET(env, "/api/v1/candidate/jobs?work_mode=Flying", candidate)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid filter status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	// Pagination reports the true total.
	page := decodeBody(t, authedGET(env, "/api/v1/candidate/jobs?limit=1", candidate))
	if page["total"].(float64) != 2 {
		t.Errorf("total = %v, want 2", page["total"])
	}
	if jobs := page["jobs"].([]any); len(jobs) != 1 {
		t.Errorf("page size = %d, want 1", len(jobs))
	}
}

func TestCandidateJobDetailIncludesMatchAndSkills(t *testing.T) {
	env := newTestEnv(t)
	recruiter := registerAndLogin(t, env, recruiterRegistration("grace"))
	id := createJob(t, env, recruiter, jobPayload("Backend Engineer", "Lisbon", "Full-time"))
	publishJob(t, env, recruiter, id)

	candidate := registerAndLogin(t, env, candidateRegistration("ada"))
	// The candidate holds two of the three required skills.
	for _, name := range []string{"Go", "PostgreSQL"} {
		if rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", candidate,
			map[string]any{"name": name}); rec.Code != http.StatusCreated {
			t.Fatalf("add skill status = %d (body: %s)", rec.Code, rec.Body.String())
		}
	}

	rec := authedGET(env, "/api/v1/candidate/jobs/"+formatID(id), candidate)
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	job := decodeBody(t, rec)["job"].(map[string]any)
	if job["has_applied"] != false {
		t.Error("has_applied should start false")
	}
	score := job["match_score"].(float64)
	if score < 60 || score > 70 {
		t.Errorf("match_score = %v, want about 66", score)
	}
	if skills := job["skills"].([]any); len(skills) != 3 {
		t.Errorf("skills = %v, want 3", skills)
	}
}

func TestCandidateJobDetailHidesClosedListings(t *testing.T) {
	env := newTestEnv(t)
	recruiter := registerAndLogin(t, env, recruiterRegistration("grace"))
	id := createJob(t, env, recruiter, jobPayload("Backend Engineer", "Lisbon", "Full-time"))
	publishJob(t, env, recruiter, id)

	candidate := registerAndLogin(t, env, candidateRegistration("ada"))
	if rec := authedGET(env, "/api/v1/candidate/jobs/"+formatID(id), candidate); rec.Code != http.StatusOK {
		t.Fatalf("open job status = %d", rec.Code)
	}

	authedJSON(env, http.MethodPost,
		"/api/v1/recruiter/jobs/"+formatID(id)+"/close", recruiter, map[string]any{})

	rec := authedGET(env, "/api/v1/candidate/jobs/"+formatID(id), candidate)
	if rec.Code != http.StatusNotFound {
		t.Errorf("closed job status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
