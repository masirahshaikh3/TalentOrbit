-- 0007_cvs: uploaded resumes.
--
-- The bytes live on disk under UPLOAD_DIR with a server-generated file name;
-- only that opaque path is stored, so a client-supplied name can never escape
-- the upload directory. The original name is kept purely for display.


CREATE TABLE IF NOT EXISTS cvs (
    id                BIGSERIAL PRIMARY KEY,
    user_id           BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    original_name     VARCHAR(255) NOT NULL,
    stored_path       VARCHAR(512) NOT NULL,
    mime_type         VARCHAR(64) NOT NULL
                      CHECK (mime_type IN ('application/pdf',
                                           'application/vnd.openxmlformats-officedocument.wordprocessingml.document')),
    size_bytes        BIGINT NOT NULL CHECK (size_bytes > 0),
    checksum_sha256   CHAR(64) NOT NULL,
    -- Plain text pulled out of the document; empty until extraction succeeds.
    extracted_text    TEXT NOT NULL DEFAULT '',
    -- pending | complete | failed
    extraction_status VARCHAR(16) NOT NULL DEFAULT 'pending'
                      CHECK (extraction_status IN ('pending', 'complete', 'failed')),
    extraction_error  VARCHAR(255),
    extracted_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT cvs_stored_path_key UNIQUE (stored_path)
);

CREATE INDEX IF NOT EXISTS cvs_user_idx ON cvs (user_id, created_at DESC);

-- One candidate rarely needs the same file twice: dedupe on content hash.
CREATE UNIQUE INDEX IF NOT EXISTS cvs_user_checksum_unique
    ON cvs (user_id, checksum_sha256);

COMMENT ON COLUMN cvs.checksum_sha256 IS
    'sha256 of the file bytes; identifies duplicate uploads per user.';

DROP TRIGGER IF EXISTS cvs_touch ON cvs;
CREATE TRIGGER cvs_touch
    BEFORE UPDATE ON cvs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

