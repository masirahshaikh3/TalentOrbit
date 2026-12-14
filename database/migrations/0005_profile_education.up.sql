-- 0005_profile_education: degrees, certificates and courses.


CREATE TABLE IF NOT EXISTS profile_education (
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    institution    VARCHAR(200) NOT NULL,
    degree         VARCHAR(140) NOT NULL,
    field_of_study VARCHAR(160),
    start_date     DATE,
    end_date       DATE,
    description    TEXT,
    sort_order     INTEGER NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT profile_education_dates_chk
        CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS profile_education_user_idx
    ON profile_education (user_id, sort_order DESC, end_date DESC NULLS LAST);

DROP TRIGGER IF EXISTS profile_education_touch ON profile_education;
CREATE TRIGGER profile_education_touch
    BEFORE UPDATE ON profile_education
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

