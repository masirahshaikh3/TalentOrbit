-- 0010_application_events: append-only history of what happened to an
-- application. It powers the recruiter activity feed and stage conversions
-- without re-deriving state from a single status column.


CREATE TABLE IF NOT EXISTS application_events (
    id              BIGSERIAL PRIMARY KEY,
    application_id  BIGINT NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    actor_user_id   BIGINT REFERENCES users (id) ON DELETE SET NULL,
    -- "applied" for the initial submission, "status_changed" afterwards.
    kind            VARCHAR(24) NOT NULL
                    CHECK (kind IN ('applied', 'status_changed')),
    from_status     VARCHAR(12)
                    CHECK (from_status IS NULL OR from_status IN
                           ('applied', 'screening', 'interview', 'offer', 'rejected')),
    to_status       VARCHAR(12) NOT NULL
                    CHECK (to_status IN ('applied', 'screening', 'interview', 'offer', 'rejected')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT application_events_transition_chk
        CHECK (kind <> 'status_changed' OR from_status IS DISTINCT FROM to_status)
);

CREATE INDEX IF NOT EXISTS application_events_recent_idx
    ON application_events (created_at DESC);
CREATE INDEX IF NOT EXISTS application_events_app_idx
    ON application_events (application_id, created_at DESC);

COMMENT ON TABLE application_events IS
    'Actor is NULL when the account that acted was deleted.';

