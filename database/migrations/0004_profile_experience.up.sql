-- 0004_profile_experience: work history entries, newest first via sort_order.


CREATE TABLE IF NOT EXISTS profile_experience (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role        VARCHAR(140) NOT NULL,
    company     VARCHAR(160) NOT NULL,
    location    VARCHAR(160),
    start_date  DATE NOT NULL,
    end_date    DATE,
    is_current  BOOLEAN NOT NULL DEFAULT FALSE,
    highlights  TEXT[] NOT NULL DEFAULT '{}',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT profile_experience_dates_chk
        CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT profile_experience_current_chk
        CHECK (NOT is_current OR end_date IS NULL)
);

COMMENT ON COLUMN profile_experience.highlights IS
    'Bullet points; an empty array is valid.';

CREATE INDEX IF NOT EXISTS profile_experience_user_idx
    ON profile_experience (user_id, sort_order DESC, start_date DESC);

DROP TRIGGER IF EXISTS profile_experience_touch ON profile_experience;
CREATE TRIGGER profile_experience_touch
    BEFORE UPDATE ON profile_experience
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

