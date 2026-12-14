package store

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// SkillSlug normalises a skill name into its identity key: trimmed, lower
// case and with internal whitespace collapsed. Punctuation is preserved so
// "C++", "Node.js" and "CI/CD" stay distinct skills.
func SkillSlug(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(name))), " ")
}

const skillColumns = `s.id, s.name, s.slug`

// ListCandidateSkills returns the skills assigned to a candidate account.
func (s *Store) ListCandidateSkills(ctx context.Context, userID int64) ([]CandidateSkill, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+skillColumns+`, cs.source, cs.proficiency, cs.created_at
		FROM candidate_skills cs
		JOIN skills s ON s.id = cs.skill_id
		WHERE cs.user_id = $1
		ORDER BY cs.proficiency DESC NULLS LAST, s.name`, userID)
	if err != nil {
		return nil, wrapQueryError("list candidate skills", err)
	}
	defer rows.Close()

	var out []CandidateSkill
	for rows.Next() {
		var cs CandidateSkill
		if err := rows.Scan(&cs.Skill.ID, &cs.Skill.Name, &cs.Skill.Slug,
			&cs.Source, &cs.Proficiency, &cs.CreatedAt); err != nil {
			return nil, wrapQueryError("scan candidate skill", err)
		}
		out = append(out, cs)
	}
	return out, rows.Err()
}

// AddCandidateSkill assigns a skill to a candidate, creating the taxonomy row
// when it does not exist yet. Re-adding a skill the account already holds is
// a no-op that keeps the stored display name, proficiency and manual source.
func (s *Store) AddCandidateSkill(ctx context.Context, userID int64, name string, proficiency *int, source string) (CandidateSkill, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CandidateSkill{}, wrapQueryError("add candidate skill", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	skill, err := ensureSkill(ctx, tx, name)
	if err != nil {
		return CandidateSkill{}, err
	}

	var cs CandidateSkill
	cs.Skill = skill
	row := tx.QueryRow(ctx, `
		INSERT INTO candidate_skills (user_id, skill_id, source, proficiency)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, skill_id) DO UPDATE SET
			source      = CASE WHEN EXCLUDED.source = 'manual' THEN 'manual'
			                  ELSE candidate_skills.source END,
			proficiency = COALESCE(candidate_skills.proficiency, EXCLUDED.proficiency)
		RETURNING source, proficiency, created_at`,
		userID, skill.ID, source, proficiency)
	if err := row.Scan(&cs.Source, &cs.Proficiency, &cs.CreatedAt); err != nil {
		return CandidateSkill{}, wrapQueryError("assign candidate skill", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return CandidateSkill{}, wrapQueryError("commit candidate skill", err)
	}
	return cs, nil
}

// UpdateCandidateSkillProficiency changes the self-assessed level of a skill
// the candidate already holds.
func (s *Store) UpdateCandidateSkillProficiency(ctx context.Context, userID, skillID int64, proficiency *int) (CandidateSkill, error) {
	var cs CandidateSkill
	row := s.pool.QueryRow(ctx, `
		UPDATE candidate_skills SET proficiency = $3
		WHERE user_id = $1 AND skill_id = $2
		RETURNING source, proficiency, created_at`, userID, skillID, proficiency)
	if err := row.Scan(&cs.Source, &cs.Proficiency, &cs.CreatedAt); err != nil {
		return CandidateSkill{}, wrapQueryError("update candidate skill", err)
	}

	skillRow := s.pool.QueryRow(ctx,
		`SELECT `+skillColumns+` FROM skills s WHERE s.id = $1`, skillID)
	if err := skillRow.Scan(&cs.Skill.ID, &cs.Skill.Name, &cs.Skill.Slug); err != nil {
		return CandidateSkill{}, wrapQueryError("load skill", err)
	}
	return cs, nil
}

// RemoveCandidateSkill detaches a skill from a candidate account.
func (s *Store) RemoveCandidateSkill(ctx context.Context, userID, skillID int64) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM candidate_skills WHERE user_id = $1 AND skill_id = $2`, userID, skillID)
	if err != nil {
		return wrapQueryError("remove candidate skill", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// EnsureSkills upserts every name into the taxonomy and returns the resulting
// rows in the same order as the input, skipping empty entries.
func (s *Store) EnsureSkills(ctx context.Context, names []string) ([]Skill, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, wrapQueryError("ensure skills", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	out := make([]Skill, 0, len(names))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		skill, err := ensureSkill(ctx, tx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, skill)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, wrapQueryError("commit skills", err)
	}
	return out, nil
}

// ListJobSkills returns the skills required by a listing.
func (s *Store) ListJobSkills(ctx context.Context, jobID int64) ([]Skill, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+skillColumns+`
		FROM job_skills js
		JOIN skills s ON s.id = js.skill_id
		WHERE js.job_id = $1
		ORDER BY s.name`, jobID)
	if err != nil {
		return nil, wrapQueryError("list job skills", err)
	}
	defer rows.Close()

	var out []Skill
	for rows.Next() {
		var sk Skill
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Slug); err != nil {
			return nil, wrapQueryError("scan job skill", err)
		}
		out = append(out, sk)
	}
	return out, rows.Err()
}

// ReplaceJobSkills swaps a listing's required skills in a single transaction.
func (s *Store) ReplaceJobSkills(ctx context.Context, jobID int64, names []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return wrapQueryError("replace job skills", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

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
	return tx.Commit(ctx)
}

// ensureSkill inserts a taxonomy row or returns the one that already exists.
func ensureSkill(ctx context.Context, tx querier, name string) (Skill, error) {
	trimmed := strings.TrimSpace(name)
	var sk Skill
	row := tx.QueryRow(ctx, `
		INSERT INTO skills (name, slug) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = skills.name
		RETURNING id, name, slug`, trimmed, SkillSlug(trimmed))
	if err := row.Scan(&sk.ID, &sk.Name, &sk.Slug); err != nil {
		return Skill{}, wrapQueryError("ensure skill", err)
	}
	return sk, nil
}

// querier is the subset of *pgxpool.Pool and pgx.Tx that transactional
// writes in this package need.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}
