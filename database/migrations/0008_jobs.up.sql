-- 0008_jobs: job listings owned by the recruiter who created them, plus the
-- skills a listing requires.


CREATE TABLE IF NOT EXISTS jobs (
    id               BIGSERIAL PRIMARY KEY,
    owner_user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    company          VARCHAR(120) NOT NULL,
    title            VARCHAR(160) NOT NULL,
    description      TEXT NOT NULL,
    requirements     TEXT[] NOT NULL DEFAULT '{}',
    location         VARCHAR(160) NOT NULL,
    work_mode        VARCHAR(16) NOT NULL CHECK (work_mode IN ('Remote', 'Hybrid', 'On-site')),
    employment_type  VARCHAR(24) NOT NULL
                     CHECK (employment_type IN ('Full-time', 'Part-time', 'Contract', 'Internship')),
    experience_level VARCHAR(16) NOT NULL
                     CHECK (experience_level IN ('Junior', 'Mid', 'Senior', 'Lead')),
    salary_min       INTEGER CHECK (salary_min IS NULL OR salary_min >= 0),
    salary_max       INTEGER CHECK (salary_max IS NULL OR salary_max >= 0),
    salary_currency  CHAR(3) NOT NULL DEFAULT 'EUR'
                     CHECK (salary_currency ~ '^[A-Z]{3}$'),
    -- draft = not visible to candidates, open = on the board, closed = taken down
    status           VARCHAR(8) NOT NULL DEFAULT 'draft'
                     CHECK (status IN ('draft', 'open', 'closed')),
    published_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT jobs_salary_range_chk
        CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_min <= salary_max),
    -- Only listings that have been published carry a publish timestamp.
    CONSTRAINT jobs_published_chk
        CHECK (status = 'draft' OR published_at IS NOT NULL)
);

COMMENT ON COLUMN jobs.published_at IS
    'First time the listing went live; preserved across close/reopen.';

CREATE INDEX IF NOT EXISTS jobs_owner_idx      ON jobs (owner_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS jobs_status_idx     ON jobs (status, published_at DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS jobs_location_idx   ON jobs (status, location);
CREATE INDEX IF NOT EXISTS jobs_employment_idx ON jobs (status, employment_type);
CREATE INDEX IF NOT EXISTS jobs_experience_idx ON jobs (status, experience_level);
CREATE INDEX IF NOT EXISTS jobs_work_mode_idx  ON jobs (status, work_mode);

CREATE TABLE IF NOT EXISTS job_skills (
    job_id     BIGINT NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    skill_id   BIGINT NOT NULL REFERENCES skills (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (job_id, skill_id)
);

CREATE INDEX IF NOT EXISTS job_skills_skill_idx ON job_skills (skill_id);

DROP TRIGGER IF EXISTS jobs_touch ON jobs;
CREATE TRIGGER jobs_touch
    BEFORE UPDATE ON jobs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

