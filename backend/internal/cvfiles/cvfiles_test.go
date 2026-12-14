package cvfiles

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndOpenRoundTrip(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	relative, err := store.Save(".pdf", []byte("%PDF-1.4 test"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if filepath.Ext(relative) != ".pdf" {
		t.Fatalf("unexpected name %q", relative)
	}
	if filepath.IsAbs(relative) {
		t.Fatalf("stored path must be relative: %q", relative)
	}

	file, err := store.Open(relative)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(data) != "%PDF-1.4 test" {
		t.Fatalf("read %q", data)
	}
}

func TestGeneratedNamesAreUnique(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	first, err := store.Save(".docx", []byte("a"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	second, err := store.Save(".docx", []byte("a"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if first == second {
		t.Fatalf("two uploads produced the same name %q", first)
	}
}

func TestPathTraversalIsRejected(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Plant a file outside the upload directory.
	outside := filepath.Join(filepath.Dir(dir), "outside.pdf")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	defer func() { _ = os.Remove(outside) }()

	for _, attempt := range []string{
		"../" + filepath.Base(outside),
		"../../etc/passwd",
		"/etc/passwd",
		"",
		".",
	} {
		if _, err := store.Open(attempt); err == nil {
			t.Errorf("Open(%q) should have failed", attempt)
		}
	}
}

func TestRemoveIsIdempotent(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	relative, err := store.Save(".pdf", []byte("%PDF"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.Remove(relative); err != nil {
		t.Fatalf("first Remove: %v", err)
	}
	if err := store.Remove(relative); err != nil {
		t.Fatalf("second Remove: %v", err)
	}
}

func TestRemoveRejectsEscapingPaths(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.Remove("../escape.pdf"); err != ErrInvalidPath {
		t.Fatalf("expected ErrInvalidPath, got %v", err)
	}
}

func TestSaveNormalisesExtension(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	relative, err := store.Save(".exe", []byte("x"))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if filepath.Ext(relative) != "" {
		t.Fatalf("unsafe extension survived: %q", relative)
	}
}
