// Package migrate applies the SQL files in database/migrations safely.
//
// Safety properties:
//   - every file runs inside its own transaction, so a failure rolls back
//     cleanly and leaves no half-applied schema;
//   - applied versions are recorded in schema_migrations with a SHA-256
//     checksum, so editing an already-applied migration is detected and
//     refused instead of silently diverging;
//   - files are applied in ascending filename order and each exactly once.
package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SchemaTable tracks applied migrations.
const SchemaTable = "schema_migrations"

// ErrChecksumMismatch signals that an applied migration file changed on disk.
var ErrChecksumMismatch = errors.New("migrate: checksum mismatch for an already-applied migration")

// Runner applies migrations from a directory against a pool.
type Runner struct {
	pool *pgxpool.Pool
	dir  string
}

// New creates a runner for the given migrations directory.
func New(pool *pgxpool.Pool, dir string) *Runner {
	return &Runner{pool: pool, dir: dir}
}

// File is a migration found on disk.
type File struct {
	Version  string
	Name     string
	Path     string
	Checksum string
}

// Status describes one migration and whether it has been applied.
type Status struct {
	File
	Applied   bool
	AppliedAt time.Time
}

// Up applies every pending migration and returns the versions it applied.
func (r *Runner) Up(ctx context.Context) ([]string, error) {
	if err := r.ensureTable(ctx); err != nil {
		return nil, err
	}

	files, err := r.listFiles()
	if err != nil {
		return nil, err
	}
	applied, err := r.applied(ctx)
	if err != nil {
		return nil, err
	}

	var ran []string
	for _, file := range files {
		if entry, ok := applied[file.Version]; ok {
			if entry.Checksum != "" && entry.Checksum != file.Checksum {
				return ran, fmt.Errorf("%w: %s", ErrChecksumMismatch, file.Name)
			}
			continue
		}
		if err := r.applyOne(ctx, file); err != nil {
			return ran, fmt.Errorf("migrate: %s: %w", file.Name, err)
		}
		ran = append(ran, file.Version)
	}
	return ran, nil
}

// Status reports every migration on disk and its application state.
func (r *Runner) Status(ctx context.Context) ([]Status, error) {
	if err := r.ensureTable(ctx); err != nil {
		return nil, err
	}
	files, err := r.listFiles()
	if err != nil {
		return nil, err
	}
	applied, err := r.applied(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]Status, 0, len(files))
	for _, file := range files {
		entry, ok := applied[file.Version]
		out = append(out, Status{
			File:      file,
			Applied:   ok,
			AppliedAt: entry.AppliedAt,
		})
	}
	return out, nil
}

func (r *Runner) ensureTable(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			version     TEXT PRIMARY KEY,
			checksum    TEXT NOT NULL,
			applied_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`, SchemaTable))
	if err != nil {
		return fmt.Errorf("migrate: ensure %s: %w", SchemaTable, err)
	}
	return nil
}

func (r *Runner) listFiles() ([]File, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, fmt.Errorf("migrate: read %s: %w", r.dir, err)
	}

	var files []File
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		path := filepath.Join(r.dir, entry.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("migrate: read %s: %w", entry.Name(), err)
		}
		sum := sha256.Sum256(body)
		files = append(files, File{
			Version:  strings.TrimSuffix(entry.Name(), ".up.sql"),
			Name:     entry.Name(),
			Path:     path,
			Checksum: hex.EncodeToString(sum[:]),
		})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("migrate: no *.up.sql files in %s", r.dir)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}

type appliedEntry struct {
	Checksum  string
	AppliedAt time.Time
}

func (r *Runner) applied(ctx context.Context) (map[string]appliedEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT version, checksum, applied_at FROM `+SchemaTable)
	if err != nil {
		return nil, fmt.Errorf("migrate: read %s: %w", SchemaTable, err)
	}
	defer rows.Close()

	out := map[string]appliedEntry{}
	for rows.Next() {
		var version, checksum string
		var appliedAt time.Time
		if err := rows.Scan(&version, &checksum, &appliedAt); err != nil {
			return nil, fmt.Errorf("migrate: scan %s: %w", SchemaTable, err)
		}
		out[version] = appliedEntry{Checksum: checksum, AppliedAt: appliedAt}
	}
	return out, rows.Err()
}

// applyOne runs the file and the bookkeeping insert in a single transaction.
func (r *Runner) applyOne(ctx context.Context, file File) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// No query arguments => pgx uses the simple protocol, so a multi-statement
	// migration file executes as one script inside this transaction.
	if _, err := tx.Exec(ctx, string(mustRead(file.Path))); err != nil {
		return fmt.Errorf("apply: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO `+SchemaTable+` (version, checksum) VALUES ($1, $2)`,
		file.Version, file.Checksum); err != nil {
		return fmt.Errorf("record: %w", err)
	}
	return tx.Commit(ctx)
}

func mustRead(path string) []byte {
	body, err := os.ReadFile(path)
	if err != nil {
		// listFiles already read every path successfully; a failure here means
		// the file disappeared between listing and applying.
		panic(fmt.Sprintf("migrate: read %s: %v", path, err))
	}
	return body
}

// DefaultDir returns the repository's migrations directory relative to the
// working directory of the running binary.
func DefaultDir() string {
	return filepath.Join("database", "migrations")
}
