package handlers

import (
	"net/http"
	"strings"

	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// Limits for skill names.
const (
	maxSkillNameLen = 80
	maxSkillCount   = 60
)

type skillView struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	Proficiency *int   `json:"proficiency"`
}

type skillRequest struct {
	Name        string `json:"name"`
	Proficiency *int   `json:"proficiency"`
}

type proficiencyRequest struct {
	Proficiency *int `json:"proficiency"`
}

func skillViews(skills []store.CandidateSkill) []skillView {
	out := make([]skillView, 0, len(skills))
	for _, skill := range skills {
		out = append(out, skillView{
			ID:          skill.Skill.ID,
			Name:        skill.Skill.Name,
			Source:      skill.Source,
			Proficiency: skill.Proficiency,
		})
	}
	return out
}

// ListSkills returns the caller's skills, including any extracted from a CV.
func (c *Candidate) ListSkills(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	skills, err := c.stores.ListCandidateSkills(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your skills")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"skills": skillViews(skills)})
}

// AddSkill assigns a skill to the caller's profile. Re-adding a skill the
// candidate already holds is idempotent rather than an error, because CV
// extraction and manual entry can overlap.
func (c *Candidate) AddSkill(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	var req skillRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	fields := fieldErrors{}
	name := cleanText(req.Name)
	switch {
	case name == "":
		fields.add("name", "Skill name is required.")
	case len([]rune(name)) > maxSkillNameLen:
		fields.add("name", "Skill name must be at most 80 characters.")
	}
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	skills, err := c.stores.ListCandidateSkills(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your skills")
		return
	}
	if len(skills) >= maxSkillCount {
		httpx.ErrorFromRequest(w, r, http.StatusConflict, "too_many_skills",
			"you have reached the maximum of 60 skills")
		return
	}

	proficiency, fields := validateProficiency(req.Proficiency)
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	skill, err := c.stores.AddCandidateSkill(r.Context(), user.ID, name, proficiency, store.SkillSourceManual)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not add the skill")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"skill": skillView{
		ID:          skill.Skill.ID,
		Name:        skill.Skill.Name,
		Source:      skill.Source,
		Proficiency: skill.Proficiency,
	}})
}

// UpdateSkill changes the self-assessed level of a skill the caller holds.
func (c *Candidate) UpdateSkill(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req proficiencyRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	proficiency, fields := validateProficiency(req.Proficiency)
	if fields.any() {
		writeValidation(w, r, fields)
		return
	}

	skill, err := c.stores.UpdateCandidateSkillProficiency(r.Context(), user.ID, id, proficiency)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not update the skill")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"skill": skillView{
		ID:          skill.Skill.ID,
		Name:        skill.Skill.Name,
		Source:      skill.Source,
		Proficiency: skill.Proficiency,
	}})
}

// RemoveSkill detaches a skill from the caller's profile.
func (c *Candidate) RemoveSkill(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := c.stores.RemoveCandidateSkill(r.Context(), user.ID, id); err != nil {
		writeDomainError(w, r, c.logger, err, "could not remove the skill")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// validateProficiency accepts an optional 0-100 self-assessed level.
func validateProficiency(value *int) (*int, fieldErrors) {
	fields := fieldErrors{}
	if value == nil {
		return nil, fields
	}
	if *value < 0 || *value > 100 {
		fields.add("proficiency", "Proficiency must be between 0 and 100.")
		return nil, fields
	}
	// Round to a multiple of five so the UI's slider values stay meaningful.
	rounded := *value - (*value % 5)
	return &rounded, fields
}

// skillNames is a small helper used when persisting extracted skills.
func skillNames(skills []store.CandidateSkill) []string {
	out := make([]string, 0, len(skills))
	for _, skill := range skills {
		out = append(out, strings.TrimSpace(skill.Skill.Name))
	}
	return out
}
