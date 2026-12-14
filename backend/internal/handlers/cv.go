package handlers

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"talentorbit/backend/internal/extract"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// Upload limits. The body cap is deliberately a little larger than the file
// cap so the multipart envelope itself fits.
const (
	maxUploadBytes = extract.MaxDocumentBytes + (1 << 20)
	maxMemoryBytes = 2 << 20
)

type cvView struct {
	ID               int64   `json:"id"`
	OriginalName     string  `json:"original_name"`
	MimeType         string  `json:"mime_type"`
	SizeBytes        int64   `json:"size_bytes"`
	ExtractionStatus string  `json:"extraction_status"`
	ExtractionError  string  `json:"extraction_error,omitempty"`
	ExtractedAt      *string `json:"extracted_at"`
	CreatedAt        string  `json:"created_at"`
	Snippet          string  `json:"snippet,omitempty"`
}

func cvViewOf(cv store.CV) cvView {
	view := cvView{
		ID:               cv.ID,
		OriginalName:     cv.OriginalName,
		MimeType:         cv.MimeType,
		SizeBytes:        cv.SizeBytes,
		ExtractionStatus: cv.ExtractionStatus,
		CreatedAt:        cv.CreatedAt.UTC().Format(time.RFC3339),
	}
	if cv.ExtractionError != "" {
		view.ExtractionError = cv.ExtractionError
	}
	if cv.ExtractedAt != nil {
		formatted := cv.ExtractedAt.UTC().Format(time.RFC3339)
		view.ExtractedAt = &formatted
	}
	if cv.ExtractedText != "" {
		view.Snippet = extract.Snippet(cv.ExtractedText, 240)
	}
	return view
}

// ListCVs returns the caller's uploaded resumes (without their full text).
func (c *Candidate) ListCVs(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	cvs, err := c.stores.ListCVs(r.Context(), user.ID)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load your CVs")
		return
	}
	views := make([]cvView, 0, len(cvs))
	for _, cv := range cvs {
		views = append(views, cvViewOf(cv))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"cvs": views})
}

// GetCV returns one upload together with its extracted text, so candidates can
// review what the system read from their document.
func (c *Candidate) GetCV(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	cv, err := c.stores.GetCV(r.Context(), user.ID, id)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load that CV")
		return
	}
	view := cvViewOf(cv)
	view.Snippet = extract.Snippet(cv.ExtractedText, 4000)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"cv":             view,
		"extracted_text": cv.ExtractedText,
	})
}

// UploadCV accepts a PDF or DOCX resume, stores it, extracts its text and
// records any skills it recognises.
func (c *Candidate) UploadCV(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxMemoryBytes); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.ErrorFromRequest(w, r, http.StatusRequestEntityTooLarge, "file_too_large",
				"the upload must be 5 MB or smaller")
			return
		}
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_upload",
			"the upload could not be read; send the file as multipart/form-data with a \"file\" field")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := c.fileFromForm(r)
	if err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_upload", err.Error())
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, extract.MaxDocumentBytes+1))
	if err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_upload",
			"the uploaded file could not be read")
		return
	}
	if int64(len(data)) > extract.MaxDocumentBytes {
		httpx.ErrorFromRequest(w, r, http.StatusRequestEntityTooLarge, "file_too_large",
			"the upload must be 5 MB or smaller")
		return
	}
	if len(data) == 0 {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_upload",
			"the uploaded file is empty")
		return
	}

	mimeType, ok := extract.DetectMimeType(data)
	if !ok {
		httpx.ErrorFromRequest(w, r, http.StatusUnsupportedMediaType, "unsupported_type",
			"only PDF and DOCX files can be uploaded")
		return
	}
	if mimeType == extract.MIMEDOCX && !containsDocumentXML(data) {
		httpx.ErrorFromRequest(w, r, http.StatusUnsupportedMediaType, "unsupported_type",
			"that file is not a Word document")
		return
	}

	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])

	extension := ".pdf"
	if mimeType == extract.MIMEDOCX {
		extension = ".docx"
	}
	storedPath, err := c.files.Save(extension, data)
	if err != nil {
		c.logger.Error("store cv file failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"the file could not be stored")
		return
	}

	originalName := sanitizeFilename(header.Filename)
	cv, err := c.stores.CreateCV(r.Context(), store.CV{
		UserID:       user.ID,
		OriginalName: originalName,
		StoredPath:   storedPath,
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
		Checksum:     checksum,
	})
	if err != nil {
		// The row is the source of truth; a rejected insert means the file on
		// disk must go too.
		_ = c.files.Remove(storedPath)
		writeDomainError(w, r, c.logger, err, "could not record the upload")
		return
	}

	// Text extraction runs inline: documents are capped at 5 MB, so this stays
	// well inside a request's budget and keeps the response honest about what
	// was read.
	extractedSkills := c.extractInto(w, r, cv)

	// Reload so the response reflects the extraction that just happened.
	if stored, err := c.stores.GetCV(r.Context(), user.ID, cv.ID); err == nil {
		cv = stored
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"cv":               cvViewOf(cv),
		"extracted_skills": extractedSkills,
	})
}

