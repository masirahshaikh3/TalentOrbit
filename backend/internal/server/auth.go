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

// authenticate resolves the access-token cookie into a principal.
func authenticate(r *http.Request, st store.AuthStore, tokens *auth.Manager) (auth.Principal, error) {
	raw := auth.ReadCookie(r, auth.AccessTokenCookie)
	if raw == "" {
		return auth.Principal{}, errNoSession
	}

	claims, err := tokens.Parse(raw, auth.AccessTokenType)
	if err != nil {
		return auth.Principal{}, err
	}

	session, err := st.GetSession(r.Context(), claims.SID)
	if err != nil {
		// The session row is the source of truth: a revoked or expired session
		// invalidates its access token immediately.
		return auth.Principal{}, errNoSession
	}

	user, err := st.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		return auth.Principal{}, errNoSession
	}
	if !user.IsActive {
		return auth.Principal{}, errInactiveUser
	}

	return auth.Principal{User: user, Session: session}, nil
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
