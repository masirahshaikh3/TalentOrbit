package extract

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// buildPDF writes a minimal single-page PDF containing one line of text. The
// xref offsets are computed while writing so the file is structurally valid.
func buildPDF(t *testing.T, text string) string {
	t.Helper()

	stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET\n", text)
	objects := []string{
		"<</Type/Catalog/Pages 2 0 R>>",
		"<</Type/Pages/Kids[3 0 R]/Count 1>>",
		"<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>",
		fmt.Sprintf("<</Length %d>>stream\n%sendstream", len(stream), stream),
		"<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>",
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, body := range objects {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}

	startxref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n",
		len(objects)+1, startxref)

	path := filepath.Join(t.TempDir(), "resume.pdf")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write pdf: %v", err)
	}
	return path
}

func TestPDFExtraction(t *testing.T) {
	path := buildPDF(t, "Grace Hopper - Skills: COBOL, Compilers, Navy")

	text, err := Text(path, MIMEPDF)
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	if !bytes.Contains([]byte(text), []byte("Grace Hopper")) {
		t.Fatalf("expected the name in the extracted text, got %q", text)
	}
}

func TestPDFExtractionDetectsMimeType(t *testing.T) {
	path := buildPDF(t, "hello")
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = file.Close() }()

	head := make([]byte, 4)
	if _, err := file.Read(head); err != nil {
		t.Fatalf("read: %v", err)
	}
	if mime, ok := DetectMimeType(head); !ok || mime != MIMEPDF {
		t.Fatalf("detected %q %v", mime, ok)
	}
}