// extractInto reads the stored document, persists its text and adds any
// recognised skills to the candidate's profile. Failures are recorded on the
// CV row instead of failing the upload.
func (c *Candidate) extractInto(w http.ResponseWriter, r *http.Request, cv store.CV) []string {
	path := filepath.Join(c.files.Dir(), cv.StoredPath)

	text, err := extract.Text(path, cv.MimeType)
	if err != nil {
		status := store.ExtractionFailed
		message := "we could not read any text from this file"
		if errors.Is(err, extract.ErrNoText) {
			message = "no selectable text found (scanned documents are not supported yet)"
		}
		if saveErr := c.stores.SaveCVExtraction(r.Context(), cv.ID, "", status, message, nil); saveErr != nil {
			c.logger.Error("record extraction failure failed", slog.String("error", saveErr.Error()))
		}
		return []string{}
	}

	now := time.Now().UTC()
	if err := c.stores.SaveCVExtraction(r.Context(), cv.ID, text, store.ExtractionComplete, "", &now); err != nil {
		c.logger.Error("record extraction success failed", slog.String("error", err.Error()))
		return []string{}
	}

	names := c.skills.Extract(text)
	if len(names) == 0 {
		return []string{}
	}

	existing, err := c.stores.ListCandidateSkills(r.Context(), cv.UserID)
	if err != nil {
		c.logger.Error("list skills before extraction failed", slog.String("error", err.Error()))
		return names
	}
	known := map[string]bool{}
	for _, skill := range existing {
		known[skill.Skill.Slug] = true
	}

	added := make([]string, 0, len(names))
	for _, name := range names {
		if known[store.SkillSlug(name)] {
			continue
		}
		if _, err := c.stores.AddCandidateSkill(r.Context(), cv.UserID, name, nil, store.SkillSourceCV); err != nil {
			c.logger.Warn("add extracted skill failed", slog.String("error", err.Error()))
			continue
		}
		known[store.SkillSlug(name)] = true
		added = append(added, name)
	}
	return added
}

// DownloadCV streams the stored bytes back to their owner as an attachment.
func (c *Candidate) DownloadCV(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	cv, err := c.stores.GetCV(r.Context(), user.ID, id)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not load that CV")
		return
	}

	file, err := c.files.Open(cv.StoredPath)
	if err != nil {
		c.logger.Error("open cv file failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusNotFound, "not_found", "the file is no longer available")
		return
	}
	defer func() { _ = file.Close() }()

	w.Header().Set("Content-Type", cv.MimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", cv.SizeBytes))
	w.Header().Set("Content-Disposition", contentDisposition(cv.OriginalName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, file); err != nil {
		c.logger.Warn("stream cv failed", slog.String("error", err.Error()))
	}
}

// DeleteCV removes the row and the bytes behind it.
func (c *Candidate) DeleteCV(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		unauthorized(w, r)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	storedPath, err := c.stores.DeleteCV(r.Context(), user.ID, id)
	if err != nil {
		writeDomainError(w, r, c.logger, err, "could not delete that CV")
		return
	}
	// The row is already gone; a leftover file is only ever a disk-space issue.
	if err := c.files.Remove(storedPath); err != nil {
		c.logger.Warn("remove cv file failed", slog.String("error", err.Error()))
	}
	w.WriteHeader(http.StatusNoContent)
}

// --------------------------------------------------------------- helpers -----

// fileFromForm pulls the "file" part out of the multipart body.
func (c *Candidate) fileFromForm(r *http.Request) (multipart.File, *multipart.FileHeader, error) {
	if r.MultipartForm == nil {
		return nil, nil, fmt.Errorf("missing multipart body")
	}
	if _, ok := r.MultipartForm.Value["file"]; !ok && len(r.MultipartForm.File["file"]) == 0 {
		// Tolerate the field name "cv" as well, but require exactly one file.
		if len(r.MultipartForm.File["cv"]) == 1 {
			header := r.MultipartForm.File["cv"][0]
			file, err := header.Open()
			return file, header, err
		}
		return nil, nil, fmt.Errorf("no file found: send the resume in the \"file\" field")
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("no file found: send the resume in the \"file\" field")
	}
	if len(files) > 1 {
		return nil, nil, fmt.Errorf("upload one file at a time")
	}
	header := files[0]
	file, err := header.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("the uploaded file could not be opened")
	}
	return file, header, nil
}

// containsDocumentXML reports whether a ZIP payload holds word/document.xml.
func containsDocumentXML(data []byte) bool {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			return true
		}
	}
	return false
}

// sanitizeFilename strips anything that could break a header or a path.
func sanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		switch r {
		case '"', '\'', '\n', '\r', '\t', '/', '\\':
			return -1
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "resume"
	}
	// The column is VARCHAR(128); keep a margin so multi-byte names and the
	// quoted Content-Disposition form always fit.
	const maxNameBytes = 120
	if len(name) > maxNameBytes {
		ext := filepath.Ext(name)
		base := name
		if len(ext) < maxNameBytes {
			base = strings.TrimSuffix(name, ext)
			ext = ext[:min(len(ext), 32)]
		} else {
			ext = ""
		}
		cut := maxNameBytes - len(ext)
		for cut > 0 && !utf8.ValidString(base[:cut]) {
			cut--
		}
		name = base[:cut] + ext
	}
	return name
}

// contentDisposition builds an attachment header with a safe filename.
func contentDisposition(filename string) string {
	ascii := strings.Map(func(r rune) rune {
		if r > 126 {
			return '_'
		}
		return r
	}, filename)
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`,
		strings.ReplaceAll(strings.ReplaceAll(ascii, `"`, ""), "\\", ""),
		urlEncode(filename))
}

// urlEncode percent-encodes a filename for the RFC 5987 filename* parameter.
func urlEncode(value string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || strings.ContainsRune("-._~", rune(ch)) {
			b.WriteByte(ch)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexDigits[ch>>4])
		b.WriteByte(hexDigits[ch&0x0F])
	}
	return b.String()
}
