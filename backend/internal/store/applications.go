package store

import (
	"context"
	"strconv"
	"strings"
)

const applicationColumns = `a.id, a.job_id, a.candidate_id, a.cv_id, a.status,
	COALESCE(a.cover_note, '') AS cover_note, a.applied_at, a.updated_at`

// applicationColumnsBare is the same list without the alias prefix, for the
// INSERT ... RETURNING in CreateApplication where no alias exists.
const applicationColumnsBare = `id, job_id, candidate_id, cv_id, status,
	COALESCE(cover_note, '') AS cover_note, applied_at, updated_at`

const applicationJoins = `
	JOIN jobs j ON j.id = a.job_id
	JOIN users cand ON cand.id = a.candidate_id
	LEFT JOIN cvs cv ON cv.id = a.cv_id`

// cv.original_name is nullable through the LEFT JOIN (applying without a CV
// is allowed), so it is coalesced before the string scan.
const applicationExtras = `, j.title, j.location, j.company, j.status,
	cand.full_name, cand.email, COALESCE(cv.original_name, '') AS cv_original_name`

const applicationColumnsWithJoins = applicationColumns + applicationExtras

// CreateApplication files a candidate's application for a job. A second
// application to the same job violates applications_unique and maps to
// ErrDuplicateApplication.
func (s *Store) CreateApplication(ctx context.Context, jobID, candidateID int64, cvID *int64, coverNote string) (Application, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Application{}, wrapQueryError("create application", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	row := tx.QueryRow(ctx, `
		INSERT INTO applications (job_id, candidate_id, cv_id, cover_note)
		VALUES ($1, $2, $3, NULLIF($4, ''))
		RETURNING `+applicationColumnsBare, jobID, candidateID, cvID, coverNote)

	var app Application
	if err := row.Scan(&app.ID, &app.JobID, &app.CandidateID, &app.CVID, &app.Status,
		&app.CoverNote, &app.AppliedAt, &app.UpdatedAt); err != nil {
		if isUniqueViolation(err, "applications_unique") {
			return Application{}, ErrDuplicateApplication
		}
		return Application{}, wrapQueryError("create application", err)
	}

	// The initial submission is itself an activity-feed entry.
	if _, err := tx.Exec(ctx, `
		INSERT INTO application_events (application_id, actor_user_id, kind, to_status)
		VALUES ($1, $2, 'applied', $3)`, app.ID, candidateID, app.Status); err != nil {
		return Application{}, wrapQueryError("record application event", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Application{}, wrapQueryError("commit application", err)
	}

	// Re-read the joined row so the response carries the listing title and CV
	// name like every other application payload. A failure here only loses
	// display fields, so the already-committed application is returned as-is.
	if full, err := s.GetCandidateApplication(ctx, candidateID, jobID); err == nil {
		return full, nil
	}
	return app, nil
}

// ListCandidateApplications returns a candidate's own applications with the
// listing they belong to, newest first.
func (s *Store) ListCandidateApplications(ctx context.Context, candidateID int64, status string) ([]Application, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+applicationColumnsWithJoins+`
		FROM applications a`+applicationJoins+`
		WHERE a.candidate_id = $1 AND ($2 = '' OR a.status = $2)
		ORDER BY a.applied_at DESC, a.id DESC`, candidateID, status)
	if err != nil {
		return nil, wrapQueryError("list candidate applications", err)
	}
	defer rows.Close()
	return collectApplications(rows, "list candidate applications")
}

// HasApplied reports whether the candidate already applied to the job.
func (s *Store) HasApplied(ctx context.Context, candidateID, jobID int64) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM applications WHERE job_id = $1 AND candidate_id = $2)`,
		jobID, candidateID).Scan(&exists)
	if err != nil {
		return false, wrapQueryError("has applied", err)
	}
	return exists, nil
}

// GetCandidateApplication loads the caller's application for one job.
func (s *Store) GetCandidateApplication(ctx context.Context, candidateID, jobID int64) (Application, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+applicationColumnsWithJoins+`
		FROM applications a`+applicationJoins+`
		WHERE a.candidate_id = $1 AND a.job_id = $2`, candidateID, jobID)
	app, err := scanApplication(row, "get candidate application")
	if err != nil {
		return Application{}, err
	}
	return app, nil
}

// ListJobApplications returns the applications for one listing, scoped to the
// recruiter that owns it.
func (s *Store) ListJobApplications(ctx context.Context, ownerID, jobID int64, status string) ([]Application, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+applicationColumnsWithJoins+`
		FROM applications a`+applicationJoins+`
		WHERE j.owner_user_id = $1 AND a.job_id = $2 AND ($3 = '' OR a.status = $3)
		ORDER BY a.applied_at DESC, a.id DESC`, ownerID, jobID, status)
	if err != nil {
		return nil, wrapQueryError("list job applications", err)
	}
	defer rows.Close()
	apps, err := collectApplications(rows, "list job applications")
	if err != nil {
		return nil, err
	}
	return s.attachCandidateSkills(ctx, apps)
}

// ListRecruiterApplications aggregates applications across every listing the
// recruiter owns. The candidate's headline and skills are joined in so the
// talent pool can be searched without extra round trips.
func (s *Store) ListRecruiterApplications(ctx context.Context, ownerID int64, filter ApplicationFilter) ([]Application, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var where strings.Builder
	where.WriteString(`j.owner_user_id = $1`)
	args := []any{ownerID}

	if filter.Status != "" {
		args = append(args, filter.Status)
		where.WriteString(` AND a.status = $` + strconv.Itoa(len(args)))
	}
	if filter.JobID > 0 {
		args = append(args, filter.JobID)
		where.WriteString(` AND a.job_id = $` + strconv.Itoa(len(args)))
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		pattern := "$" + strconv.Itoa(len(args))
		where.WriteString(` AND (cand.full_name ILIKE ` + pattern + ` ESCAPE '\'
			OR cand.email ILIKE ` + pattern + ` ESCAPE '\'
			OR j.title ILIKE ` + pattern + ` ESCAPE '\'
			OR EXISTS (SELECT 1 FROM candidate_skills cs
				JOIN skills sk ON sk.id = cs.skill_id
				WHERE cs.user_id = cand.id AND sk.name ILIKE ` + pattern + ` ESCAPE '\'))`)
	}

	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.pool.Query(ctx, `
		SELECT `+applicationColumnsWithJoins+`
		FROM applications a`+applicationJoins+`
		WHERE `+where.String()+`
		ORDER BY a.applied_at DESC, a.id DESC
		LIMIT $`+strconv.Itoa(len(listArgs)-1)+` OFFSET $`+strconv.Itoa(len(listArgs)), listArgs...)
	if err != nil {
		return nil, wrapQueryError("list recruiter applications", err)
	}
	defer rows.Close()

	apps, err := collectApplications(rows, "list recruiter applications")
	if err != nil {
		return nil, err
	}
	return s.attachCandidateSkills(ctx, apps)
}

