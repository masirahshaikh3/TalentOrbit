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

// SameSiteMode returns the SameSite attribute used for every session cookie.
//
// Secure (production) cookies are issued as `SameSite=None; Secure` so that a
// frontend hosted on a different origin — for example
// https://talentorbit-frontend.onrender.com calling
// https://talentorbit-api-new.onrender.com — still attaches them to every
// fetch/XHR request. With SameSite=Lax the browser only sends the cookie on
// top-level navigations, so an authenticated cross-origin GET /auth/me would
// arrive cookie-less and be rejected with 401 even though login succeeded.
//
// Non-secure (local development) cookies keep SameSite=Lax: localhost:5173 →
// localhost:8080 is same-site, and browsers reject `SameSite=None` unless the
// cookie is also Secure, which plain http:// cannot reliably provide.
func SameSiteMode(secure bool) http.SameSite {
	if secure {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

// SetSessionCookies installs both session cookies as HttpOnly with the
// configured SameSite policy, so they are invisible to JavaScript and follow
// the cross-origin rules above. The Secure attribute follows the configured
// cookie policy (on in production). Names, paths and expiries are unchanged.
func SetSessionCookies(w http.ResponseWriter, secure bool, access, refresh string, accessExpiry, refreshExpiry time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessTokenCookie,
		Value:    access,
		Path:     "/",
		Expires:  accessExpiry,
		MaxAge:   int(time.Until(accessExpiry).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: SameSiteMode(secure),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshTokenCookie,
		Value:    refresh,
		Path:     RefreshCookiePath,
		Expires:  refreshExpiry,
		MaxAge:   int(time.Until(refreshExpiry).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: SameSiteMode(secure),
	})
}

// ClearSessionCookies expires both session cookies. Each cookie is cleared
// with the same Path it was set with, otherwise the browser keeps it, and with
// the SameSite policy it was set with, so the replacement is accepted by the
// browser under the same cross-origin rules.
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
			SameSite: SameSiteMode(secure),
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
