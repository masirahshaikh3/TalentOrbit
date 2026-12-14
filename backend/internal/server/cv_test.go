package server

import (
	"archive/zip"
	"bytes"
	"net/http"
	"strings"
	"testing"
)

// buildDOCX assembles a minimal .docx package containing the given paragraphs.
func buildDOCX(paragraphs ...string) []byte {
	var body bytes.Buffer
	for _, paragraph := range paragraphs {
		body.WriteString("<w:p><w:r><w:t>")
		body.WriteString(strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(paragraph))
		body.WriteString("</w:t></w:r></w:p>")
	}
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>` + body.String() + `</w:body></w:document>`

	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	part, err := writer.Create("word/document.xml")
	if err != nil {
		panic(err)
	}
	if _, err := part.Write([]byte(document)); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestUploadDocxExtractsTextAndSkills(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	document := buildDOCX(
		"Ada Lovelace - Software Engineer",
		"Skills: Go, PostgreSQL, Kubernetes, Docker",
		"Built REST APIs with Go and deployed them on Kubernetes.",
	)
	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies, "file", "resume.docx", document)

	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	body := decodeBody(t, rec)
	cv := body["cv"].(map[string]any)
	if cv["extraction_status"] != "complete" {
		t.Errorf("extraction_status = %v, want complete", cv["extraction_status"])
	}
	if cv["original_name"] != "resume.docx" {
		t.Errorf("original_name = %v", cv["original_name"])
	}
	skills, _ := body["extracted_skills"].([]any)
	if len(skills) == 0 {
		t.Fatalf("expected extracted skills, got %v", body)
	}

	// The extracted skills must now be on the candidate's profile, marked as
	// coming from the CV.
	profile := decodeBody(t, authedGET(env, "/api/v1/candidate/profile", cookies))
	profileSkills := profile["skills"].([]any)
	if len(profileSkills) == 0 {
		t.Fatalf("expected skills on the profile: %s", profile)
	}
	sawCVSource := false
	for _, entry := range profileSkills {
		skill := entry.(map[string]any)
		if skill["source"] == "cv" {
			sawCVSource = true
		}
	}
	if !sawCVSource {
		t.Errorf("expected at least one skill with source=cv: %v", profileSkills)
	}
}

func TestUploadRejectsUnsupportedType(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies,
		"file", "notes.txt", []byte("plain text, not a resume"))
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnsupportedMediaType, rec.Body.String())
	}
	if got := decodeError(t, rec).Error.Code; got != "unsupported_type" {
		t.Errorf("error.code = %q, want unsupported_type", got)
	}
}

func TestUploadRejectsEmptyFile(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies, "file", "resume.pdf", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestUploadRejectsIdenticalFileTwice(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	document := buildDOCX("Once only")
	first := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies, "file", "a.docx", document)
	if first.Code != http.StatusCreated {
		t.Fatalf("first upload status = %d (body: %s)", first.Code, first.Body.String())
	}
	second := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies, "file", "b.docx", document)
	if second.Code != http.StatusConflict {
		t.Fatalf("second upload status = %d, want %d (body: %s)", second.Code, http.StatusConflict, second.Body.String())
	}
	if got := decodeError(t, second).Error.Code; got != "duplicate_file" {
		t.Errorf("error.code = %q, want duplicate_file", got)
	}
}

func TestCVListDownloadAndDelete(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("ada"))

	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", cookies,
		"file", "resume.docx", buildDOCX("Skills: Python, Airflow"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	id := int64(decodeBody(t, rec)["cv"].(map[string]any)["id"].(float64))
	idPath := "/api/v1/candidate/cvs/" + formatID(float64(id))

	// List shows it without the full text.
	list := authedGET(env, "/api/v1/candidate/cvs", cookies)
	items := decodeBody(t, list)["cvs"].([]any)
	if len(items) != 1 {
		t.Fatalf("cv count = %d, want 1", len(items))
	}
	if _, ok := items[0].(map[string]any)["extracted_text"]; ok {
		t.Error("list responses must not include the full extracted text")
	}

	// Detail includes the text.
	detail := authedGET(env, idPath, cookies)
	if detail.Code != http.StatusOK {
		t.Fatalf("detail status = %d (body: %s)", detail.Code, detail.Body.String())
	}
	if text := decodeBody(t, detail)["extracted_text"].(string); !strings.Contains(text, "Airflow") {
		t.Errorf("extracted_text = %q", text)
	}

	// Download streams the bytes back with a safe filename.
	download := authedGET(env, idPath+"/download", cookies)
	if download.Code != http.StatusOK {
		t.Fatalf("download status = %d (body: %s)", download.Code, download.Body.String())
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, "resume.docx") {
		t.Errorf("Content-Disposition = %q", disposition)
	}
	if download.Body.Len() == 0 {
		t.Error("download body is empty")
	}

	// Delete removes it.
	del := env.do(http.MethodDelete, idPath, nil, withCookies(nil, cookies))
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", del.Code, http.StatusNoContent)
	}
	if items := decodeBody(t, authedGET(env, "/api/v1/candidate/cvs", cookies))["cvs"].([]any); len(items) != 0 {
		t.Errorf("cv count after delete = %d, want 0", len(items))
	}
}

func TestCVOwnershipIsEnforced(t *testing.T) {
	env := newTestEnv(t)
	ada := registerAndLogin(t, env, candidateRegistration("ada"))
	bob := registerAndLogin(t, env, candidateRegistration("bob"))

	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", ada,
		"file", "resume.docx", buildDOCX("Private document"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	id := int64(decodeBody(t, rec)["cv"].(map[string]any)["id"].(float64))
	idPath := "/api/v1/candidate/cvs/" + formatID(float64(id))

	if detail := authedGET(env, idPath, bob); detail.Code != http.StatusNotFound {
		t.Errorf("foreign detail status = %d, want %d", detail.Code, http.StatusNotFound)
	}
	if download := authedGET(env, idPath+"/download", bob); download.Code != http.StatusNotFound {
		t.Errorf("foreign download status = %d, want %d", download.Code, http.StatusNotFound)
	}
	del := env.do(http.MethodDelete, idPath, nil, withCookies(nil, bob))
	if del.Code != http.StatusNotFound {
		t.Errorf("foreign delete status = %d, want %d", del.Code, http.StatusNotFound)
	}

	// Ada's copy is untouched.
	if detail := authedGET(env, idPath, ada); detail.Code != http.StatusOK {
		t.Errorf("owner detail status = %d, want %d", detail.Code, http.StatusOK)
	}
}

func TestUploadRequiresAuthentication(t *testing.T) {
	env := newTestEnv(t)
	rec := env.doMultipart(http.MethodPost, "/api/v1/candidate/cvs", nil, "file", "resume.docx", buildDOCX("x"))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
