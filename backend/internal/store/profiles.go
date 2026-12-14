package store

import (
	"context"
	"time"
)

// ------------------------------------------------------------- profiles ----

// Every nullable text column is coalesced to ” : Go scans them into plain
// strings, and several writes deliberately store NULL for "not set".
const profileColumns = `user_id, COALESCE(headline, '') AS headline, COALESCE(summary, '') AS summary,
	COALESCE(location, '') AS location, COALESCE(portfolio_url, '') AS portfolio_url, open_to_work,
	desired_roles, COALESCE(work_mode, '') AS work_mode, COALESCE(notice_period, '') AS notice_period,
	salary_min, salary_max, COALESCE(salary_currency, '') AS salary_currency,
	created_at, updated_at`

// GetProfile loads the caller's profile row, or ErrNotFound when the account
// has never filled one in (the API treats that as an empty profile).
func (s *Store) GetProfile(ctx context.Context, userID int64) (CandidateProfile, error) {
	return scanProfile(s.pool.QueryRow(ctx,
		`SELECT `+profileColumns+` FROM candidate_profiles WHERE user_id = $1`, userID),
		"get candidate profile")
}

// UpsertProfile creates or fully replaces the caller's profile row. Every
// write is scoped to user_id, so a profile can only ever be edited by its
// owner.
func (s *Store) UpsertProfile(ctx context.Context, userID int64, in ProfileUpdate) (CandidateProfile, error) {
	roles := in.DesiredRoles
	if roles == nil {
		roles = []string{}
	}

	return scanProfile(s.pool.QueryRow(ctx, `
		INSERT INTO candidate_profiles
			(user_id, headline, summary, location, portfolio_url, open_to_work,
			 desired_roles, work_mode, notice_period, salary_min, salary_max, salary_currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), NULLIF($9, ''), $10, $11, NULLIF($12, ''))
		ON CONFLICT (user_id) DO UPDATE SET
			headline       = EXCLUDED.headline,
			summary        = EXCLUDED.summary,
			location       = EXCLUDED.location,
			portfolio_url  = EXCLUDED.portfolio_url,
			open_to_work   = EXCLUDED.open_to_work,
			desired_roles  = EXCLUDED.desired_roles,
			work_mode      = EXCLUDED.work_mode,
			notice_period  = EXCLUDED.notice_period,
			salary_min     = EXCLUDED.salary_min,
			salary_max     = EXCLUDED.salary_max,
			salary_currency = EXCLUDED.salary_currency
		RETURNING `+profileColumns,
		userID, in.Headline, in.Summary, in.Location, in.PortfolioURL, in.OpenToWork,
		roles, in.WorkMode, in.NoticePeriod, in.SalaryMin, in.SalaryMax, in.SalaryCurrency,
	), "upsert candidate profile")
}

func scanProfile(row interface{ Scan(...any) error }, op string) (CandidateProfile, error) {
	var p CandidateProfile
	var workMode *string
	if err := row.Scan(&p.UserID, &p.Headline, &p.Summary, &p.Location, &p.PortfolioURL,
		&p.OpenToWork, &p.DesiredRoles, &workMode, &p.NoticePeriod,
		&p.SalaryMin, &p.SalaryMax, &p.SalaryCurrency,
		&p.CreatedAt, &p.UpdatedAt); err != nil {
		return CandidateProfile{}, wrapQueryError(op, err)
	}
	if workMode != nil {
		p.WorkMode = *workMode
	}
	return p, nil
}

// ------------------------------------------------------------ experience ----

const experienceColumns = `id, user_id, role, company, COALESCE(location, '') AS location,
	start_date, end_date, is_current, highlights, sort_order, created_at, updated_at`

