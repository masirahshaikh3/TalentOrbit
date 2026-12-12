package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	testSecret  = "unit-test-secret-key-that-is-long-enough-1234"
	testUserID  = int64(42)
	testSession = "a1b2c3d4e5f60718293a4b5c6d7e8f90"
	testRole    = "candidate"
)

func newTestManager() *Manager {
	return NewManager([]byte(testSecret), 15*time.Minute, 24*time.Hour)
}

func TestIssueAndParseAccessToken(t *testing.T) {
	m := newTestManager()

	token, expires, err := m.Issue(AccessTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if time.Until(expires) <= 0 {
		t.Error("expiry must be in the future")
	}

	claims, err := m.Parse(token, AccessTokenType)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if id, err := claims.UserID(); err != nil || id != testUserID {
		t.Errorf("UserID = %v, %v; want %d", id, err, testUserID)
	}
	if claims.SID != testSession {
		t.Errorf("SID = %q, want %q", claims.SID, testSession)
	}
	if claims.Role != testRole {
		t.Errorf("Role = %q, want %q", claims.Role, testRole)
	}
	if claims.Issuer != Issuer {
		t.Errorf("Issuer = %q, want %q", claims.Issuer, Issuer)
	}
}

func TestParseRejectsWrongTokenType(t *testing.T) {
	m := newTestManager()
	token, _, err := m.Issue(RefreshTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if _, err := m.Parse(token, AccessTokenType); !errors.Is(err, ErrWrongTokenType) {
		t.Errorf("error = %v, want ErrWrongTokenType", err)
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	m := NewManager([]byte(testSecret), -time.Minute, -time.Minute)
	token, _, err := m.Issue(AccessTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if _, err := m.Parse(token, AccessTokenType); err == nil {
		t.Fatal("expired token must not parse")
	}
}

func TestParseRejectsForeignSecret(t *testing.T) {
	m := newTestManager()
	other := NewManager([]byte("a-completely-different-secret-key-98765"), 15*time.Minute, 24*time.Hour)

	token, _, err := m.Issue(AccessTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if _, err := other.Parse(token, AccessTokenType); err == nil {
		t.Fatal("token signed with another secret must not parse")
	}
}

func TestParseRejectsTamperedToken(t *testing.T) {
	m := newTestManager()
	token, _, err := m.Issue(AccessTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token shape: %q", token)
	}

	// Tamper with the payload.
	tamperedPayload := parts[0] + "." + swapLastByte(parts[1]) + "." + parts[2]
	if _, err := m.Parse(tamperedPayload, AccessTokenType); err == nil {
		t.Error("tampered payload must not parse")
	}

	// Tamper with the signature.
	tamperedSig := parts[0] + "." + parts[1] + "." + swapLastByte(parts[2])
	if _, err := m.Parse(tamperedSig, AccessTokenType); err == nil {
		t.Error("tampered signature must not parse")
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	m := newTestManager()
	for _, raw := range []string{"", "not.a.jwt", "a.b", "$%^*"} {
		if _, err := m.Parse(raw, AccessTokenType); err == nil {
			t.Errorf("%q: expected an error", raw)
		}
	}
}

func TestParseRejectsAlgNone(t *testing.T) {
	m := newTestManager()
	// {"alg":"none"} header with a real payload — must be refused outright.
	unsigned := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0." +
		"eyJzdWIiOiI0MiIsInR5cCI6ImFjY2VzcyJ9."
	if _, err := m.Parse(unsigned, AccessTokenType); err == nil {
		t.Error("alg=none token must be rejected")
	}
}

func TestIssueRefreshTokenOutlivesAccessToken(t *testing.T) {
	m := newTestManager()

	_, accessExpiry, err := m.Issue(AccessTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue access: %v", err)
	}
	_, refreshExpiry, err := m.Issue(RefreshTokenType, testSession, testUserID, testRole)
	if err != nil {
		t.Fatalf("Issue refresh: %v", err)
	}

	if !refreshExpiry.After(accessExpiry) {
		t.Errorf("refresh expiry %v must be after access expiry %v", refreshExpiry, accessExpiry)
	}
}

func TestHashTokenIsDeterministicAndOpaque(t *testing.T) {
	a := HashToken("secret-refresh-token")
	b := HashToken("secret-refresh-token")
	c := HashToken("different-token")

	if a != b {
		t.Error("HashToken must be deterministic")
	}
	if a == c {
		t.Error("different tokens must hash differently")
	}
	if len(a) != 64 {
		t.Errorf("digest length = %d, want 64 hex chars", len(a))
	}
	if strings.Contains(a, "secret-refresh-token") {
		t.Error("digest must not contain the token")
	}
}

func TestNewSessionIDIsUnique(t *testing.T) {
	a, err := NewSessionID()
	if err != nil {
		t.Fatalf("NewSessionID: %v", err)
	}
	b, err := NewSessionID()
	if err != nil {
		t.Fatalf("NewSessionID: %v", err)
	}
	if a == b {
		t.Error("session ids must be unique")
	}
	if len(a) != 32 {
		t.Errorf("session id length = %d, want 32 hex chars", len(a))
	}
}

func swapLastByte(s string) string {
	b := []byte(s)
	if b[len(b)-1] == 'A' {
		b[len(b)-1] = 'B'
	} else {
		b[len(b)-1] = 'A'
	}
	return string(b)
}
