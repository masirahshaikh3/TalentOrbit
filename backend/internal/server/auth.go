package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/golang-jwt/jwt/v5"

	"talentorbit/backend/internal/auth"
	"talentorbit/backend/internal/httpx"
	"talentorbit/backend/internal/store"
)

// Reasons a request can fail authentication. They are mapped to response
// codes without leaking whether an account exists.
var (
	errNoSession    = errors.New("server: no session cookie")
	errInactiveUser = errors.New("server: account is disabled")
	errExpiredToken = jwt.ErrTokenExpired
)

// Stable reasons attached to authentication failures. They are written to the
// logs — together with the request id — so a production 401 can be attributed
// to an exact cause; they are never returned to the client.
const (
	reasonMissingCookie   = "missing_access_cookie"
	reasonInvalidToken    = "invalid_access_token"
	reasonExpiredToken    = "expired_access_token"
	reasonSessionNotFound = "session_not_found"
	reasonSessionLookup   = "session_lookup_error"
	reasonUserNotFound    = "user_not_found"
	reasonUserLookup      = "user_lookup_error"
	reasonUserInactive    = "user_inactive"
	reasonUnknown         = "unknown"
)

// authFailure records why authentication failed. It wraps the sentinel error
// the response mapping already understands (preserved through Unwrap) and
// adds a log-safe reason plus an optional pre-classified cause.
type authFailure struct {
	reason string
	// cause is a short label derived from sentinel errors only — never raw
	// token, cookie or claim material.
	cause string
	err   error
}

func (f *authFailure) Error() string { return f.err.Error() }
func (f *authFailure) Unwrap() error { return f.err }

// failAuth wraps err with the reason (and optional cause) to log.
func failAuth(reason, cause string, err error) error {
	return &authFailure{reason: reason, cause: cause, err: err}
}

// authenticate resolves the access-token cookie into a principal.
//
// Failures are returned as an *authFailure so Protect can log a structured
// reason; the wrapped sentinel errors keep the response mapping — and
// therefore the API contract — exactly as before.
func authenticate(r *http.Request, st store.AuthStore, tokens *auth.Manager) (auth.Principal, error) {
	raw := auth.ReadCookie(r, auth.AccessTokenCookie)
	if raw == "" {
		return auth.Principal{}, failAuth(reasonMissingCookie, "", errNoSession)
	}

	claims, err := tokens.Parse(raw, auth.AccessTokenType)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return auth.Principal{}, failAuth(reasonExpiredToken, "", err)
		}
		return auth.Principal{}, failAuth(reasonInvalidToken, tokenFailureCause(err), err)
	}

	session, err := st.GetSession(r.Context(), claims.SID)
	if err != nil {
		// The session row is the source of truth: a revoked or expired session
		// invalidates its access token immediately. A lookup that failed for
		// any other reason (an outage, say) is kept distinguishable from a
		// genuinely missing row so logs can tell them apart.
		if errors.Is(err, store.ErrNotFound) {
			return auth.Principal{}, failAuth(reasonSessionNotFound, "", errNoSession)
		}
		return auth.Principal{}, failAuth(reasonSessionLookup, "database_error", err)
	}

	user, err := st.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return auth.Principal{}, failAuth(reasonUserNotFound, "", errNoSession)
		}
		return auth.Principal{}, failAuth(reasonUserLookup, "database_error", err)
	}
	if !user.IsActive {
		return auth.Principal{}, failAuth(reasonUserInactive, "", errInactiveUser)
	}

	return auth.Principal{User: user, Session: session}, nil
}

// tokenFailureCause maps a JWT validation failure onto a short, safe label.
// Only sentinel comparisons are used, so no token bytes can reach the logs.
// The distinction matters in production: `bad_signature` means the cookie was
// not minted by the current JWT_SECRET, while `wrong_token_type` means a
// refresh token was presented where an access token belongs.
func tokenFailureCause(err error) string {
	switch {
	case errors.Is(err, auth.ErrWrongTokenType):
		return "wrong_token_type"
	case errors.Is(err, auth.ErrInvalidSubject):
		return "invalid_subject"
	case errors.Is(err, jwt.ErrTokenMalformed):
		return "malformed"
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return "bad_signature"
	case errors.Is(err, jwt.ErrTokenNotValidYet):
		return "not_valid_yet"
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return "invalid_issuer"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "invalid_audience"
	default:
		return "invalid_claims"
	}
}

// logAuthFailure records why Protect rejected a request so production 401s
// can be diagnosed from logs alone. It logs the stable reason, the request id
// and a pre-classified cause — never the cookie, the token, its claims or any
// other credential.
//
// Levels: an expired access token is normal lifecycle (Info), everything else
// is a fault worth attention (Warn). A missing cookie is logged at Info too:
// it is the signature of a browser that refused to store or send a
// cross-site cookie, which is otherwise invisible — the request log would only
// show a bare 401 and no reason.
func logAuthFailure(logger *slog.Logger, r *http.Request, id string, err error) {
	if logger == nil {
		return
	}

	var failure *authFailure
	if !errors.As(err, &failure) || failure == nil || failure.reason == "" {
		failure = &authFailure{reason: reasonUnknown, cause: "", err: err}
	}

	level := slog.LevelWarn
	switch failure.reason {
	case reasonMissingCookie, reasonExpiredToken:
		level = slog.LevelInfo
	}

	attrs := []slog.Attr{
		slog.String("reason", failure.reason),
		slog.String("request_id", id),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	}
	if failure.cause != "" {
		attrs = append(attrs, slog.String("cause", failure.cause))
	}
	logger.LogAttrs(r.Context(), level, "authentication failed", attrs...)
}

// Protect returns middleware that requires a valid session and, when roles
// are supplied, that the authenticated account holds one of them.
//
//	GET /api/v1/auth/me              → Protect()
//	GET /api/v1/candidate/summary    → Protect(store.RoleCandidate)
func Protect(st store.AuthStore, tokens *auth.Manager, logger *slog.Logger, roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := httpx.RequestID(r.Context())

			principal, err := authenticate(r, st, tokens)
			if err != nil {
				// Structured diagnostics: the exact reason (missing cookie,
				// bad signature, expired token, missing session, inactive
				// account …) with the request id, so a production 401 can be
				// attributed without ever logging credentials.
				logAuthFailure(logger, r, id, err)
				if errors.Is(err, errExpiredToken) {
					// Tell the client the token expired so it can attempt a
					// silent refresh instead of being logged out.
					writeError(w, http.StatusUnauthorized, "token_expired",
						"the access token has expired", id)
					return
				}
				writeError(w, http.StatusUnauthorized, "unauthorized",
					"a valid session is required", id)
				return
			}

			if len(roles) > 0 && !contains(roles, principal.User.Role) {
				if logger != nil {
					logger.Warn("role check failed",
						slog.Int64("user_id", principal.User.ID),
						slog.String("role", principal.User.Role),
						slog.Any("required", roles),
						slog.String("path", r.URL.Path),
					)
				}
				writeError(w, http.StatusForbidden, "forbidden",
					"your account type cannot access this resource", id)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
		})
	}
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
