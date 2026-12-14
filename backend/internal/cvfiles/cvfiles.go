// Package cvfiles stores uploaded resumes on disk.
//
// Every file gets a server-generated name (128 bits of randomness plus the
// extension derived from the detected type), so a client-supplied filename can
// never influence where bytes land. The database keeps only that opaque
// relative path; the original name is stored separately, for display.
package cvfiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Errors surfaced to the HTTP layer.
var (
	// ErrInvalidPath means a stored path tried to escape the upload directory.
	ErrInvalidPath = errors.New("cvfiles: invalid stored path")
	// ErrNotFound means the file is missing from disk.
	ErrNotFound = errors.New("cvfiles: file not found")
)

// Store reads and writes documents inside a single directory.
type Store struct {
	dir string
}

// New prepares the upload directory and returns a store bound to it.
func New(dir string) (*Store, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("cvfiles: resolve upload dir: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o700); err != nil {
		return nil, fmt.Errorf("cvfiles: create upload dir: %w", err)
	}
	return &Store{dir: absolute}, nil
}

// Dir returns the absolute upload directory.
func (s *Store) Dir() string { return s.dir }

// Save writes data into the upload directory under a fresh random name and
// returns the path relative to that directory.
func (s *Store) Save(extension string, data []byte) (string, error) {
	extension = normaliseExtension(extension)
	name, err := randomName()
	if err != nil {
		return "", err
	}
	relative := name + extension
	if err := os.WriteFile(filepath.Join(s.dir, relative), data, 0o600); err != nil {
		return "", fmt.Errorf("cvfiles: write document: %w", err)
	}
	return relative, nil
}

// Open returns a read handle for a stored path, after checking that the path
// resolves inside the upload directory.
func (s *Store) Open(relative string) (io.ReadCloser, error) {
	path, err := s.resolve(relative)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("cvfiles: open document: %w", err)
	}
	return file, nil
}

// Remove deletes a stored document. A file that is already gone is not an
// error: callers treat deletion as best-effort after the row is removed.
func (s *Store) Remove(relative string) error {
	path, err := s.resolve(relative)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("cvfiles: remove document: %w", err)
	}
	return nil
}

// resolve validates a stored path and returns its absolute location.
func (s *Store) resolve(relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) {
		return "", ErrInvalidPath
	}
	clean := filepath.Clean(relative)
	if clean == "." || clean != relative || strings.HasPrefix(clean, "..") {
		return "", ErrInvalidPath
	}
	// Defence in depth: the resolved path must still be inside the directory.
	full := filepath.Join(s.dir, clean)
	if !strings.HasPrefix(full, s.dir+string(os.PathSeparator)) {
		return "", ErrInvalidPath
	}
	return full, nil
}

func randomName() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("cvfiles: generate name: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// normaliseExtension keeps only a known, safe suffix.
func normaliseExtension(ext string) string {
	switch strings.ToLower(ext) {
	case ".pdf":
		return ".pdf"
	case ".docx":
		return ".docx"
	default:
		return ""
	}
}
