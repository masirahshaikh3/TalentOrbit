package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"talentorbit/backend/internal/store"
)

// ------------------------------------------------------------- helpers -----

func recruiterRegistration(prefix string) registerBody {
	return registerBody{
		FullName:        "Grace Hopper",
		Email:           prefix + "@example.com",
		Password:        "correct horse 9",
		ConfirmPassword: "correct horse 9",
		Role:            store.RoleRecruiter,
	}
}

// authedJSON performs an authenticated JSON request with the allowed Origin.
func authedJSON(env *testEnv, method, target string, cookies []*http.Cookie, body any) *httptest.ResponseRecorder {
	return env.do(method, target, body, withCookies(nil, cookies))
}

// fieldErrorsFrom extracts the per-field validation details from a 400.
func fieldErrorsFrom(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	payload := decodeBody(t, rec)
	errObj, ok := payload["error"].(map[string]any)
	if !ok {
		t.Fatalf("missing error object: %s", rec.Body.String())
	}
	if errObj["code"] != "validation_failed" {
		t.Fatalf("error.code = %v, want validation_failed", errObj["code"])
	}
	details, ok := errObj["details"].(map[string]any)
	if !ok {
		t.Fatalf("missing details: %s", rec.Body.String())
	}
	fields, ok := details["fields"].(map[string]any)
	if !ok {
		t.Fatalf("missing fields: %s", rec.Body.String())
	}
	return fields
}

func profileBody(headline, summary, location string) map[string]any {
	return map[string]any{
		"headline":        headline,
		"summary":         summary,
		"location":        location,
		"portfolio_url":   "https://ada.dev",
		"open_to_work":    true,
		"desired_roles":   []string{"Backend Engineer"},
		"work_mode":       "Remote",
		"notice_period":   "4 weeks",
		"salary_min":      70000,
		"salary_max":      90000,
		"salary_currency": "EUR",
	}
}

// --------------------------------------------------------------- profile ----

func TestProfileStartsEmptyAndTracksCompletion(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedGET(env, "/api/v1/candidate/profile", cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	body := decodeBody(t, rec)
	profile, ok := body["profile"].(map[string]any)
	if !ok {
		t.Fatalf("missing profile: %s", rec.Body.String())
	}
	if profile["open_to_work"] != true {
		t.Error("a fresh profile should default to open_to_work")
	}
	completion := body["completion"].(map[string]any)
	if completion["percent"].(float64) != 0 {
		t.Errorf("completion = %v, want 0", completion["percent"])
	}
	if items := completion["items"].([]any); len(items) != 7 {
		t.Errorf("checklist has %d items, want 7", len(items))
	}
}

func TestUpdateProfilePersistsAndCompletes(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedJSON(env, http.MethodPut, "/api/v1/candidate/profile", cookies,
		profileBody("Backend Engineer", "I build reliable Go services and APIs.", "Lisbon"))
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d (body: %s)", rec.Code, rec.Body.String())
	}

	rec = authedGET(env, "/api/v1/candidate/profile", cookies)
	body := decodeBody(t, rec)
	profile := body["profile"].(map[string]any)
	if profile["headline"] != "Backend Engineer" {
		t.Errorf("headline = %v", profile["headline"])
	}
	if profile["work_mode"] != "Remote" {
		t.Errorf("work_mode = %v", profile["work_mode"])
	}
	if profile["salary_currency"] != "EUR" {
		t.Errorf("salary_currency = %v", profile["salary_currency"])
	}

	completion := body["completion"].(map[string]any)
	if percent := completion["percent"].(float64); percent <= 0 || percent >= 100 {
		t.Errorf("completion = %v, want a partial value", percent)
	}
}

