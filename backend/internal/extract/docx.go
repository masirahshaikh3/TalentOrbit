package extract

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// docxText extracts text from a .docx package (which is a ZIP of XML parts).
// Only word/document.xml is read: headers, footers and comments are not part
// of the resume body.
func docxText(path string) (string, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("extract: open docx: %w", err)
	}
	defer func() { _ = reader.Close() }()

	var document *zip.File
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			document = file
			break
		}
	}
	if document == nil {
		return "", fmt.Errorf("extract: docx has no word/document.xml")
	}

	open, err := document.Open()
	if err != nil {
		return "", fmt.Errorf("extract: read docx part: %w", err)
	}
	defer func() { _ = open.Close() }()

	return readDocumentXML(open)
}

// readDocumentXML walks the document's XML tokens and rebuilds its text:
// every <w:p> becomes a paragraph break and <w:tab>/<w:br> become spaces and
// line breaks. XML entities (&amp; etc.) are decoded by the token reader.
func readDocumentXML(r io.Reader) (string, error) {
	decoder := xml.NewDecoder(r)

	var b strings.Builder
	b.Grow(4096)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("extract: parse docx xml: %w", err)
		}

		switch tok := token.(type) {
		case xml.CharData:
			b.Write(tok)
		case xml.StartElement:
			switch tok.Name.Local {
			case "tab":
				b.WriteByte(' ')
			case "br", "cr":
				b.WriteByte('\n')
			}
		case xml.EndElement:
			// Paragraph and table-cell boundaries both read as line breaks.
			switch tok.Name.Local {
			case "p", "tr":
				b.WriteByte('\n')
			case "tc":
				b.WriteByte('\t')
			}
		}
	}
	return b.String(), nil
}
