package store

import (
	"context"
	"time"
)

// Account roles. The database CHECK constraint mirrors these values.
const (
	RoleCandidate = "candidate"
	RoleRecruiter = "recruiter"
)

// ValidRole reports whether role is one of the supported account types.
func ValidRole(role string) bool {
	return role == RoleCandidate || role == RoleRecruiter
}

// User is an authenticated account row from the users table.
type User struct {
	ID            int64
	Role          string
	FullName      string
	Email         string
	EmailVerified bool
	IsActive      bool
	CreatedAt     time.Time
	LastLoginAt   *time.Time
}

// UserView is the API-facing projection of a User. The password hash is
// intentionally absent — it can never be serialised by accident.
type UserView struct {
	ID            int64      `json:"id"`
	Role          string     `json:"role"`
	FullName      string     `json:"full_name"`
	Email         string     `json:"email"`
	EmailVerified bool       `json:"email_verified"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
}

// View converts a User into its safe API representation.
func (u User) View() UserView {
	return UserView{
		ID:            u.ID,
		Role:          u.Role,
		FullName:      u.FullName,
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		CreatedAt:     u.CreatedAt,
		LastLoginAt:   u.LastLoginAt,
	}
}

// CreateUserParams is the input for account creation.
type CreateUserParams struct {
	Role         string
	FullName     string
	Email        string // already normalised to lower case by the caller
	PasswordHash string // Argon2id PHC string; never returned to clients
}

const userColumns = `id, role, full_name, email, email_verified, is_active, created_at, last_login_at`

// CreateUser inserts an account and returns the stored row.
func (s *Store) CreateUser(ctx context.Context, params CreateUserParams) (User, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO users (role, full_name, email, password_hash, password_algo)
		VALUES ($1, $2, $3, $4, 'argon2id')
		RETURNING `+userColumns,
		params.Role, params.FullName, params.Email, params.PasswordHash,
	)

	var u User
	if err := row.Scan(&u.ID, &u.Role, &u.FullName, &u.Email, &u.EmailVerified,
		&u.IsActive, &u.CreatedAt, &u.LastLoginAt); err != nil {
		// The case-insensitive unique index users_email_lower_unique enforces
		// one account per email address regardless of casing.
		if isUniqueViolation(err, "") {
			return User{}, ErrDuplicateEmail
		}
		return User{}, wrapQueryError("create user", err)
	}
	return u, nil
}

// GetUserByID loads an account by primary key.
func (s *Store) GetUserByID(ctx context.Context, id int64) (User, error) {
	return s.scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id), "get user by id")
}

// GetUserByEmail loads an account by email, case-insensitively.
func (s *Store) GetUserByEmail(ctx context.Context, email string) (User, error) {
	return s.scanUser(s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(email) = lower($1)`, email),
		"get user by email")
}

// GetUserCredentialsByEmail loads an account together with its password hash.
// The hash exists only inside this call so it can never reach an API response.
func (s *Store) GetUserCredentialsByEmail(ctx context.Context, email string) (User, string, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+userColumns+`, password_hash
		FROM users WHERE lower(email) = lower($1)`, email)

	var u User
	var passwordHash string
	if err := row.Scan(&u.ID, &u.Role, &u.FullName, &u.Email, &u.EmailVerified,
		&u.IsActive, &u.CreatedAt, &u.LastLoginAt, &passwordHash); err != nil {
		return User{}, "", wrapQueryError("get user credentials by email", err)
	}
	return u, passwordHash, nil
}

// TouchLastLogin records a successful sign-in.
func (s *Store) TouchLastLogin(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE users SET last_login_at = now() WHERE id = $1`, id)
	if err != nil {
		return wrapQueryError("touch last login", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountActiveSessions reports how many unexpired sessions a user has.
func (s *Store) CountActiveSessions(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM sessions
		WHERE user_id = $1 AND expires_at > now()`, userID).Scan(&count)
	if err != nil {
		return 0, wrapQueryError("count active sessions", err)
	}
	return count, nil
}

func (s *Store) scanUser(row interface{ Scan(...any) error }, op string) (User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.Role, &u.FullName, &u.Email, &u.EmailVerified,
		&u.IsActive, &u.CreatedAt, &u.LastLoginAt); err != nil {
		return User{}, wrapQueryError(op, err)
	}
	return u, nil
}
