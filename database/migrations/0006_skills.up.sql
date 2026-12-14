-- 0006_skills: the shared skill taxonomy plus the per-candidate assignments.
--
-- One canonical `skills` row is reused by candidate profiles and job listings,
-- which is what makes skill search and skill-overlap matching possible.


CREATE TABLE IF NOT EXISTS skills (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(80) NOT NULL,
    -- Lower-cased lookup key; the display form keeps its original casing.
    slug       VARCHAR(80) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT skills_name_not_empty CHECK (length(btrim(name)) > 0),
    CONSTRAINT skills_slug_key UNIQUE (slug)
);

COMMENT ON COLUMN skills.slug IS
    'lower(name) with punctuation normalised; case-insensitive identity for a skill.';

CREATE TABLE IF NOT EXISTS candidate_skills (
    user_id     BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id    BIGINT NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    -- "manual"  = typed by the candidate
    -- "cv"      = extracted from an uploaded CV
    source      VARCHAR(8) NOT NULL DEFAULT 'manual'
                CHECK (source IN ('manual', 'cv')),
    -- Optional self-assessed level, 0-100. NULL means "no level set", which is
    -- normal for skills extracted from a CV.
    proficiency INTEGER CHECK (proficiency IS NULL OR (proficiency >= 0 AND proficiency <= 100)),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, skill_id)
);

CREATE INDEX IF NOT EXISTS candidate_skills_skill_idx
    ON candidate_skills (skill_id);

COMMENT ON TABLE candidate_skills IS
    'Skills a candidate holds. Re-adding a CV skill keeps any manual proficiency.';

