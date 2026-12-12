package store

import (
	"context"
	"time"
)

// AuthStore is the persistence surface authentication depends on. Handlers
// and middleware accept this interface rather than *Store so tests can supply
// an in-memory implementation without touching PostgreSQL.
type AuthStore interface {
	CreateUser(ctx context.Context, params CreateUserParams) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetUserCredentialsByEmail(ctx context.Context, email string) (User, string, error)
	TouchLastLogin(ctx context.Context, id int64) error
	CountActiveSessions(ctx context.Context, userID int64) (int64, error)

	CreateSession(ctx context.Context, session Session) error
	GetSession(ctx context.Context, id string) (Session, error)
	DeleteSession(ctx context.Context, id string) error
	UpdateSessionRefresh(ctx context.Context, id, refreshTokenHash string, expiresAt time.Time) error
}

// Compile-time check that the PostgreSQL store satisfies the interface.
var _ AuthStore = (*Store)(nil)
