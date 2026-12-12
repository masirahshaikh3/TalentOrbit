package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashPasswordProducesVerifiablePHCString(t *testing.T) {
	plain := "correct horse 9"
	hash, err := HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("hash = %q, want argon2id PHC prefix", hash)
	}
	if strings.Contains(hash, plain) {
		t.Error("hash must not contain the plaintext password")
	}

	ok, err := VerifyPassword(hash, plain)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if !ok {
		t.Error("correct password must verify")
	}
}

func TestHashPasswordUsesUniqueSalts(t *testing.T) {
	plain := "correct horse 9"
	a, err := HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	b, err := HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if a == b {
		t.Error("two hashes of the same password must differ (random salt)")
	}
}

func TestVerifyPasswordRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("correct horse 9")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	ok, err := VerifyPassword(hash, "wrong horse 9")
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if ok {
		t.Error("wrong password must not verify")
	}
}

func TestVerifyPasswordRejectsMalformedHash(t *testing.T) {
	for _, bad := range []string{"", "plaintext", "$argon2id$v=19$m=65536,t=3,p=4$bad", "$bcrypt$abc"} {
		if _, err := VerifyPassword(bad, "correct horse 9"); err == nil {
			t.Errorf("hash %q: expected an error", bad)
		} else if !errors.Is(err, ErrInvalidHash) {
			t.Errorf("hash %q: error = %v, want ErrInvalidHash", bad, err)
		}
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	valid := []string{"correct horse 9", "12345678a", "aaaaaaa1"}
	for _, pw := range valid {
		if err := ValidatePasswordStrength(pw); err != nil {
			t.Errorf("%q: unexpected error %v", pw, err)
		}
	}

	invalid := []string{
		"",                        // empty
		"short1",                  // too short
		"alllettersx",             // no digit
		"12345678",                // no letter
		strings.Repeat("a1", 200), // too long
	}
	for _, pw := range invalid {
		if err := ValidatePasswordStrength(pw); err == nil {
			t.Errorf("%q: expected a policy error", pw)
		}
	}
}

func TestHashPasswordEnforcesPolicy(t *testing.T) {
	if _, err := HashPassword("weak"); !errors.Is(err, ErrWeakPassword) {
		t.Errorf("error = %v, want ErrWeakPassword", err)
	}
}
