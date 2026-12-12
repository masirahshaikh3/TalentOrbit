-- ------------------------------------------------------------------------------
-- TalentOrbit — migration 0001: users table
--
-- Stores both platform roles (candidate / recruiter). Passwords are never kept
-- in plaintext: `password_hash` holds a strong one-way hash (bcrypt or argon2id)
-- produced by the authentication layer in a later phase, and `password_algo`
-- records which algorithm encoded it so hashes can be upgraded over time.
-- ------------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS users (
    id             BIGSERIAL PRIMARY KEY,
    role           VARCHAR(16)  NOT NULL
                   CHECK (role IN ('candidate', 'recruiter')),
    full_name      VARCHAR(120) NOT NULL,
    email          VARCHAR(320) NOT NULL,
    password_hash  VARCHAR(255) NOT NULL,
    password_algo  VARCHAR(32)  NOT NULL DEFAULT 'bcrypt',
    email_verified BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    last_login_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_password_hash_not_empty CHECK (length(password_hash) > 0)
);

-- Case-insensitive uniqueness so Alice@Example.com and alice@example.com are
-- treated as the same account.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_unique
    ON users (lower(email));

CREATE INDEX IF NOT EXISTS users_role_idx ON users (role);
CREATE INDEX IF NOT EXISTS users_created_at_idx ON users (created_at DESC);

-- Keep updated_at honest without relying on application code.
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS users_set_updated_at ON users;
CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