// ListExperience returns the caller's work history, newest entry first.
func (s *Store) ListExperience(ctx context.Context, userID int64) ([]ExperienceEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+experienceColumns+`
		FROM profile_experience
		WHERE user_id = $1
		ORDER BY sort_order DESC, start_date DESC, id DESC`, userID)
	if err != nil {
		return nil, wrapQueryError("list experience", err)
	}
	defer rows.Close()

	var out []ExperienceEntry
	for rows.Next() {
		var e ExperienceEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.Role, &e.Company, &e.Location,
			&e.StartDate, &e.EndDate, &e.IsCurrent, &e.Highlights, &e.SortOrder,
			&e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, wrapQueryError("scan experience", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CreateExperience appends an entry to the caller's own history.
func (s *Store) CreateExperience(ctx context.Context, userID int64, in ExperienceInput) (ExperienceEntry, error) {
	return scanExperience(s.pool.QueryRow(ctx, `
		INSERT INTO profile_experience
			(user_id, role, company, location, start_date, end_date, is_current, highlights, sort_order)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8,
			COALESCE((SELECT max(sort_order) FROM profile_experience WHERE user_id = $1), 0) + 1)
		RETURNING `+experienceColumns,
		userID, in.Role, in.Company, in.Location, in.StartDate, in.EndDate,
		in.IsCurrent, nonNilStrings(in.Highlights),
	), "create experience")
}

// UpdateExperience rewrites one entry, scoped to its owner.
func (s *Store) UpdateExperience(ctx context.Context, userID, id int64, in ExperienceInput) (ExperienceEntry, error) {
	return scanExperience(s.pool.QueryRow(ctx, `
		UPDATE profile_experience SET
			role = $3, company = $4, location = NULLIF($5, ''), start_date = $6,
			end_date = $7, is_current = $8, highlights = $9
		WHERE id = $1 AND user_id = $2
		RETURNING `+experienceColumns,
		id, userID, in.Role, in.Company, in.Location, in.StartDate, in.EndDate,
		in.IsCurrent, nonNilStrings(in.Highlights),
	), "update experience")
}

// DeleteExperience removes one entry owned by the caller.
func (s *Store) DeleteExperience(ctx context.Context, userID, id int64) error {
	return s.deleteOwned(ctx, "profile_experience", userID, id, "delete experience")
}

// ------------------------------------------------------------- education ----

const educationColumns = `id, user_id, institution, degree,
	COALESCE(field_of_study, '') AS field_of_study, start_date, end_date,
	COALESCE(description, '') AS description, sort_order, created_at, updated_at`

// ListEducation returns the caller's education entries, newest first.
func (s *Store) ListEducation(ctx context.Context, userID int64) ([]EducationEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+educationColumns+`
		FROM profile_education
		WHERE user_id = $1
		ORDER BY sort_order DESC, end_date DESC NULLS LAST, id DESC`, userID)
	if err != nil {
		return nil, wrapQueryError("list education", err)
	}
	defer rows.Close()

	var out []EducationEntry
	for rows.Next() {
		var e EducationEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.Institution, &e.Degree, &e.FieldOfStudy,
			&e.StartDate, &e.EndDate, &e.Description, &e.SortOrder,
			&e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, wrapQueryError("scan education", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CreateEducation appends an entry to the caller's own history.
func (s *Store) CreateEducation(ctx context.Context, userID int64, in EducationInput) (EducationEntry, error) {
	return scanEducation(s.pool.QueryRow(ctx, `
		INSERT INTO profile_education
			(user_id, institution, degree, field_of_study, start_date, end_date, description, sort_order)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, NULLIF($7, ''),
			COALESCE((SELECT max(sort_order) FROM profile_education WHERE user_id = $1), 0) + 1)
		RETURNING `+educationColumns,
		userID, in.Institution, in.Degree, in.FieldOfStudy,
		in.StartDate, in.EndDate, in.Description,
	), "create education")
}

// UpdateEducation rewrites one entry, scoped to its owner.
func (s *Store) UpdateEducation(ctx context.Context, userID, id int64, in EducationInput) (EducationEntry, error) {
	return scanEducation(s.pool.QueryRow(ctx, `
		UPDATE profile_education SET
			institution = $3, degree = $4, field_of_study = NULLIF($5, ''),
			start_date = $6, end_date = $7, description = NULLIF($8, '')
		WHERE id = $1 AND user_id = $2
		RETURNING `+educationColumns,
		id, userID, in.Institution, in.Degree, in.FieldOfStudy,
		in.StartDate, in.EndDate, in.Description,
	), "update education")
}

// DeleteEducation removes one entry owned by the caller.
func (s *Store) DeleteEducation(ctx context.Context, userID, id int64) error {
	return s.deleteOwned(ctx, "profile_education", userID, id, "delete education")
}

// -------------------------------------------------------------- helpers ----

// deleteOwned deletes a row by primary key while also matching the owner, so a
// foreign id reports ErrNotFound instead of revealing whether it exists.
func (s *Store) deleteOwned(ctx context.Context, table string, userID, id int64, op string) error {
	// table is a compile-time constant in this package, never user input.
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM `+table+` WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return wrapQueryError(op, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func scanExperience(row interface{ Scan(...any) error }, op string) (ExperienceEntry, error) {
	var e ExperienceEntry
	if err := row.Scan(&e.ID, &e.UserID, &e.Role, &e.Company, &e.Location,
		&e.StartDate, &e.EndDate, &e.IsCurrent, &e.Highlights, &e.SortOrder,
		&e.CreatedAt, &e.UpdatedAt); err != nil {
		return ExperienceEntry{}, wrapQueryError(op, err)
	}
	return e, nil
}

func scanEducation(row interface{ Scan(...any) error }, op string) (EducationEntry, error) {
	var e EducationEntry
	if err := row.Scan(&e.ID, &e.UserID, &e.Institution, &e.Degree, &e.FieldOfStudy,
		&e.StartDate, &e.EndDate, &e.Description, &e.SortOrder,
		&e.CreatedAt, &e.UpdatedAt); err != nil {
		return EducationEntry{}, wrapQueryError(op, err)
	}
	return e, nil
}

// DateOnly formats a date column for API responses as "YYYY-MM-DD".
func DateOnly(t time.Time) string { return t.UTC().Format("2006-01-02") }

// DateOnlyPtr formats an optional date column, returning "" when unset.
func DateOnlyPtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return DateOnly(*t)
}
