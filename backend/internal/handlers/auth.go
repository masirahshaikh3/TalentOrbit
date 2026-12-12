package handlers

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// Field limits shared with the frontend validation messages.
const (
	minFullNameLength = 2
	maxFullNameLength = 120
	maxEmailLength    = 320
	maxUserAgentLen   = 255
)

// emailPattern mirrors the frontend's email validation.
var emailPattern = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

// Auth serves the authentication endpoints.
type Auth struct {
	store        store.AuthStore
	tokens       *auth.Manager
	cookieSecure bool
	logger       *slog.Logger
}

// NewAuth constructs the auth handler.
func NewAuth(st store.AuthStore, tokens *auth.Manager, cookieSecure bool, logger *slog.Logger) *Auth {
	if logger == nil {
		logger = slog.Default()
	}
	return &Auth{store: st, tokens: tokens, cookieSecure: cookieSecure, logger: logger}
}

type registerRequest struct {
	FullName        string `json:"full_name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Role            string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// authResponse is returned by register, login and refresh.
type authResponse struct {
	User      store.UserView `json:"user"`
	ExpiresIn int64          `json:"expires_in"` // access-token lifetime in seconds
}

// Register creates an account and starts an authenticated session.
func (a *Auth) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if fieldErrors := validateRegister(req); len(fieldErrors) > 0 {
		httpx.ErrorWithDetails(w, http.StatusBadRequest, "validation_failed",
			"the submitted registration data is invalid", httpx.RequestID(r.Context()), fieldErrors)
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		a.logger.Error("password hashing failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error", "could not process the password")
		return
	}

	user, err := a.store.CreateUser(r.Context(), store.CreateUserParams{
		Role:         req.Role,
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: hash,
	})
	if err != nil {
		if errors.Is(err, store.ErrDuplicateEmail) {
			httpx.ErrorFromRequest(w, r, http.StatusConflict, "email_taken",
				"an account with this email address already exists")
			return
		}
		a.logger.Error("create user failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not create the account")
		return
	}

	if err := a.startSession(w, r, user); err != nil {
		a.logger.Error("create session failed after registration",
			slog.Int64("user_id", user.ID), slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"account created but the session could not be started; please sign in")
		return
	}

	httpx.JSON(w, http.StatusCreated, authResponse{
		User:      user.View(),
		ExpiresIn: int64(a.tokens.AccessTTL().Seconds()),
	})
}

// Login verifies credentials and starts an authenticated session.
// Unknown emails and wrong passwords return the same error so the response
// cannot be used to enumerate registered addresses.
func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Email == "" || !emailPattern.MatchString(req.Email) {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
			"the email or password is incorrect")
		return
	}
	if req.Password == "" || len(req.Password) > auth.PasswordMaxLength {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
			"the email or password is incorrect")
		return
	}

	user, passwordHash, err := a.store.GetUserCredentialsByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
				"the email or password is incorrect")
			return
		}
		a.logger.Error("lookup user failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not sign you in")
		return
	}

	match, err := auth.VerifyPassword(passwordHash, req.Password)
	if err != nil {
		// A malformed stored hash means the credentials cannot be verified;
		// treat it exactly like a wrong password rather than leaking details.
		a.logger.Error("password verification failed",
			slog.Int64("user_id", user.ID), slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
			"the email or password is incorrect")
		return
	}
	if !match {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
			"the email or password is incorrect")
		return
	}

	if !user.IsActive {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "invalid_credentials",
			"the email or password is incorrect")
		return
	}

	if err := a.store.TouchLastLogin(r.Context(), user.ID); err != nil {
		a.logger.Warn("could not record last login",
			slog.Int64("user_id", user.ID), slog.String("error", err.Error()))
	}

	if err := a.startSession(w, r, user); err != nil {
		a.logger.Error("create session failed",
			slog.Int64("user_id", user.ID), slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not start a session")
		return
	}

	httpx.JSON(w, http.StatusOK, authResponse{
		User:      user.View(),
		ExpiresIn: int64(a.tokens.AccessTTL().Seconds()),
	})
}

// Logout revokes the current session and clears the session cookies.
// It is idempotent: logging out without a session still returns 204.
func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if sid := a.sessionIDFromRequest(r); sid != "" {
		if err := a.store.DeleteSession(r.Context(), sid); err != nil {
			a.logger.Warn("could not delete session",
				slog.String("session_id", sid), slog.String("error", err.Error()))
		}
	}
	auth.ClearSessionCookies(w, a.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

// Refresh rotates the refresh token and issues a new access token.
func (a *Auth) Refresh(w http.ResponseWriter, r *http.Request) {
	raw := auth.ReadCookie(r, auth.RefreshTokenCookie)
	if raw == "" {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "session_expired", "no active session")
		return
	}

	claims, err := a.tokens.Parse(raw, auth.RefreshTokenType)
	if err != nil {
		auth.ClearSessionCookies(w, a.cookieSecure)
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "session_expired", "the session is no longer valid")
		return
	}
	sid := claims.SID

	session, err := a.store.GetSession(r.Context(), sid)
	if err != nil {
		auth.ClearSessionCookies(w, a.cookieSecure)
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "session_expired", "the session is no longer valid")
		return
	}

	// Token-reuse detection: a refresh token that no longer matches the stored
	// digest has been replayed or leaked, so the whole session is revoked.
	if subtleConstantTimeEqual(session.RefreshTokenHash, auth.HashToken(raw)) != 1 {
		if err := a.store.DeleteSession(r.Context(), sid); err != nil {
			a.logger.Warn("could not revoke suspect session",
				slog.String("session_id", sid), slog.String("error", err.Error()))
		}
		auth.ClearSessionCookies(w, a.cookieSecure)
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "session_expired", "the session is no longer valid")
		return
	}

	user, err := a.store.GetUserByID(r.Context(), session.UserID)
	if err != nil || !user.IsActive {
		auth.ClearSessionCookies(w, a.cookieSecure)
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "session_expired", "the session is no longer valid")
		return
	}

	access, accessExpiry, err := a.tokens.Issue(auth.AccessTokenType, sid, user.ID, user.Role)
	if err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error", "could not refresh the session")
		return
	}
	refresh, refreshExpiry, err := a.tokens.Issue(auth.RefreshTokenType, sid, user.ID, user.Role)
	if err != nil {
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error", "could not refresh the session")
		return
	}

	if err := a.store.UpdateSessionRefresh(r.Context(), sid, auth.HashToken(refresh), refreshExpiry); err != nil {
		a.logger.Error("could not rotate refresh token",
			slog.String("session_id", sid), slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error", "could not refresh the session")
		return
	}

	auth.SetSessionCookies(w, a.cookieSecure, access, refresh, accessExpiry, refreshExpiry)
	httpx.JSON(w, http.StatusOK, authResponse{
		User:      user.View(),
		ExpiresIn: int64(a.tokens.AccessTTL().Seconds()),
	})
}

// Me returns the authenticated account behind the current session cookie.
func (a *Auth) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user": principal.User.View(),
	})
}

// AccountSummary returns the caller's own account data. It is mounted on the
// role-scoped routes, so reaching it already proves role authorisation.
func (a *Auth) AccountSummary(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpx.ErrorFromRequest(w, r, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	active, err := a.store.CountActiveSessions(r.Context(), principal.User.ID)
	if err != nil {
		a.logger.Error("count active sessions failed", slog.String("error", err.Error()))
		httpx.ErrorFromRequest(w, r, http.StatusInternalServerError, "internal_error",
			"could not load the account summary")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"user":            principal.User.View(),
		"role":            principal.User.Role,
		"active_sessions": active,
		"session_expires": principal.Session.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// startSession issues both tokens, records the session and sets the cookies.
func (a *Auth) startSession(w http.ResponseWriter, r *http.Request, user store.User) error {
	sid, err := auth.NewSessionID()
	if err != nil {
		return err
	}

	refresh, refreshExpiry, err := a.tokens.Issue(auth.RefreshTokenType, sid, user.ID, user.Role)
	if err != nil {
		return err
	}
	access, accessExpiry, err := a.tokens.Issue(auth.AccessTokenType, sid, user.ID, user.Role)
	if err != nil {
		return err
	}

	session := store.Session{
		ID:               sid,
		UserID:           user.ID,
		RefreshTokenHash: auth.HashToken(refresh),
		ExpiresAt:        refreshExpiry,
		UserAgent:        truncate(r.UserAgent(), maxUserAgentLen),
	}
	if err := a.store.CreateSession(r.Context(), session); err != nil {
		return err
	}

	auth.SetSessionCookies(w, a.cookieSecure, access, refresh, accessExpiry, refreshExpiry)
	return nil
}

// sessionIDFromRequest extracts the session id from whichever session cookie
// is present, preferring the refresh cookie.
func (a *Auth) sessionIDFromRequest(r *http.Request) string {
	if raw := auth.ReadCookie(r, auth.RefreshTokenCookie); raw != "" {
		if claims, err := a.tokens.Parse(raw, auth.RefreshTokenType); err == nil {
			return claims.SID
		}
	}
	if raw := auth.ReadCookie(r, auth.AccessTokenCookie); raw != "" {
		if claims, err := a.tokens.Parse(raw, auth.AccessTokenType); err == nil {
			return claims.SID
		}
	}
	return ""
}

func validateRegister(req registerRequest) map[string]string {
	fieldErrors := map[string]string{}

	switch {
	case req.FullName == "":
		fieldErrors["full_name"] = "Full name is required."
	case len(req.FullName) < minFullNameLength:
		fieldErrors["full_name"] = "Name must be at least 2 characters."
	case len(req.FullName) > maxFullNameLength:
		fieldErrors["full_name"] = "Name must be at most 120 characters."
	}

	switch {
	case req.Email == "":
		fieldErrors["email"] = "Email is required."
	case len(req.Email) > maxEmailLength:
		fieldErrors["email"] = "Email must be at most 320 characters."
	case !emailPattern.MatchString(req.Email):
		fieldErrors["email"] = "Enter a valid email address."
	}

	switch {
	case req.Password == "":
		fieldErrors["password"] = "Password is required."
	case errors.Is(auth.ValidatePasswordStrength(req.Password), auth.ErrPasswordTooLong):
		fieldErrors["password"] = "Password must be at most 200 characters."
	case auth.ValidatePasswordStrength(req.Password) != nil:
		fieldErrors["password"] = "Use at least 8 characters with one letter and one digit."
	}

	switch {
	case req.ConfirmPassword == "":
		fieldErrors["confirm_password"] = "Confirm your password."
	case req.ConfirmPassword != req.Password:
		fieldErrors["confirm_password"] = "Passwords do not match."
	}

	if !store.ValidRole(req.Role) {
		fieldErrors["role"] = "Choose either a candidate or recruiter account."
	}

	return fieldErrors
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// subtleConstantTimeEqual compares two digests without timing bias.
func subtleConstantTimeEqual(a, b string) int {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b))
}