// UpdateApplicationStatus moves an application on a listing the recruiter
// owns and records the transition for the activity feed.
func (s *Store) UpdateApplicationStatus(ctx context.Context, ownerID, applicationID int64, status string) (Application, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Application{}, wrapQueryError("update application status", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// The previous stage is read first so the activity event records the real
	// transition, and so an application the recruiter does not own surfaces as
	// not-found before anything is written.
	var previous string
	if err := tx.QueryRow(ctx, `
		SELECT a.status
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		WHERE a.id = $1 AND j.owner_user_id = $2`, applicationID, ownerID).Scan(&previous); err != nil {
		return Application{}, wrapQueryError("load application", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE applications SET status = $1 WHERE id = $2`,
		status, applicationID); err != nil {
		return Application{}, wrapQueryError("update application status", err)
	}

	// A repeated update to the same stage is a no-op for the feed.
	if previous != status {
		if _, err := tx.Exec(ctx, `
			INSERT INTO application_events (application_id, actor_user_id, kind, from_status, to_status)
			VALUES ($1, $2, 'status_changed', $3, $4)`,
			applicationID, ownerID, previous, status); err != nil {
			return Application{}, wrapQueryError("record status event", err)
		}
	}

	row := tx.QueryRow(ctx, `
		SELECT `+applicationColumnsWithJoins+`
		FROM applications a`+applicationJoins+`
		WHERE a.id = $1`, applicationID)
	app, err := scanApplication(row, "reload application")
	if err != nil {
		return Application{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Application{}, wrapQueryError("commit status change", err)
	}
	return app, nil
}

// PipelineCounts returns the funnel for a recruiter's own jobs: a bucket per
// stage in pipeline order with the conversion from the previous stage.
func (s *Store) PipelineCounts(ctx context.Context, ownerID int64) ([]StageCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.status, count(*)::int
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		WHERE j.owner_user_id = $1
		GROUP BY a.status`, ownerID)
	if err != nil {
		return nil, wrapQueryError("pipeline counts", err)
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, wrapQueryError("scan pipeline count", err)
		}
		counts[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// "rejected" is a terminal side-branch, so it converts from the entry
	// stage rather than from the stage above it.
	order := []string{StageApplied, StageScreening, StageInterview, StageOffer, StageRejected}
	out := make([]StageCount, 0, len(order))
	for i, stage := range order {
		entry := StageCount{Stage: stage, Count: counts[stage]}
		switch {
		case i == 0:
			// Entry point: nothing precedes it.
		case stage == StageRejected:
			if counts[StageApplied] > 0 {
				value := percent(counts[StageRejected], counts[StageApplied])
				entry.Conversion = &value
			}
		default:
			if previous := counts[order[i-1]]; previous > 0 {
				value := percent(counts[stage], previous)
				entry.Conversion = &value
			}
		}
		out = append(out, entry)
	}
	return out, nil
}

// RecentEvents returns the newest activity across a recruiter's listings.
func (s *Store) RecentEvents(ctx context.Context, ownerID int64, limit int) ([]ActivityEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT e.id, e.kind, COALESCE(actor.full_name, ''), e.actor_user_id,
			COALESCE(e.from_status, ''), e.to_status,
			j.title, cand.full_name, e.application_id, e.created_at
		FROM application_events e
		JOIN applications a ON a.id = e.application_id
		JOIN jobs j ON j.id = a.job_id AND j.owner_user_id = $1
		JOIN users cand ON cand.id = a.candidate_id
		LEFT JOIN users actor ON actor.id = e.actor_user_id
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT $2`, ownerID, limit)
	if err != nil {
		return nil, wrapQueryError("recent events", err)
	}
	defer rows.Close()

	var out []ActivityEvent
	for rows.Next() {
		var e ActivityEvent
		if err := rows.Scan(&e.ID, &e.Kind, &e.ActorName, &e.ActorID,
			&e.FromStatus, &e.ToStatus, &e.JobTitle, &e.CandidateName,
			&e.ApplicationID, &e.CreatedAt); err != nil {
			return nil, wrapQueryError("scan activity event", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// -------------------------------------------------------------- helpers ----

// attachCandidateSkills fills the Skills field of every application row with
// the candidate's skills, in a single query.
func (s *Store) attachCandidateSkills(ctx context.Context, apps []Application) ([]Application, error) {
	if len(apps) == 0 {
		return apps, nil
	}
	ids := make([]int64, len(apps))
	index := make(map[int64][]int, len(apps))
	for i, app := range apps {
		ids[i] = app.CandidateID
		// Several applications can come from the same candidate.
		index[app.CandidateID] = append(index[app.CandidateID], i)
		apps[i].Skills = []CandidateSkill{}
	}

	rows, err := s.pool.Query(ctx, `
		SELECT cs.user_id, s.id, s.name, s.slug, cs.source, cs.proficiency, cs.created_at
		FROM candidate_skills cs
		JOIN skills s ON s.id = cs.skill_id
		WHERE cs.user_id = ANY($1::bigint[])
		ORDER BY cs.proficiency DESC NULLS LAST, s.name`, ids)
	if err != nil {
		return nil, wrapQueryError("load candidate skills", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID int64
		var cs CandidateSkill
		if err := rows.Scan(&userID, &cs.Skill.ID, &cs.Skill.Name, &cs.Skill.Slug,
			&cs.Source, &cs.Proficiency, &cs.CreatedAt); err != nil {
			return nil, wrapQueryError("scan candidate skill", err)
		}
		for _, i := range index[userID] {
			apps[i].Skills = append(apps[i].Skills, cs)
		}
	}
	return apps, rows.Err()
}

func collectApplications(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}, op string) ([]Application, error) {
	var out []Application
	for rows.Next() {
		app, err := scanApplication(rows, op)
		if err != nil {
			return nil, err
		}
		out = append(out, app)
	}
	return out, rows.Err()
}

func scanApplication(row interface{ Scan(...any) error }, op string) (Application, error) {
	var app Application
	if err := row.Scan(&app.ID, &app.JobID, &app.CandidateID, &app.CVID, &app.Status,
		&app.CoverNote, &app.AppliedAt, &app.UpdatedAt,
		&app.JobTitle, &app.JobLocation, &app.JobCompany, &app.JobStatus,
		&app.CandidateName, &app.CandidateEmail, &app.CVName); err != nil {
		return Application{}, wrapQueryError(op, err)
	}
	return app, nil
}

func percent(part, whole int) int {
	if whole == 0 {
		return 0
	}
	return int(float64(part)/float64(whole)*100 + 0.5)
}
