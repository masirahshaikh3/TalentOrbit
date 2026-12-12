package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Token types distinguish access tokens from refresh tokens so a refresh
// token can never be replayed as an access token (or vice versa).
const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

// Issuer identifies tokens minted by this service.
const Issuer = "talentorbit"

// Errors returned when parsing tokens.
var (
	ErrWrongTokenType = errors.New("auth: token has the wrong type")
	ErrInvalidSubject = errors.New("auth: token subject is not a valid user id")
)

// Claims carried by every TalentOrbit token.
type Claims struct {
	Role      string `json:"role,omitempty"`
	SID       string `json:"sid,omitempty"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

// UserID parses the subject claim back into a user id.
func (c *Claims) UserID() (int64, error) {
	return strconv.ParseInt(c.Subject, 10, 64)
}

// Manager issues and validates HS256 JWTs.
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration

	// Now is swappable so tests can mint expired tokens deterministically.
	Now func() time.Time
}

// NewManager builds a token manager with the given secret and lifetimes.
func NewManager(secret []byte, accessTTL, refreshTTL time.Duration) *Manager {
	return &Manager{
		secret:     append([]byte(nil), secret...),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		Now:        time.Now,
	}
}

// AccessTTL reports the configured access-token lifetime.
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

// Issue mints a signed token of the requested type. It returns the token and
// its expiry time so callers can set matching cookies.
func (m *Manager) Issue(tokenType, sid string, userID int64, role string) (string, time.Time, error) {
	now := m.Now().UTC()
	ttl := m.accessTTL
	if tokenType == RefreshTokenType {
		ttl = m.refreshTTL
	}
	expires := now.Add(ttl)

	claims := Claims{
		Role:      role,
		SID:       sid,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
			ID:        sid,
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expires, nil
}

// Parse validates a token's signature, issuer, expiry and type.
func (m *Manager) Parse(tokenString, wantType string) (*Claims, error) {
	claims := &Claims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	token, err := parser.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("auth: invalid token")
	}
	if claims.TokenType != wantType {
		return nil, ErrWrongTokenType
	}
	if _, err := claims.UserID(); err != nil {
		return nil, ErrInvalidSubject
	}
	return claims, nil
}
