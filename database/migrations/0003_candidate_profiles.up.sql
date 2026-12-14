-- 0003_candidate_profiles: everything a candidate says about themselves that
-- is not an experience/education entry (those live in 0004/0005).
--
-- A profile row is created lazily on the first write; readers treat a missing
-- row as an empty profile rather than an error.


CREATE TABLE IF NOT EXISTS candidate_profiles (
    user_id        BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    headline       VARCHAR(140),
    summary        TEXT,
    location       VARCHAR(160),
    portfolio_url  VARCHAR(300),
    open_to_work   BOOLEAN NOT NULL DEFAULT TRUE,

    -- Job-search preferences, surfaced in the profile sidebar.
    desired_roles  TEXT[] NOT NULL DEFAULT '{}',
    work_mode      VARCHAR(16) CHECK (work_mode IS NULL OR work_mode IN ('Remote', 'Hybrid', 'On-site')),
    notice_period  VARCHAR(40),
    salary_min     INTEGER CHECK (salary_min IS NULL OR salary_min >= 0),
    salary_max     INTEGER CHECK (salary_max IS NULL OR salary_max >= 0),
    salary_currency CHAR(3) CHECK (salary_currency IS NULL OR salary_currency ~ '^[A-Z]{3}$'),

    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- A range must not be inverted.
    CONSTRAINT candidate_profiles_salary_range_chk
        CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_min <= salary_max)
);

COMMENT ON TABLE candidate_profiles IS
    'Candidate-authored profile fields; owned exclusively by users.user_id.';

CREATE INDEX IF NOT EXISTS candidate_profiles_open_to_work_idx
    ON candidate_profiles (user_id) WHERE open_to_work;

-- updated_at maintenance, matching the 0001 convention (set_updated_at() is
-- defined by migration 0001).
DROP TRIGGER IF EXISTS candidate_profiles_touch ON candidate_profiles;
CREATE TRIGGER candidate_profiles_touch
    BEFORE UPDATE ON candidate_profiles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

