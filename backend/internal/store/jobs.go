package store

import (
	"context"
	"strconv"
	"strings"
)

const jobColumnsBare = `id, owner_user_id, company, title, description, requirements, location,
	work_mode, employment_type, experience_level, salary_min, salary_max, salary_currency,
	status, published_at, created_at, updated_at`

const jobColumns = `j.id, j.owner_user_id, j.company, j.title, j.description, j.requirements,
	j.location, j.work_mode, j.employment_type, j.experience_level,
	j.salary_min, j.salary_max, j.salary_currency, j.status, j.published_at,
	j.created_at, j.updated_at`

const jobExtras = `, COALESCE(app.applicants, 0), owner.full_name`

const jobFrom = `
	FROM jobs j
	LEFT JOIN LATERAL (
		SELECT count(*)::int AS applicants FROM applications a WHERE a.job_id = j.id
	) app ON TRUE
	JOIN users owner ON owner.id = j.owner_user_id`

// CreateJob inserts a listing for the recruiter and attaches its skills.
func (s *Store) CreateJob(ctx context.Context, ownerID int64, in JobInput) (Job, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Job{}, wrapQueryError("create job", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	row := tx.QueryRow(ctx, `
		INSERT INTO jobs (owner_user_id, company, title, description, requirements, location,
			work_mode, employment_type, experience_level, salary_min, salary_max, salary_currency, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, COALESCE(NULLIF($12, ''), 'EUR'), 'draft')
		RETURNING `+jobColumnsBare,
		ownerID, in.Company, in.Title, in.Description, nonNilStrings(in.Requirements),
		in.Location, in.WorkMode, in.EmploymentType, in.ExperienceLevel,
		in.SalaryMin, in.SalaryMax, in.SalaryCurrency)

	job, err := scanJob(row, "create job")
	if err != nil {
		return Job{}, err
	}
	if err := replaceJobSkills(ctx, tx, job.ID, in.Skills); err != nil {
		return Job{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Job{}, wrapQueryError("commit job", err)
	}
	return hydrateJob(ctx, s, job)
}

// UpdateJob rewrites an owned listing. Another recruiter's job is ErrNotFound.
func (s *Store) UpdateJob(ctx context.Context, ownerID, jobID int64, in JobInput) (Job, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Job{}, wrapQueryError("update job", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	row := tx.QueryRow(ctx, `
		UPDATE jobs SET company = $3, title = $4, description = $5, requirements = $6,
			location = $7, work_mode = $8, employment_type = $9, experience_level = $10,
			salary_min = $11, salary_max = $12, salary_currency = COALESCE(NULLIF($13, ''), 'EUR')
		WHERE id = $1 AND owner_user_id = $2
		RETURNING `+jobColumnsBare,
		jobID, ownerID, in.Company, in.Title, in.Description, nonNilStrings(in.Requirements),
		in.Location, in.WorkMode, in.EmploymentType, in.ExperienceLevel,
		in.SalaryMin, in.SalaryMax, in.SalaryCurrency)

	job, err := scanJob(row, "update job")
	if err != nil {
		return Job{}, err
	}
	if err := replaceJobSkills(ctx, tx, job.ID, in.Skills); err != nil {
		return Job{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Job{}, wrapQueryError("commit job update", err)
	}
	return hydrateJob(ctx, s, job)
}

// SetJobStatus publishes, closes or reopens an owned listing. Publishing a
// listing for the first time stamps published_at, which is preserved across
// later close/reopen cycles.
func (s *Store) SetJobStatus(ctx context.Context, ownerID, jobID int64, status string) (Job, error) {
	// The parameter is cast explicitly on both uses: an uncast $3 would be
	// deduced as varchar by the assignment and as text by the comparison,
	// which PostgreSQL rejects with 42P08.
	row := s.pool.QueryRow(ctx, `
		UPDATE jobs SET
			status = $3::varchar,
			published_at = CASE WHEN $3::varchar = 'open' THEN COALESCE(published_at, now())
			                    ELSE published_at END
		WHERE id = $1 AND owner_user_id = $2
		RETURNING `+jobColumnsBare,
		jobID, ownerID, status)

	job, err := scanJob(row, "set job status")
	if err != nil {
		return Job{}, err
	}
	return hydrateJob(ctx, s, job)
}

// GetOwnedJob loads a listing only when the recruiter owns it.
func (s *Store) GetOwnedJob(ctx context.Context, ownerID, jobID int64) (Job, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+jobColumns+jobExtras+jobFrom+`
		WHERE j.id = $1 AND j.owner_user_id = $2`, jobID, ownerID)
	job, err := scanJobWithExtras(row, "get owned job")
	if err != nil {
		return Job{}, err
	}
	return hydrateJob(ctx, s, job)
}

// GetJob loads a listing regardless of owner (used by candidate-facing reads).
func (s *Store) GetJob(ctx context.Context, jobID int64) (Job, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+jobColumns+jobExtras+jobFrom+`
		WHERE j.id = $1`, jobID)
	job, err := scanJobWithExtras(row, "get job")
	if err != nil {
		return Job{}, err
	}
	return hydrateJob(ctx, s, job)
}

// ListOwnedJobs returns a recruiter's listings with applicant counts, newest
// first. An empty status returns every status.
func (s *Store) ListOwnedJobs(ctx context.Context, ownerID int64, status string) ([]Job, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+jobColumns+jobExtras+jobFrom+`
		WHERE j.owner_user_id = $1 AND ($2 = '' OR j.status = $2)
		ORDER BY j.created_at DESC, j.id DESC`, ownerID, status)
	if err != nil {
		return nil, wrapQueryError("list owned jobs", err)
	}
	defer rows.Close()

	jobs, err := collectJobs(rows, "list owned jobs")
	if err != nil {
		return nil, err
	}
	return s.hydrateJobs(ctx, jobs)
}

// ListOpenJobs returns published listings for dashboards.
func (s *Store) ListOpenJobs(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+jobColumns+jobExtras+jobFrom+`
		WHERE j.status = 'open'
		ORDER BY j.published_at DESC NULLS LAST, j.id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, wrapQueryError("list open jobs", err)
	}
	defer rows.Close()

	jobs, err := collectJobs(rows, "list open jobs")
	if err != nil {
		return nil, err
	}
	return s.hydrateJobs(ctx, jobs)
}

// SearchJobs returns published listings matching the filters together with
// the total match count (before limit/offset) for pagination.
//
// Keyword matching is case-insensitive over title, company, description and
// required skill names; every whitespace-separated token must match. The
// skills filter keeps listings that require at least one of the given skills.
func (s *Store) SearchJobs(ctx context.Context, search JobSearch) ([]Job, int, error) {
	limit := search.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := search.Offset
	if offset < 0 {
		offset = 0
	}

	var args []any
	like := func(value string) string {
		args = append(args, "%"+escapeLike(value)+"%")
		return "$" + strconv.Itoa(len(args))
	}

	var where strings.Builder
	where.WriteString(`j.status = 'open'`)

	if tokens := strings.Fields(search.Query); len(tokens) > 0 {
		for _, token := range tokens {
			pattern := like(token)
			where.WriteString(` AND (j.title ILIKE ` + pattern + ` ESCAPE '\'
				OR j.company ILIKE ` + pattern + ` ESCAPE '\'
				OR j.description ILIKE ` + pattern + ` ESCAPE '\'
				OR EXISTS (SELECT 1 FROM job_skills js
					JOIN skills s ON s.id = js.skill_id
					WHERE js.job_id = j.id AND s.name ILIKE ` + pattern + ` ESCAPE '\'))`)
		}
	}
	if search.Location != "" {
		where.WriteString(` AND j.location ILIKE ` + like(search.Location) + ` ESCAPE '\'`)
	}
	if search.WorkMode != "" {
		args = append(args, search.WorkMode)
		where.WriteString(` AND j.work_mode = $` + strconv.Itoa(len(args)))
	}
	if search.EmploymentType != "" {
		args = append(args, search.EmploymentType)
		where.WriteString(` AND j.employment_type = $` + strconv.Itoa(len(args)))
	}
	if search.Experience != "" {
		args = append(args, search.Experience)
		where.WriteString(` AND j.experience_level = $` + strconv.Itoa(len(args)))
	}
	slugs := make([]string, 0, len(search.Skills))
	for _, skill := range search.Skills {
		if slug := SkillSlug(skill); slug != "" {
			slugs = append(slugs, slug)
		}
	}
	if len(slugs) > 0 {
		args = append(args, slugs)
		where.WriteString(` AND EXISTS (
			SELECT 1 FROM job_skills js JOIN skills s ON s.id = js.skill_id
			WHERE js.job_id = j.id AND s.slug = ANY($` + strconv.Itoa(len(args)) + `::text[]))`)
	}

	whereClause := where.String()

	var total int
	countArgs := append([]any{}, args...)
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM jobs j WHERE `+whereClause, countArgs...).Scan(&total); err != nil {
		return nil, 0, wrapQueryError("count jobs", err)
	}

	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.pool.Query(ctx, `
		SELECT `+jobColumns+jobExtras+jobFrom+`
		WHERE `+whereClause+`
		ORDER BY j.published_at DESC NULLS LAST, j.id DESC
		LIMIT $`+strconv.Itoa(len(listArgs)-1)+` OFFSET $`+strconv.Itoa(len(listArgs)), listArgs...)
	if err != nil {
		return nil, 0, wrapQueryError("search jobs", err)
	}
	defer rows.Close()

	jobs, err := collectJobs(rows, "search jobs")
	if err != nil {
		return nil, 0, err
	}
	hydrated, err := s.hydrateJobs(ctx, jobs)
	if err != nil {
		return nil, 0, err
	}
	return hydrated, total, nil
}

// -------------------------------------------------------------- helpers ----

// replaceJobSkills is the in-transaction variant used by create/update.
func replaceJobSkills(ctx context.Context, tx querier, jobID int64, names []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM job_skills WHERE job_id = $1`, jobID); err != nil {
		return wrapQueryError("clear job skills", err)
	}
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		skill, err := ensureSkill(ctx, tx, name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO job_skills (job_id, skill_id) VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`, jobID, skill.ID); err != nil {
			return wrapQueryError("attach job skill", err)
		}
	}
	return nil
}

// hydrateJob loads the required skills for a single listing.
func hydrateJob(ctx context.Context, s *Store, job Job) (Job, error) {
	jobs, err := s.hydrateJobs(ctx, []Job{job})
	if err != nil {
		return Job{}, err
	}
	return jobs[0], nil
}

// hydrateJobs loads the required skills for every job in one query.
func (s *Store) hydrateJobs(ctx context.Context, jobs []Job) ([]Job, error) {
	if len(jobs) == 0 {
		return jobs, nil
	}
	ids := make([]int64, len(jobs))
	index := make(map[int64]int, len(jobs))
	for i, job := range jobs {
		ids[i] = job.ID
		index[job.ID] = i
		jobs[i].Skills = []Skill{}
	}

	rows, err := s.pool.Query(ctx, `
		SELECT js.job_id, s.id, s.name, s.slug
		FROM job_skills js JOIN skills s ON s.id = js.skill_id
		WHERE js.job_id = ANY($1::bigint[])
		ORDER BY s.name`, ids)
	if err != nil {
		return nil, wrapQueryError("load job skills", err)
	}
	defer rows.Close()

	for rows.Next() {
		var jobID int64
		var sk Skill
		if err := rows.Scan(&jobID, &sk.ID, &sk.Name, &sk.Slug); err != nil {
			return nil, wrapQueryError("scan job skill", err)
		}
		if i, ok := index[jobID]; ok {
			jobs[i].Skills = append(jobs[i].Skills, sk)
		}
	}
	return jobs, rows.Err()
}

func collectJobs(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}, op string) ([]Job, error) {
	var out []Job
	for rows.Next() {
		job, err := scanJobWithExtras(rows, op)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

func scanJob(row interface{ Scan(...any) error }, op string) (Job, error) {
	var j Job
	err := row.Scan(&j.ID, &j.OwnerUserID, &j.Company, &j.Title, &j.Description,
		&j.Requirements, &j.Location, &j.WorkMode, &j.EmploymentType,
		&j.ExperienceLevel, &j.SalaryMin, &j.SalaryMax, &j.SalaryCurrency,
		&j.Status, &j.PublishedAt, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		return Job{}, wrapQueryError(op, err)
	}
	return j, nil
}

func scanJobWithExtras(row interface{ Scan(...any) error }, op string) (Job, error) {
	var j Job
	err := row.Scan(&j.ID, &j.OwnerUserID, &j.Company, &j.Title, &j.Description,
		&j.Requirements, &j.Location, &j.WorkMode, &j.EmploymentType,
		&j.ExperienceLevel, &j.SalaryMin, &j.SalaryMax, &j.SalaryCurrency,
		&j.Status, &j.PublishedAt, &j.CreatedAt, &j.UpdatedAt,
		&j.Applicants, &j.OwnerName)
	if err != nil {
		return Job{}, wrapQueryError(op, err)
	}
	return j, nil
}

// escapeLike neutralises LIKE wildcards in user input.
func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	return strings.ReplaceAll(value, `_`, `\_`)
}
