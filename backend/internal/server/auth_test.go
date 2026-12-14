package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/config"
	"talentorbit/backend/internal/store"
	"talentorbit/backend/internal/testutil"
)

// ------------------------------------------------------------- helpers -----

type registerBody struct {
	FullName        string `json:"full_name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Role            string `json:"role"`
}

func loginBody(email, password string) map[string]string {
	return map[string]string{"email": email, "password": password}
}

func candidateRegistration(prefix string) registerBody {
	return registerBody{
		FullName:        "Ada Lovelace",
		Email:           prefix + "@example.com",
		Password:        "correct horse 9",
		ConfirmPassword: "correct horse 9",
		Role:            store.RoleCandidate,
	}
}

// registerAndLogin creates an account and returns the session cookies.
func registerAndLogin(t *testing.T, env *testEnv, body registerBody) []*http.Cookie {
	t.Helper()
	rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	return sessionCookies(rec)
}

// authedGET performs an authenticated GET with the supplied session cookies.
func authedGET(env *testEnv, target string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	return env.do(http.MethodGet, target, nil, withCookies(nil, cookies))
}

func userField(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	body := decodeBody(t, rec)
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatalf("response has no user object: %s", rec.Body.String())
	}
	return user
}

// ------------------------------------------------------------ registration ---

func TestRegisterCandidateSucceedsAndStartsSession(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("ada")

	rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	user := userField(t, rec)
	if user["email"] != "ada@example.com" {
		t.Errorf("email = %v, want ada@example.com", user["email"])
	}
	if user["role"] != store.RoleCandidate {
		t.Errorf("role = %v, want candidate", user["role"])
	}
	if user["full_name"] != "Ada Lovelace" {
		t.Errorf("full_name = %v", user["full_name"])
	}

	// The password hash must never appear in any API response.
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("response must not mention the password: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "$argon2id$") {
		t.Error("response must not leak the password hash")
	}

	// Registration must set both HttpOnly session cookies.
	cookies := sessionCookies(rec)
	if len(cookies) < 2 {
		t.Fatalf("expected access and refresh cookies, got %d", len(cookies))
	}
	names := map[string]*http.Cookie{}
	for _, c := range cookies {
		names[c.Name] = c
	}
	access, ok := names[auth.AccessTokenCookie]
	if !ok {
		t.Fatalf("missing %s cookie", auth.AccessTokenCookie)
	}
	if !access.HttpOnly {
		t.Error("access cookie must be HttpOnly")
	}
	if access.SameSite != http.SameSiteLaxMode {
		t.Errorf("access cookie SameSite = %v, want Lax", access.SameSite)
	}
	if names[auth.RefreshTokenCookie] == nil {
		t.Fatalf("missing %s cookie", auth.RefreshTokenCookie)
	}
}

// Production session cookies must be `SameSite=None; Secure` so a frontend
// hosted on a different origin (talentorbit-frontend.onrender.com calling
// talentorbit-api-new.onrender.com) still attaches them to fetch/XHR. With
// SameSite=Lax the browser would only send them on top-level navigations, so
// the follow-up GET /auth/me would arrive cookie-less and answer 401 even
// though login returned 200.
func TestProductionSessionCookiesAreCrossSiteCapable(t *testing.T) {
	const frontendOrigin = "https://talentorbit-frontend.onrender.com"
	env := newTestEnvWithConfig(t, config.Config{
		Port:               "8080",
		AppEnv:             "production",
		CORSAllowedOrigins: []string{frontendOrigin},
		CookieSecure:       true,
	})
	headers := map[string]string{"Origin": frontendOrigin}

	rec := env.do(http.MethodPost, "/api/v1/auth/register", candidateRegistration("cross"), headers)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	cookies := sessionCookies(rec)
	byName := map[string]*http.Cookie{}
	for _, c := range cookies {
		byName[c.Name] = c
	}

	wantPaths := map[string]string{
		auth.AccessTokenCookie:  "/",
		auth.RefreshTokenCookie: auth.RefreshCookiePath,
	}
	for name, wantPath := range wantPaths {
		c, ok := byName[name]
		if !ok {
			t.Fatalf("missing %s cookie", name)
		}
		if c.SameSite != http.SameSiteNoneMode {
			t.Errorf("%s SameSite = %v, want None so cross-origin requests carry it", name, c.SameSite)
		}
		if !c.Secure {
			t.Errorf("%s must be Secure (required alongside SameSite=None)", name)
		}
		if !c.HttpOnly {
			t.Errorf("%s must stay HttpOnly", name)
		}
		if c.Value == "" {
			t.Errorf("%s must carry a token", name)
		}
		if c.Path != wantPath {
			t.Errorf("%s Path = %q, want %q", name, c.Path, wantPath)
		}
		if c.MaxAge <= 0 {
			t.Errorf("%s MaxAge = %d, want a positive lifetime", name, c.MaxAge)
		}
	}

	// The authenticated GET the frontend performs right after login must work.
	if me := env.do(http.MethodGet, "/api/v1/auth/me", nil, withCookies(headers, cookies)); me.Code != http.StatusOK {
		t.Fatalf("GET /auth/me with session cookies = %d, want 200 (body: %s)", me.Code, me.Body.String())
	}

	// Sign-out must clear the cookies under the same policy, otherwise the
	// browser drops the replacement and keeps the stale session cookie.
	out := env.do(http.MethodPost, "/api/v1/auth/logout", nil, withCookies(headers, cookies))
	if out.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", out.Code, http.StatusNoContent)
	}
	cleared := 0
	for _, c := range sessionCookies(out) {
		if c.MaxAge >= 0 && c.Value != "" {
			continue
		}
		cleared++
		if c.SameSite != http.SameSiteNoneMode {
			t.Errorf("cleared %s SameSite = %v, want None", c.Name, c.SameSite)
		}
		if !c.Secure {
			t.Errorf("cleared %s must be Secure", c.Name)
		}
	}
	if cleared != len(wantPaths) {
		t.Errorf("cleared %d cookies, want %d", cleared, len(wantPaths))
	}
}

func TestRegisterRecruiterSucceeds(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("grace")
	body.Role = store.RoleRecruiter
	body.FullName = "Grace Hopper"

	rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if user := userField(t, rec); user["role"] != store.RoleRecruiter {
		t.Errorf("role = %v, want recruiter", user["role"])
	}
}

func TestRegisterDuplicateEmailIsRejected(t *testing.T) {
	env := newTestEnv(t)
	registerAndLogin(t, env, candidateRegistration("dup"))

	rec := env.do(http.MethodPost, "/api/v1/auth/register", candidateRegistration("dup"), nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusConflict, rec.Body.String())
	}
	if got := decodeError(t, rec).Error.Code; got != "email_taken" {
		t.Errorf("error.code = %q, want email_taken", got)
	}
}

func TestRegisterDuplicateEmailIsCaseInsensitive(t *testing.T) {
	env := newTestEnv(t)
	registerAndLogin(t, env, candidateRegistration("Mixed"))

	second := candidateRegistration("MIXED")
	second.Email = "MIXED@example.com"

	rec := env.do(http.MethodPost, "/api/v1/auth/register", second, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestRegisterInvalidEmailIsRejected(t *testing.T) {
	env := newTestEnv(t)

	for _, email := range []string{"", "not-an-email", "a@b", "a b@c.com", "a@b .com"} {
		body := candidateRegistration("x")
		body.Email = email

		rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("email %q: status = %d, want %d", email, rec.Code, http.StatusBadRequest)
			continue
		}
		if got := decodeError(t, rec).Error.Code; got != "validation_failed" {
			t.Errorf("email %q: error.code = %q, want validation_failed", email, got)
		}
	}
}

func TestRegisterWeakPasswordIsRejected(t *testing.T) {
	env := newTestEnv(t)

	for _, password := range []string{"", "short1", "alllettersonly", "12345678"} {
		body := candidateRegistration("weak")
		body.Password = password
		body.ConfirmPassword = password

		rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("password %q: status = %d, want %d", password, rec.Code, http.StatusBadRequest)
			continue
		}
		envelope := decodeError(t, rec)
		if envelope.Error.Code != "validation_failed" {
			t.Errorf("password %q: error.code = %q, want validation_failed", password, envelope.Error.Code)
		}
	}
}

func TestRegisterMismatchedConfirmPasswordIsRejected(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("mismatch")
	body.ConfirmPassword = "something else 1"

	rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := decodeError(t, rec).Error.Code; got != "validation_failed" {
		t.Errorf("error.code = %q, want validation_failed", got)
	}
}

func TestRegisterInvalidRoleIsRejected(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("admin")
	body.Role = "admin"

	rec := env.do(http.MethodPost, "/api/v1/auth/register", body, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := decodeError(t, rec).Error.Code; got != "validation_failed" {
		t.Errorf("error.code = %q, want validation_failed", got)
	}
}

func TestRegisterMissingFieldsAreRejected(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodPost, "/api/v1/auth/register", registerBody{}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := decodeError(t, rec).Error.Code; got != "validation_failed" {
		t.Errorf("error.code = %q, want validation_failed", got)
	}
}

// ---------------------------------------------------------------- login -----

func TestLoginWithCorrectCredentialsSucceeds(t *testing.T) {
	env := newTestEnv(t)
	registerAndLogin(t, env, candidateRegistration("login"))

	// Sign out first so this login creates a fresh session.
	logout := env.do(http.MethodPost, "/api/v1/auth/logout", nil, nil)
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", logout.Code, http.StatusNoContent)
	}

	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("login@example.com", "correct horse 9"), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	user := userField(t, rec)
	if user["email"] != "login@example.com" {
		t.Errorf("email = %v", user["email"])
	}
	if sessionCookies(rec) == nil || len(sessionCookies(rec)) == 0 {
		t.Error("login must set session cookies")
	}
}

func TestLoginWithUnknownEmailFails(t *testing.T) {
	env := newTestEnv(t)
	registerAndLogin(t, env, candidateRegistration("known"))

	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("ghost@example.com", "correct horse 9"), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "invalid_credentials" {
		t.Errorf("error.code = %q, want invalid_credentials", got)
	}
}

func TestLoginWithWrongPasswordFails(t *testing.T) {
	env := newTestEnv(t)
	registerAndLogin(t, env, candidateRegistration("wrongpw"))

	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("wrongpw@example.com", "not the password 1"), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "invalid_credentials" {
		t.Errorf("error.code = %q, want invalid_credentials", got)
	}
}

func TestLoginWithInvalidEmailFails(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodPost, "/api/v1/auth/login", loginBody("not-an-email", "correct horse 9"), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// ----------------------------------------------------------- /auth/me ------

func TestMeWithoutSessionIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, nil)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "unauthorized" {
		t.Errorf("error.code = %q, want unauthorized", got)
	}
}

func TestMeWithSessionReturnsAccount(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("me"))

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	user := userField(t, rec)
	if user["email"] != "me@example.com" {
		t.Errorf("email = %v", user["email"])
	}
	if _, leaked := user["password_hash"]; leaked {
		t.Error("password_hash must never be exposed")
	}
}

func TestMeWithGarbageCookieIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=not.a.valid.token",
	})

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestMeWithExpiredAccessTokenIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("expired"))

	// Mint an expired access token for a real session id.
	sid := sessionIDFromCookies(t, env, cookies)
	expired, _, err := env.tokens.Issue(auth.AccessTokenType, sid, 1001, store.RoleCandidate)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	// Force expiry by re-signing with a manager whose clock is in the past.
	past := auth.NewManager([]byte(testJWTSecret), -time.Minute, 24*time.Hour)
	expired, _, err = past.Issue(auth.AccessTokenType, sid, 1001, store.RoleCandidate)
	if err != nil {
		t.Fatalf("issue expired token: %v", err)
	}

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + expired,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := decodeError(t, rec).Error.Code; got != "token_expired" && got != "unauthorized" {
		t.Errorf("error.code = %q, want token_expired or unauthorized", got)
	}
}

func TestMeWithTamperedSignatureIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("tamper"))

	raw := cookieValue(cookies, auth.AccessTokenCookie)
	if raw == "" {
		t.Fatal("missing access cookie")
	}
	// Flip a character in the signature segment.
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token shape")
	}
	sig := []byte(parts[2])
	if sig[0] == 'A' {
		sig[0] = 'B'
	} else {
		sig[0] = 'A'
	}
	tampered := parts[0] + "." + parts[1] + "." + string(sig)

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + tampered,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestMeWithWrongTokenTypeIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("typed"))

	sid := sessionIDFromCookies(t, env, cookies)
	refresh, _, err := env.tokens.Issue(auth.RefreshTokenType, sid, 1001, store.RoleCandidate)
	if err != nil {
		t.Fatalf("issue refresh token: %v", err)
	}

	rec := env.do(http.MethodGet, "/api/v1/auth/me", nil, map[string]string{
		"Cookie": auth.AccessTokenCookie + "=" + refresh,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestMeWithRevokedSessionIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("revoked"))

	// Revoke the session server-side, exactly like logout does.
	sid := sessionIDFromCookies(t, env, cookies)
	if err := env.mem.DeleteSession(context.Background(), sid); err != nil {
		t.Fatalf("delete session: %v", err)
	}

	rec := authedGET(env, "/api/v1/auth/me", cookies)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d after session revocation", rec.Code, http.StatusUnauthorized)
	}
}

// ------------------------------------------------------------- logout ------

func TestLogoutInvalidatesSession(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("bye"))

	// The session works before logout.
	if rec := authedGET(env, "/api/v1/auth/me", cookies); rec.Code != http.StatusOK {
		t.Fatalf("pre-logout status = %d, want 200", rec.Code)
	}

	rec := env.do(http.MethodPost, "/api/v1/auth/logout", nil, withCookies(nil, cookies))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	// Clearing cookies must be signalled to the browser.
	cleared := 0
	for _, c := range sessionCookies(rec) {
		if c.MaxAge < 0 || c.Value == "" {
			cleared++
		}
	}
	if cleared == 0 {
		t.Error("logout must clear the session cookies")
	}

	// The old cookies must no longer authenticate.
	if rec := authedGET(env, "/api/v1/auth/me", cookies); rec.Code != http.StatusUnauthorized {
		t.Fatalf("post-logout status = %d, want 401", rec.Code)
	}
}

func TestLogoutIsIdempotent(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodPost, "/api/v1/auth/logout", nil, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestLogoutInvalidatesRefreshToken(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("rotate"))

	if rec := env.do(http.MethodPost, "/api/v1/auth/logout", nil, withCookies(nil, cookies)); rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", rec.Code)
	}

	rec := env.do(http.MethodPost, "/api/v1/auth/refresh", nil, withCookies(nil, cookies))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status = %d, want 401", rec.Code)
	}
}

// ------------------------------------------------------------- refresh -----

func TestRefreshRotatesSession(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("fresh"))

	rec := env.do(http.MethodPost, "/api/v1/auth/refresh", nil, withCookies(nil, cookies))
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	fresh := sessionCookies(rec)
	if len(fresh) == 0 {
		t.Fatal("refresh must set new session cookies")
	}
	if rec := authedGET(env, "/api/v1/auth/me", fresh); rec.Code != http.StatusOK {
		t.Fatalf("me with refreshed cookies status = %d, want 200", rec.Code)
	}
}

func TestRefreshWithoutCookieIsUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	rec := env.do(http.MethodPost, "/api/v1/auth/refresh", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// --------------------------------------------------- role authorisation ----

func TestCandidateCannotAccessRecruiterEndpoint(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("cand"))

	rec := authedGET(env, "/api/v1/recruiter/summary", cookies)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
	}
	if got := decodeError(t, rec).Error.Code; got != "forbidden" {
		t.Errorf("error.code = %q, want forbidden", got)
	}
}

func TestRecruiterCannotAccessCandidateEndpoint(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("rec")
	body.Role = store.RoleRecruiter
	cookies := registerAndLogin(t, env, body)

	rec := authedGET(env, "/api/v1/candidate/summary", cookies)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
	}
}

func TestCandidateCanAccessCandidateEndpoint(t *testing.T) {
	env := newTestEnv(t)
	cookies := registerAndLogin(t, env, candidateRegistration("candok"))

	rec := authedGET(env, "/api/v1/candidate/summary", cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := decodeBody(t, rec)
	if body["role"] != store.RoleCandidate {
		t.Errorf("role = %v, want candidate", body["role"])
	}
}

func TestRecruiterCanAccessRecruiterEndpoint(t *testing.T) {
	env := newTestEnv(t)
	body := candidateRegistration("recok")
	body.Role = store.RoleRecruiter
	cookies := registerAndLogin(t, env, body)

	rec := authedGET(env, "/api/v1/recruiter/summary", cookies)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestRoleEndpointsRequireAuthentication(t *testing.T) {
	env := newTestEnv(t)
	for _, target := range []string{"/api/v1/candidate/summary", "/api/v1/recruiter/summary"} {
		rec := env.do(http.MethodGet, target, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", target, rec.Code)
		}
	}
}

// ------------------------------------------------------------- helpers -----

func cookieValue(cs []*http.Cookie, name string) string {
	for _, c := range cs {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// sessionIDFromCookies decodes the session id the cookies were issued for.
func sessionIDFromCookies(t *testing.T, env *testEnv, cookies []*http.Cookie) string {
	t.Helper()
	raw := cookieValue(cookies, auth.AccessTokenCookie)
	if raw == "" {
		t.Fatal("missing access cookie")
	}
	claims, err := env.tokens.Parse(raw, auth.AccessTokenType)
	if err != nil {
		t.Fatalf("parse access cookie: %v", err)
	}
	return claims.SID
}

// compile-time assertion that MemStore satisfies the auth store interface.
var _ store.AuthStore = (*testutil.MemStore)(nil)
