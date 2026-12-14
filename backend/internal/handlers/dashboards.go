package handlers

import (
	"net/http"
	"sort"
	"time"

	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

type stageCountView struct {
	Stage      string `json:"stage"`
	Count      int    `json:"count"`
	Conversion *int   `json:"conversion"`
}

type activityView struct {
	Kind          string `json:"kind"`
	ActorName     string `json:"actor_name"`
	FromStatus    string `json:"from_status"`
	ToStatus      string `json:"to_status"`
	JobTitle      string `json:"job_title"`
	CandidateName string `json:"candidate_name"`
	CreatedAt     string `json:"created_at"`
}

func stageCountViews(counts []store.StageCount) []stageCountView {
	out := make([]stageCountView, 0, len(counts))
	for _, count := range counts {
		out = append(out, stageCountView{
			Stage:      count.Stage,
			Count:      count.Count,
			Conversion: count.Conversion,
		})
	}
	return out
}

func activityViews(events []store.ActivityEvent) []activityView {
	out := make([]activityView, 0, len(events))
	for _, event := range events {
		out = append(out, activityView{
			Kind:          event.Kind,
			ActorName:     event.ActorName,
			FromStatus:    event.FromStatus,
			ToStatus:      event.ToStatus,
			JobTitle:      event.JobTitle,
			CandidateName: event.CandidateName,
			CreatedAt:     event.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out
}

// CandidateDashboard summarises the candidate's own activity: how complete
// their profile is, what happened recently and which open jobs match them.
func (c *Candidate) CandidateDashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	ctx := r.Context()

	profile, err := c.stores.GetProfile(ctx, user.ID)
	if err != nil && !isNotFound(err) {
		writeDomainError(w, r, c.logger, err, "could not load your profile")
		return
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
	apps, err := c.stores.ListCandidateApplications(ctx, user.ID, "")
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your applications")
		return
	}
	openJobs, err := c.stores.ListOpenJobs(ctx, 30)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load the job board")
		return
	}

	byStage := map[string]int{}
	for _, app := range apps {
		byStage[app.Status]++
	}

	// Rank open jobs by skill overlap so the recommendations are real.
	ranked := make([]store.Job, len(openJobs))
	copy(ranked, openJobs)
	sort.SliceStable(ranked, func(i, j int) bool {
		left := derefInt(matchScore(skills, ranked[i].Skills))
		right := derefInt(matchScore(skills, ranked[j].Skills))
		if left != right {
			return left > right
		}
		return ranked[i].ID > ranked[j].ID
	})
	if len(ranked) > 3 {
		ranked = ranked[:3]
	}

	recent := apps
	if len(recent) > 5 {
		recent = recent[:5]
	}

	recommended := make([]jobView, 0, len(ranked))
	for _, job := range ranked {
		view := jobViewOf(job)
		view.MatchScore = matchScore(skills, job.Skills)
		recommended = append(recommended, view)
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"completion": profileCompletion(profile, len(experience), len(education), len(skills), len(cvs)),
		"counts": map[string]int{
			"applications": len(apps),
			"applied":      byStage[store.StageApplied],
			"screening":    byStage[store.StageScreening],
			"interview":    byStage[store.StageInterview],
			"offer":        byStage[store.StageOffer],
			"rejected":     byStage[store.StageRejected],
			"skills":       len(skills),
			"cvs":          len(cvs),
			"open_jobs":    len(openJobs),
		},
		"recent_applications": applicationViews(recent),
		"recommended_jobs":    recommended,
	})
}

// RecruiterDashboard summarises the recruiter's own listings and pipeline.
func (rc *Recruiter) RecruiterDashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	ctx := r.Context()

	jobs, err := rc.stores.ListOwnedJobs(ctx, user.ID, "")
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load your job listings")
		return
	}
	apps, err := rc.stores.ListRecruiterApplications(ctx, user.ID, store.ApplicationFilter{Limit: 8})
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load applications")
		return
	}
	stages, err := rc.stores.PipelineCounts(ctx, user.ID)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load the pipeline")
		return
	}
	events, err := rc.stores.RecentEvents(ctx, user.ID, 8)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load recent activity")
		return
	}

	open, draft, closed := 0, 0, 0
	for _, job := range jobs {
		switch job.Status {
		case store.StatusOpen:
			open++
		case store.StatusDraft:
			draft++
		case store.StatusClosed:
			closed++
		}
	}
	totalApplicants := 0
	for _, stage := range stages {
		totalApplicants += stage.Count
	}

	latest := jobs
	if len(latest) > 5 {
		latest = latest[:5]
	}
	latestViews := make([]jobView, 0, len(latest))
	for _, job := range latest {
		latestViews = append(latestViews, jobViewOf(job))
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"counts": map[string]int{
			"open_jobs":         open,
			"draft_jobs":        draft,
			"closed_jobs":       closed,
			"total_jobs":        len(jobs),
			"total_applicants":  totalApplicants,
			"active_candidates": countUniqueCandidates(apps),
		},
		"stages":            stageCountViews(stages),
		"recent_applicants": applicationViews(apps),
		"recent_activity":   activityViews(events),
		"latest_jobs":       latestViews,
	})
}

// Pipeline returns the funnel for the recruiter's own listings.
func (rc *Recruiter) Pipeline(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	stages, err := rc.stores.PipelineCounts(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, rc.logger, err, "could not load the pipeline")
		return
	}
	total := 0
	for _, stage := range stages {
		total += stage.Count
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"stages": stageCountViews(stages),
		"total":  total,
	})
}

func countUniqueCandidates(apps []store.Application) int {
	seen := map[int64]bool{}
	for _, app := range apps {
		seen[app.CandidateID] = true
	}
	return len(seen)
}

func derefInt(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}