func TestUpdateProfileRejectsInvalidData(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	bad := profileBody("", "short", "Lisbon")
	bad["headline"] = longString(200)
	bad["summary"] = longString(6000)
	bad["work_mode"] = "Flying"
	bad["salary_min"] = 90000
	bad["salary_max"] = 1000
	bad["portfolio_url"] = "notaurl"
	bad["salary_currency"] = "EURO"

	rec := authedJSON(env, http.MethodPut, "/api/v1/candidate/profile", cookies, bad)
	fields := fieldErrorsFrom(t, rec)
	for _, key := range []string{"headline", "summary", "work_mode", "salary_max", "portfolio_url", "salary_currency"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("expected a validation error for %q, got %v", key, fields)
		}
	}
}

// longString builds a rune-safe string of the requested length.
func longString(runes int) string {
	value := make([]rune, runes)
	for i := range value {
		value[i] = 'a'
	}
	return string(value)
}

func TestCandidateCannotUseRecruiterEndpoints(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedGET(env, "/api/v1/recruiter/jobs", cookies)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := decodeError(t, rec).Error.Code; got != "forbidden" {
		t.Errorf("error.code = %q, want forbidden", got)
	}
}

func TestRecruiterCannotUseCandidateEndpoints(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, recruiterRegistration("grace"))

	for _, target := range []string{
		"/api/v1/candidate/profile",
		"/api/v1/candidate/skills",
		"/api/v1/candidate/cvs",
		"/api/v1/candidate/jobs",
		"/api/v1/candidate/applications",
	} {
		rec := authedGET(env, target, cookies)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusForbidden)
		}
	}
}

func TestProfileEndpointsRequireAuthentication(t *testing.T) {
	env := newTestEnv(t)

	for _, target := range []string{
		"/api/v1/candidate/profile",
		"/api/v1/candidate/skills",
		"/api/v1/candidate/cvs",
		"/api/v1/candidate/jobs",
		"/api/v1/candidate/applications",
		"/api/v1/candidate/dashboard",
		"/api/v1/recruiter/jobs",
		"/api/v1/recruiter/dashboard",
	} {
		rec := env.do(http.MethodGet, target, nil, map[string]string{"Origin": testOrigin})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusUnauthorized)
		}
	}
}

// ------------------------------------------------------ experience/edu ------

func TestExperienceLifecycle(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	create := map[string]any{
		"role":       "Backend Engineer",
		"company":    "Acme",
		"location":   "Lisbon",
		"start_date": "2020-03-01",
		"end_date":   "",
		"is_current": true,
		"highlights": []string{"Cut p95 latency by 40%"},
	}
	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/profile/experience", cookies, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	created := decodeBody(t, rec)["experience"].(map[string]any)
	id := created["id"].(float64)
	if created["end_date"] != "" {
		t.Errorf("current roles must not carry an end date: %v", created["end_date"])
	}

	// Update it.
	update := map[string]any{
		"role":       "Senior Backend Engineer",
		"company":    "Acme",
		"location":   "Lisbon",
		"start_date": "2020-03-01",
		"end_date":   "2023-06-30",
		"is_current": false,
		"highlights": []string{"Led the payments rewrite"},
	}
	rec = authedJSON(env, http.MethodPut,
		"/api/v1/candidate/profile/experience/"+formatID(id), cookies, update)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	updated := decodeBody(t, rec)["experience"].(map[string]any)
	if updated["role"] != "Senior Backend Engineer" {
		t.Errorf("role = %v", updated["role"])
	}

	// It shows up in the profile listing.
	rec = authedGET(env, "/api/v1/candidate/profile", cookies)
	items := decodeBody(t, rec)["experience"].([]any)
	if len(items) != 1 {
		t.Fatalf("experience count = %d, want 1", len(items))
	}

	// Delete it.
	req := env.do(http.MethodDelete,
		"/api/v1/candidate/profile/experience/"+formatID(id), nil, withCookies(nil, cookies))
	if req.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", req.Code, http.StatusNoContent)
	}

	rec = authedGET(env, "/api/v1/candidate/profile", cookies)
	if items := decodeBody(t, rec)["experience"].([]any); len(items) != 0 {
		t.Errorf("experience count after delete = %d, want 0", len(items))
	}
}

