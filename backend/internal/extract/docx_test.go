package extract

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeDOCX builds a minimal but valid .docx package containing the given
// paragraphs.
func writeDOCX(t *testing.T, paragraphs ...string) string {
	t.Helper()

	var body bytes.Buffer
	for _, paragraph := range paragraphs {
		body.WriteString("<w:p><w:r><w:t>")
		body.WriteString(xmlEscape(paragraph))
		body.WriteString("</w:t></w:r></w:p>")
	}
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>` + body.String() + `</w:body></w:document>`

	path := filepath.Join(t.TempDir(), "resume.docx")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create docx: %v", err)
	}
	archive := zip.NewWriter(file)
	part, err := archive.Create("word/document.xml")
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write([]byte(document)); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := archive.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	return path
}

func xmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return replacer.Replace(value)
}

func TestDocxExtraction(t *testing.T) {
	path := writeDOCX(t,
		"Ada Lovelace",
		"Software Engineer & mathematician",
		"Skills: Python, Go, PostgreSQL",
	)

	text, err := Text(path, MIMEDOCX)
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	for _, want := range []string{"Ada Lovelace", "& mathematician", "Skills: Python, Go, PostgreSQL"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
}

func TestDocxExtractionYieldsSkills(t *testing.T) {
	path := writeDOCX(t, "Skills", "Kubernetes, Terraform, Grafana")

	text, err := Text(path, MIMEDOCX)
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	got := NewDictionary().Extract(text)
	for _, want := range []string{"Kubernetes", "Terraform", "Grafana"} {
		if !contains(got, want) {
			t.Errorf("expected %q, got %v", want, got)
		}
	}
}

func TestTextRejectsUnknownType(t *testing.T) {
	path := writeDOCX(t, "hello")
	if _, err := Text(path, "image/png"); err != ErrUnsupportedType {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
}

func TestTextRejectsMissingFile(t *testing.T) {
	if _, err := Text(filepath.Join(t.TempDir(), "nope.pdf"), MIMEPDF); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestTextRejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.pdf")
	if err := os.WriteFile(path, make([]byte, MaxDocumentBytes+1), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := Text(path, MIMEPDF); err != ErrTooLarge {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}
}

func TestDetectMimeType(t *testing.T) {
	if mime, ok := DetectMimeType([]byte("%PDF-1.4")); !ok || mime != MIMEPDF {
		t.Errorf("pdf detection failed: %q %v", mime, ok)
	}
	if mime, ok := DetectMimeType([]byte("PK\x03\x04rest")); !ok || mime != MIMEDOCX {
		t.Errorf("docx detection failed: %q %v", mime, ok)
	}
	if _, ok := DetectMimeType([]byte("<html>")); ok {
		t.Error("html should not be detected as a resume")
	}
}

func TestSnippet(t *testing.T) {
	text := "one two three four five"
	if got := Snippet(text, 9); got != "one two…" {
		t.Errorf("got %q", got)
	}
	if got := Snippet("short", 100); got != "short" {
		t.Errorf("got %q", got)
	}
}
