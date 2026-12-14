// Package store provides PostgreSQL persistence for TalentOrbit.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"talentorbit/backend/internal/config"
)

// Sentinel errors surfaced to the service layer.
var (
	// ErrNotFound is returned when a row does not exist.
	ErrNotFound = errors.New("store: not found")
	// ErrDuplicateEmail is returned when an email is already registered.
	ErrDuplicateEmail = errors.New("store: email already registered")
	// ErrUnavailable is returned when the database cannot be reached.
	ErrUnavailable = errors.New("store: database unavailable")
	// ErrDuplicateApplication is returned when a candidate applies to the same
	// job twice (unique index applications_unique).
	ErrDuplicateApplication = errors.New("store: already applied")
	// ErrDuplicateCV is returned when a candidate uploads a byte-identical
	// file twice (unique index cvs_user_checksum_unique).
	ErrDuplicateCV = errors.New("store: identical file already uploaded")
	// ErrConflict is returned when a state transition is not allowed.
	ErrConflict = errors.New("store: conflict")
)

// Store wraps a pgx connection pool.
type Store struct {
	pool *pgxpool.Pool
}

// New builds a pooled store and verifies connectivity before returning, so a
// misconfigured DATABASE_URL fails fast at startup instead of at first use.
func New(ctx context.Context, cfg config.StoreConfig) (*Store, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("store: invalid DATABASE_URL: %w", err)
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	poolCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime
	if poolCfg.ConnConfig.ConnectTimeout == 0 {
		poolCfg.ConnConfig.ConnectTimeout = 10 * time.Second
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("store: create pool: %w", err)
	}

	s := &Store{pool: pool}
	pingCtx, cancel := context.WithTimeout(ctx, cfg.HealthTimeout)
	defer cancel()
	if err := s.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

// Ping verifies the pool can reach the database within the caller's deadline.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// Health performs a bounded readiness probe and reports the round-trip time.
func (s *Store) Health(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	if err := s.Ping(ctx); err != nil {
		return 0, err
	}
	return time.Since(start), nil
}

// Stats exposes pool counters for observability.
func (s *Store) Stats() *pgxpool.Stat { return s.pool.Stat() }

// Pool exposes the underlying pool for the migration runner.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// Close releases all pooled connections.
func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}
