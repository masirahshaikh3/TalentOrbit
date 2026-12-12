-- ------------------------------------------------------------------------------
-- TalentOrbit — migration 0002: sessions table
--
-- Server-side records for browser sessions. The refresh token itself is never
-- stored; only its SHA-256 digest is kept, so a database leak cannot be turned
-- into a replayable session. Deleting a row invalidates the session at once,
-- which is what POST /api/v1/auth/logout does.
-- ------------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS sessions (
    id                  TEXT PRIMARY KEY,
    user_id             BIGINT NOT NULL
                        REFERENCES users (id) ON DELETE CASCADE,
    refresh_token_hash  TEXT   NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    user_agent          TEXT,
    CONSTRAINT sessions_refresh_hash_not_empty CHECK (length(refresh_token_hash) > 0)
);

CREATE INDEX IF NOT EXISTS sessions_user_id_idx ON sessions (user_id);
CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions (expires_at);
