// Package auth implements the authentication primitives: Argon2id password
// hashing, HS256 JSON Web Tokens and session cookie handling.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters follow RFC 9106's second recommended option:
// m = 64 MiB, t = 3 iterations, p = 4 lanes, with a 16-byte salt and a
// 32-byte derived key.
const (
	argonTime    uint32 = 3
	argonMemory  uint32 = 64 * 1024 // KiB
	argonThreads uint8  = 4
	argonSaltLen        = 16
	argonKeyLen         = 32
)

// Password policy. Kept in sync with the frontend validation messages.
const (
	PasswordMinLength = 8
	PasswordMaxLength = 200
)

// Errors returned by the password helpers.
var (
	ErrInvalidHash     = errors.New("auth: malformed password hash")
	ErrWeakPassword    = errors.New("auth: password does not meet the complexity policy")
	ErrPasswordTooLong = errors.New("auth: password is too long")
)

// HashPassword derives an Argon2id hash and encodes it in the standard PHC
// string format:
//
//	$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
//
// Plaintext passwords are never stored or logged; only this derived hash is.
func HashPassword(plain string) (string, error) {
	if err := ValidatePasswordStrength(plain); err != nil {
		return "", err
	}

	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: generating salt: %w", err)
	}

	key := argon2.IDKey([]byte(plain), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword reports whether plain matches the encoded Argon2id hash.
// The comparison is constant-time to avoid leaking hash bytes.
func VerifyPassword(encoded, plain string) (bool, error) {
	salt, key, params, err := decodeHash(encoded)
	if err != nil {
		return false, err
	}
	if len(plain) > PasswordMaxLength {
		return false, ErrPasswordTooLong
	}

	candidate := argon2.IDKey([]byte(plain), salt, params.time, params.memory, params.threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(candidate, key) == 1, nil
}

// ValidatePasswordStrength enforces the shared password policy:
// at least 8 characters containing at least one letter and one digit.
func ValidatePasswordStrength(plain string) error {
	if len(plain) < PasswordMinLength {
		return ErrWeakPassword
	}
	if len(plain) > PasswordMaxLength {
		return ErrPasswordTooLong
	}

	var hasLetter, hasDigit bool
	for _, r := range plain {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
		if hasLetter && hasDigit {
			return nil
		}
	}
	return ErrWeakPassword
}

type argonParams struct {
	memory  uint32
	time    uint32
	threads uint8
}

func decodeHash(encoded string) (salt, key []byte, params argonParams, err error) {
	// $argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return nil, nil, argonParams{}, ErrInvalidHash
	}
	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return nil, nil, argonParams{}, ErrInvalidHash
	}

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d",
		&params.memory, &params.time, &params.threads); err != nil {
		return nil, nil, argonParams{}, ErrInvalidHash
	}
	if params.memory == 0 || params.time == 0 || params.threads == 0 {
		return nil, nil, argonParams{}, ErrInvalidHash
	}

	if salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil || len(salt) == 0 {
		return nil, nil, argonParams{}, ErrInvalidHash
	}
	if key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil || len(key) == 0 {
		return nil, nil, argonParams{}, ErrInvalidHash
	}
	return salt, key, params, nil
}
