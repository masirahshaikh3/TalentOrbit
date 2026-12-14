package extract

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"
)

// pdfText pulls the plain text layer out of a PDF file. Scanned documents
// without a text layer yield nothing, which callers surface as ErrNoText.
func pdfText(path string) (string, error) {
	f, reader, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("extract: open pdf: %w", err)
	}
	defer func() { _ = f.Close() }()

	plain, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("extract: read pdf text: %w", err)
	}

	// Cap the read so a pathological file cannot balloon memory.
	buf := bytes.Buffer{}
	if _, err := io.Copy(&buf, io.LimitReader(plain, MaxTextChars)); err != nil {
		return "", fmt.Errorf("extract: buffer pdf text: %w", err)
	}
	return buf.String(), nil
}