func TestExperienceRejectsInvertedDates(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	body := map[string]any{
		"role":       "Engineer",
		"company":    "Acme",
		"start_date": "2023-01-01",
		"end_date":   "2020-01-01",
		"is_current": false,
		"highlights": []string{},
	}
	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/profile/experience", cookies, body)
	fields := fieldErrorsFrom(t, rec)
	if _, ok := fields["end_date"]; !ok {
		t.Errorf("expected end_date error, got %v", fields)
	}
}

func TestExperienceOwnershipIsEnforced(t *testing.T) {
	env := newTestEnv(t)
	ada := registerAndLogin(t, env, candidateRegistration("ada"))
	bob := registerAndLogin(t, env, candidateRegistration("bob"))

	create := map[string]any{
		"role": "Engineer", "company": "Acme",
		"start_date": "2020-01-01", "is_current": true, "highlights": []string{},
	}
	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/profile/experience", ada, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	id := decodeBody(t, rec)["experience"].(map[string]any)["id"].(float64)

	// Bob cannot update or delete Ada's entry; both read as 404 so existence
	// never leaks.
	update := authedJSON(env, http.MethodPut,
		"/api/v1/candidate/profile/experience/"+formatID(id), bob, create)
	if update.Code != http.StatusNotFound {
		t.Errorf("foreign update status = %d, want %d", update.Code, http.StatusNotFound)
	}
	del := env.do(http.MethodDelete,
		"/api/v1/candidate/profile/experience/"+formatID(id), nil, withCookies(nil, bob))
	if del.Code != http.StatusNotFound {
		t.Errorf("foreign delete status = %d, want %d", del.Code, http.StatusNotFound)
	}
}

func TestEducationLifecycle(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	create := map[string]any{
		"institution":    "University of Lisbon",
		"degree":         "MSc",
		"field_of_study": "Computer Science",
		"start_date":     "2016-09-01",
		"end_date":       "2018-07-01",
		"description":    "Distributed systems",
	}
	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/profile/education", cookies, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	id := decodeBody(t, rec)["education"].(map[string]any)["id"].(float64)

	rec = authedGET(env, "/api/v1/candidate/profile", cookies)
	if items := decodeBody(t, rec)["education"].([]any); len(items) != 1 {
		t.Fatalf("education count = %d, want 1", len(items))
	}

	req := env.do(http.MethodDelete,
		"/api/v1/candidate/profile/education/"+formatID(id), nil, withCookies(nil, cookies))
	if req.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", req.Code, http.StatusNoContent)
	}
}

func TestEducationRequiresInstitutionAndDegree(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/profile/education", cookies,
		map[string]any{"institution": "", "degree": ""})
	fields := fieldErrorsFrom(t, rec)
	if _, ok := fields["institution"]; !ok {
		t.Errorf("expected institution error, got %v", fields)
	}
	if _, ok := fields["degree"]; !ok {
		t.Errorf("expected degree error, got %v", fields)
	}
}

func TestInvalidPathIDIsRejected(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	for _, target := range []string{
		"/api/v1/candidate/profile/experience/abc",
		"/api/v1/candidate/skills/0",
		"/api/v1/candidate/cvs/-1",
	} {
		method := http.MethodGet
		var body any
		switch target {
		case "/api/v1/candidate/profile/experience/abc":
			method = http.MethodPut
			body = map[string]any{}
		case "/api/v1/candidate/skills/0":
			method = http.MethodPut
			body = map[string]any{"proficiency": 50}
		}
		rec := env.do(method, target, body, withCookies(nil, cookies))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d (body: %s)", target, rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	}
}

// formatID renders a JSON number as a path segment.
func formatID(id float64) string {
	return strconv.FormatInt(int64(id), 10)
}
