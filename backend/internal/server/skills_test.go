package server

import (
	"net/http"
	"testing"
)

func TestAddListUpdateRemoveSkill(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", cookies,
		map[string]any{"name": "Go", "proficiency": 87})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	skill := decodeBody(t, rec)["skill"].(map[string]any)
	if skill["name"] != "Go" {
		t.Errorf("name = %v", skill["name"])
	}
	// 87 rounds to the nearest multiple of five.
	if proficiency := skill["proficiency"].(float64); proficiency != 85 {
		t.Errorf("proficiency = %v, want 85", proficiency)
	}
	if skill["source"] != "manual" {
		t.Errorf("source = %v, want manual", skill["source"])
	}
	id := skill["id"].(float64)

	// Adding the same skill again is idempotent, not a conflict.
	again := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", cookies,
		map[string]any{"name": "Go"})
	if again.Code != http.StatusCreated {
		t.Fatalf("re-add status = %d (body: %s)", again.Code, again.Body.String())
	}
	skills := decodeBody(t, authedGET(env, "/api/v1/candidate/skills", cookies))["skills"].([]any)
	if len(skills) != 1 {
		t.Fatalf("skill count = %d, want 1", len(skills))
	}

	// Update the level.
	updated := authedJSON(env, http.MethodPut,
		"/api/v1/candidate/skills/"+formatID(id), cookies, map[string]any{"proficiency": 40})
	if updated.Code != http.StatusOK {
		t.Fatalf("update status = %d (body: %s)", updated.Code, updated.Body.String())
	}
	if level := decodeBody(t, updated)["skill"].(map[string]any)["proficiency"].(float64); level != 40 {
		t.Errorf("proficiency = %v, want 40", level)
	}

	// Remove it.
	del := env.do(http.MethodDelete, "/api/v1/candidate/skills/"+formatID(id), nil, withCookies(nil, cookies))
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", del.Code, http.StatusNoContent)
	}
	// Removing again reports not found.
	del = env.do(http.MethodDelete, "/api/v1/candidate/skills/"+formatID(id), nil, withCookies(nil, cookies))
	if del.Code != http.StatusNotFound {
		t.Errorf("second delete status = %d, want %d", del.Code, http.StatusNotFound)
	}
}

func TestSkillValidation(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", cookies,
		map[string]any{"name": "   "})
	fields := fieldErrorsFrom(t, rec)
	if _, ok := fields["name"]; !ok {
		t.Errorf("expected name error, got %v", fields)
	}

	rec = authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", cookies,
		map[string]any{"name": "Python", "proficiency": 500})
	fields = fieldErrorsFrom(t, rec)
	if _, ok := fields["proficiency"]; !ok {
		t.Errorf("expected proficiency error, got %v", fields)
	}
}

func TestSkillOwnershipIsEnforced(t *testing.T) {
	env := newTestEnv(t)
	ada := registerAndLogin(t, env, candidateRegistration("ada"))
	bob := registerAndLogin(t, env, candidateRegistration("bob"))

	rec := authedJSON(env, http.MethodPost, "/api/v1/candidate/skills", ada,
		map[string]any{"name": "Rust"})
	id := decodeBody(t, rec)["skill"].(map[string]any)["id"].(float64)

	update := authedJSON(env, http.MethodPut,
		"/api/v1/candidate/skills/"+formatID(id), bob, map[string]any{"proficiency": 10})
	if update.Code != http.StatusNotFound {
		t.Errorf("foreign update status = %d, want %d", update.Code, http.StatusNotFound)
	}
	del := env.do(http.MethodDelete, "/api/v1/candidate/skills/"+formatID(id), nil, withCookies(nil, bob))
	if del.Code != http.StatusNotFound {
		t.Errorf("foreign delete status = %d, want %d", del.Code, http.StatusNotFound)
	}

	// Bob's own list is untouched.
	skills := decodeBody(t, authedGET(env, "/api/v1/candidate/skills", bob))["skills"].([]any)
	if len(skills) != 0 {
		t.Errorf("bob has %d skills, want 0", len(skills))
	}
}
