package auth

import (
	"net/http"
	"time"
)

// Session cookie names and scopes.
const (
	// AccessTokenCookie carries the short-lived access JWT on every request.
	AccessTokenCookie = "to_access"
	// RefreshTokenCookie is scoped to the auth endpoints so it is only ever
	// sent to logout/refresh.
	RefreshTokenCookie = "to_refresh"
	// RefreshCookiePath limits where the refresh cookie is transmitted.
	RefreshCookiePath = "/api/v1/auth"
)

// SetSessionCookies installs both session cookies as HttpOnly + SameSite=Lax
// so they are invisible to JavaScript and are not sent on cross-site requests.
// The Secure attribute follows the configured cookie policy (on in production).
func SetSessionCookies(w http.ResponseWriter, secure bool, access, refresh string, accessExpiry, refreshExpiry time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessTokenCookie,
		Value:    access,
		Path:     "/",
		Expires:  accessExpiry,
		MaxAge:   int(time.Until(accessExpiry).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshTokenCookie,
		Value:    refresh,
		Path:     RefreshCookiePath,
		Expires:  refreshExpiry,
		MaxAge:   int(time.Until(refreshExpiry).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookies expires both session cookies. Each cookie is cleared
// with the same Path it was set with, otherwise the browser keeps it.
func ClearSessionCookies(w http.ResponseWriter, secure bool) {
	cookies := []struct {
		name string
		path string
	}{
		{AccessTokenCookie, "/"},
		{RefreshTokenCookie, RefreshCookiePath},
	}
	for _, c := range cookies {
		http.SetCookie(w, &http.Cookie{
			Name:     c.name,
			Value:    "",
			Path:     c.path,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0).UTC(),
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

// ReadCookie returns the value of the named cookie, or "" when absent.
func ReadCookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil || c == nil {
		return ""
	}
	return c.Value
}
