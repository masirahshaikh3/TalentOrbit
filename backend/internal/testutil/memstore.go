// Package testutil provides test doubles shared by the backend test suites.
package testutil

import (
	"context"
	"strings"
	"sync"
	"time"

	"talentorbit/backend/internal/store"
)

// MemStore is an in-memory implementation of store.AuthStore.
//
// It exists so HTTP-level authentication tests exercise the real handlers,
// middleware, cookies and JWTs without requiring a running PostgreSQL. The
// SQL-backed implementation is covered separately by the integration tests
// in internal/store.
type MemStore struct {
	mu         sync.Mutex
	users      map[int64]memUser
	sessions   map[string]store.Session
	nextUserID int64
	now        func() time.Time
}

type memUser struct {
	user         store.User
	passwordHash string
}

// NewMemStore builds an empty in-memory store.
func NewMemStore() *MemStore {
	return &MemStore{
		users:      map[int64]memUser{},
		sessions:   map[string]store.Session{},
		nextUserID: 1000,
		now:        time.Now,
	}
}

// SetClock overrides the store clock so tests can expire sessions on demand.
func (m *MemStore) SetClock(now func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = now
}

// CreateUser inserts an account, rejecting duplicate emails like the database
// unique index does.
func (m *MemStore) CreateUser(_ context.Context, params store.CreateUserParams) (store.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(params.Email))
	for _, existing := range m.users {
		if strings.ToLower(existing.user.Email) == email {
			return store.User{}, store.ErrDuplicateEmail
		}
	}

	m.nextUserID++
	user := store.User{
		ID:            m.nextUserID,
		Role:          params.Role,
		FullName:      params.FullName,
		Email:         email,
		EmailVerified: false,
		IsActive:      true,
		CreatedAt:     m.now().UTC(),
	}
	m.users[user.ID] = memUser{user: user, passwordHash: params.PasswordHash}
	return user, nil
}

// GetUserByID returns a stored account by id.
func (m *MemStore) GetUserByID(_ context.Context, id int64) (store.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	record, ok := m.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return record.user, nil
}

// GetUserByEmail returns a stored account by email, case-insensitively.
func (m *MemStore) GetUserByEmail(_ context.Context, email string) (store.User, error) {
	user, _, err := m.credentials(email)
	return user, err
}

// GetUserCredentialsByEmail returns the account and its stored password hash.
func (m *MemStore) GetUserCredentialsByEmail(_ context.Context, email string) (store.User, string, error) {
	return m.credentials(email)
}

func (m *MemStore) credentials(email string) (store.User, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	needle := strings.ToLower(strings.TrimSpace(email))
	for _, record := range m.users {
		if strings.ToLower(record.user.Email) == needle {
			return record.user, record.passwordHash, nil
		}
	}
	return store.User{}, "", store.ErrNotFound
}

// TouchLastLogin records a successful sign-in.
func (m *MemStore) TouchLastLogin(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	record, ok := m.users[id]
	if !ok {
		return store.ErrNotFound
	}
	at := m.now().UTC()
	record.user.LastLoginAt = &at
	m.users[id] = record
	return nil
}

// CountActiveSessions counts unexpired sessions for a user.
func (m *MemStore) CountActiveSessions(_ context.Context, userID int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var count int64
	for _, session := range m.sessions {
		if session.UserID == userID && session.ExpiresAt.After(m.now()) {
			count++
		}
	}
	return count, nil
}

// CreateSession stores a new session.
func (m *MemStore) CreateSession(_ context.Context, session store.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.sessions[session.ID]; exists {
		return store.ErrNotFound
	}
	m.sessions[session.ID] = session
	return nil
}

// GetSession returns a non-expired session by id.
func (m *MemStore) GetSession(_ context.Context, id string) (store.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[id]
	if !ok || !session.ExpiresAt.After(m.now()) {
		return store.Session{}, store.ErrNotFound
	}
	return session, nil
}

// DeleteSession revokes a session (idempotent).
func (m *MemStore) DeleteSession(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sessions, id)
	return nil
}

// UpdateSessionRefresh rotates the stored refresh-token digest.
func (m *MemStore) UpdateSessionRefresh(_ context.Context, id, hash string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[id]
	if !ok || !session.ExpiresAt.After(m.now()) {
		return store.ErrNotFound
	}
	session.RefreshTokenHash = hash
	session.ExpiresAt = expiresAt
	m.sessions[id] = session
	return nil
}

// SessionCount reports how many sessions exist (test convenience).
func (m *MemStore) SessionCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sessions)
}
