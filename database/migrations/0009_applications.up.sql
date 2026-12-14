-- 0009_applications: a candidate applying to a job with one of their CVs.
--
-- The unique index is the duplicate-application guard: a second POST for the
-- same (job, candidate) pair violates it and maps to HTTP 409.


CREATE TABLE IF NOT EXISTS applications (
    id           BIGSERIAL PRIMARY KEY,
    job_id       BIGINT NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    candidate_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- SET NULL: deleting a CV keeps the application record intact.
    cv_id        BIGINT REFERENCES cvs (id) ON DELETE SET NULL,
    status       VARCHAR(12) NOT NULL DEFAULT 'applied'
                 CHECK (status IN ('applied', 'screening', 'interview', 'offer', 'rejected')),
    cover_note   TEXT,
    applied_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT applications_unique UNIQUE (job_id, candidate_id)
);

CREATE INDEX IF NOT EXISTS applications_candidate_idx
    ON applications (candidate_id, applied_at DESC);
CREATE INDEX IF NOT EXISTS applications_job_status_idx
    ON applications (job_id, status);
CREATE INDEX IF NOT EXISTS applications_status_idx
    ON applications (status, applied_at DESC);

DROP TRIGGER IF EXISTS applications_touch ON applications;
CREATE TRIGGER applications_touch
    BEFORE UPDATE ON applications
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

