package store

import (
	"context"
	"time"
)

// Session is a server-side record of an authenticated browser session.
// The refresh token itself is never stored — only its SHA-256 hash, so a
// database leak cannot be replayed as a live session.
type Session struct {
	ID               string
	UserID           int64
	RefreshTokenHash string
	ExpiresAt        time.Time
	CreatedAt        time.Time
	UserAgent        string
}

// CreateSession persists a new session.
func (s *Store) CreateSession(ctx context.Context, session Session) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, user_agent)
		VALUES ($1, $2, $3, $4, $5)`,
		session.ID, session.UserID, session.RefreshTokenHash, session.ExpiresAt, session.UserAgent,
	)
	if err != nil {
		if isUniqueViolation(err, "") {
			return ErrNotFound
		}
		return wrapQueryError("create session", err)
	}
	return nil
}

// GetSession loads a session by id. Expired sessions are treated as missing.
func (s *Store) GetSession(ctx context.Context, id string) (Session, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, user_id, refresh_token_hash, expires_at, created_at, COALESCE(user_agent, '')
		FROM sessions
		WHERE id = $1 AND expires_at > now()`, id)

	var session Session
	if err := row.Scan(&session.ID, &session.UserID, &session.RefreshTokenHash,
		&session.ExpiresAt, &session.CreatedAt, &session.UserAgent); err != nil {
		return Session{}, wrapQueryError("get session", err)
	}
	return session, nil
}

// DeleteSession revokes a session. It is idempotent: deleting an unknown
// session is not an error.
func (s *Store) DeleteSession(ctx context.Context, id string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id); err != nil {
		return wrapQueryError("delete session", err)
	}
	return nil
}

// UpdateSessionRefresh rotates the stored refresh-token hash and lifetime.
func (s *Store) UpdateSessionRefresh(ctx context.Context, id, refreshTokenHash string, expiresAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sessions SET refresh_token_hash = $2, expires_at = $3
		WHERE id = $1 AND expires_at > now()`, id, refreshTokenHash, expiresAt)
	if err != nil {
		return wrapQueryError("update session refresh token", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// PurgeExpiredSessions removes stale session rows (housekeeping).
func (s *Store) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	if err != nil {
		return 0, wrapQueryError("purge expired sessions", err)
	}
	return tag.RowsAffected(), nil
}
