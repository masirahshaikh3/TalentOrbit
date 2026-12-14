// Package extract turns uploaded resumes into plain text and, from that text,
// into a list of skills.
//
// The two concerns are deliberately separate:
//
//   - Text() understands file formats (PDF, DOCX);
//   - SkillExtractor understands careers.
//
// Handlers depend on the interfaces only, so a future AI-backed extractor can
// replace either piece without touching the HTTP layer.
package extract

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MIME types the API accepts for uploads.
const (
	MIMEPDF  = "application/pdf"
	MIMEDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

// Limits applied while reading documents.
const (
	// MaxDocumentBytes caps how much of a file is parsed.
	MaxDocumentBytes = 5 << 20 // 5 MiB
	// MaxTextChars caps how much extracted text is kept; beyond this the
	// document is truncated rather than rejected, because the beginning of a
	// resume carries the most signal.
	MaxTextChars = 200_000
)

// Errors surfaced to the HTTP layer.
var (
	// ErrUnsupportedType means the MIME type is not one we can parse.
	ErrUnsupportedType = errors.New("extract: unsupported document type")
	// ErrTooLarge means the file exceeds MaxDocumentBytes.
	ErrTooLarge = errors.New("extract: document too large")
	// ErrNoText means the document parsed but yielded no usable text.
	ErrNoText = errors.New("extract: no text found in document")
)

// Text extracts readable text from a stored document. The path must already
// be inside the upload directory: callers resolve it, this function does not
// trust any client-supplied location.
func Text(path, mimeType string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("extract: stat document: %w", err)
	}
	if info.Size() > MaxDocumentBytes {
		return "", ErrTooLarge
	}

	var raw string
	switch mimeType {
	case MIMEPDF:
		raw, err = pdfText(path)
	case MIMEDOCX:
		raw, err = docxText(path)
	default:
		return "", ErrUnsupportedType
	}
	if err != nil {
		return "", err
	}

	text := normalise(raw)
	if text == "" {
		return "", ErrNoText
	}
	return text, nil
}

// Snippet returns the first n characters of a document's text with whitespace
// collapsed, for previews in the UI.
func Snippet(text string, n int) string {
	fields := strings.Fields(text)
	if n <= 0 {
		n = 200
	}
	joined := strings.Join(fields, " ")
	if len(joined) <= n {
		return joined
	}
	cut := joined[:n]
	// Break on a word boundary so a preview never ends mid-word.
	if space := strings.LastIndex(cut, " "); space > 0 {
		cut = cut[:space]
	}
	return cut + "…"
}

// normalise trims the runaway whitespace PDF extraction tends to produce.
func normalise(raw string) string {
	if len(raw) > MaxTextChars {
		raw = raw[:MaxTextChars]
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	var b strings.Builder
	b.Grow(len(raw))
	blank := false
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			if b.Len() > 0 && !blank {
				b.WriteByte('\n')
				blank = true
			}
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
		blank = false
	}
	return strings.TrimSpace(b.String())
}

// DetectMimeType guesses the type from the file's magic bytes. The client's
// Content-Type header is advisory only; this is what the server trusts.
func DetectMimeType(head []byte) (string, bool) {
	switch {
	case len(head) >= 4 && string(head[:4]) == "%PDF":
		return MIMEPDF, true
	case len(head) >= 4 && string(head[:4]) == "PK\x03\x04":
		return MIMEDOCX, true
	}
	return "", false
}

// LooksLikeDOCX reports whether an already-detected ZIP archive is a Word
// document rather than some other zip file.
func LooksLikeDOCX(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".docx")
}
