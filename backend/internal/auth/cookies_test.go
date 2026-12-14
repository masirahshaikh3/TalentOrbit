package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSameSiteModeFollowsCookiePolicy(t *testing.T) {
	cases := []struct {
		name   string
		secure bool
		want   http.SameSite
	}{
		// Production (Secure) cookies are cross-origin capable, which is what
		// a separately hosted frontend needs to authenticate its fetch calls.
		{"production", true, http.SameSiteNoneMode},
		// Local development stays Lax: localhost is same-site and browsers
		// reject SameSite=None without the Secure attribute.
		{"development", false, http.SameSiteLaxMode},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SameSiteMode(tc.secure); got != tc.want {
				t.Errorf("SameSiteMode(%v) = %v, want %v", tc.secure, got, tc.want)
			}
		})
	}
}

// cookiesFrom renders a cookie-setting call and returns the parsed cookies by
// name, exactly as a browser would see the Set-Cookie headers.
func cookiesFrom(t *testing.T, set func(w http.ResponseWriter)) map[string]*http.Cookie {
	t.Helper()

	rec := httptest.NewRecorder()
	set(rec)

	byName := map[string]*http.Cookie{}
	for _, c := range rec.Result().Cookies() {
		byName[c.Name] = c
	}
	return byName
}

func TestSetSessionCookiesCrossOriginPolicy(t *testing.T) {
	accessExpiry := time.Now().Add(15 * time.Minute).UTC().Truncate(time.Second)
	refreshExpiry := time.Now().Add(168 * time.Hour).UTC().Truncate(time.Second)

	cases := []struct {
		name   string
		secure bool
		want   http.SameSite
	}{
		{"production", true, http.SameSiteNoneMode},
		{"development", false, http.SameSiteLaxMode},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			byName := cookiesFrom(t, func(w http.ResponseWriter) {
				SetSessionCookies(w, tc.secure, "access-token", "refresh-token", accessExpiry, refreshExpiry)
			})

			want := map[string]struct {
				path  string
				value string
			}{
				AccessTokenCookie:  {path: "/", value: "access-token"},
				RefreshTokenCookie: {path: RefreshCookiePath, value: "refresh-token"},
			}
			if len(byName) != len(want) {
				t.Fatalf("got %d cookies, want %d", len(byName), len(want))
			}

			for name, expect := range want {
				c, ok := byName[name]
				if !ok {
					t.Fatalf("missing %s cookie", name)
				}
				if c.SameSite != tc.want {
					t.Errorf("%s SameSite = %v, want %v", name, c.SameSite, tc.want)
				}
				if c.Secure != tc.secure {
					t.Errorf("%s Secure = %v, want %v", name, c.Secure, tc.secure)
				}
				if !c.HttpOnly {
					t.Errorf("%s must be HttpOnly", name)
				}
				if c.Path != expect.path {
					t.Errorf("%s Path = %q, want %q", name, c.Path, expect.path)
				}
				if c.Value != expect.value {
					t.Errorf("%s Value = %q, want %q", name, c.Value, expect.value)
				}
				if c.MaxAge <= 0 {
					t.Errorf("%s MaxAge = %d, want a positive lifetime", name, c.MaxAge)
				}
			}

			// Expiry times must be preserved, not recomputed.
			if !byName[AccessTokenCookie].Expires.Equal(accessExpiry) {
				t.Errorf("access Expires = %v, want %v", byName[AccessTokenCookie].Expires, accessExpiry)
			}
			if !byName[RefreshTokenCookie].Expires.Equal(refreshExpiry) {
				t.Errorf("refresh Expires = %v, want %v", byName[RefreshTokenCookie].Expires, refreshExpiry)
			}
		})
	}
}

func TestClearSessionCookiesUsesSamePolicy(t *testing.T) {
	cases := []struct {
		name   string
		secure bool
		want   http.SameSite
	}{
		{"production", true, http.SameSiteNoneMode},
		{"development", false, http.SameSiteLaxMode},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			byName := cookiesFrom(t, func(w http.ResponseWriter) {
				ClearSessionCookies(w, tc.secure)
			})

			want := map[string]string{
				AccessTokenCookie:  "/",
				RefreshTokenCookie: RefreshCookiePath,
			}
			if len(byName) != len(want) {
				t.Fatalf("got %d cookies, want %d", len(byName), len(want))
			}
			for name, path := range want {
				c, ok := byName[name]
				if !ok {
					t.Fatalf("missing %s cookie", name)
				}
				if c.MaxAge >= 0 || c.Value != "" {
					t.Errorf("%s must be expired (MaxAge = %d, Value = %q)", name, c.MaxAge, c.Value)
				}
				if c.SameSite != tc.want {
					t.Errorf("cleared %s SameSite = %v, want %v", name, c.SameSite, tc.want)
				}
				if c.Secure != tc.secure {
					t.Errorf("cleared %s Secure = %v, want %v", name, c.Secure, tc.secure)
				}
				if !c.HttpOnly {
					t.Errorf("cleared %s must stay HttpOnly", name)
				}
				if c.Path != path {
					t.Errorf("cleared %s Path = %q, want %q", name, c.Path, path)
				}
			}
		})
	}
}
