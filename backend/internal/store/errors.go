package store

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// uniqueViolation is the PostgreSQL error code for constraint violations.
const uniqueViolation = "23505"

// notFound reports whether err means "no matching row".
func notFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// isUniqueViolation reports whether err is a PostgreSQL unique-constraint
// violation on the named constraint.
func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != uniqueViolation {
		return false
	}
	return constraint == "" || pgErr.ConstraintName == constraint
}

// wrapQueryError converts driver errors into the store's sentinel errors while
// preserving everything else for the caller.
func wrapQueryError(op string, err error) error {
	if err == nil {
		return nil
	}
	if notFound(err) {
		return ErrNotFound
	}
	return fmt.Errorf("store: %s: %w", op, err)
}
