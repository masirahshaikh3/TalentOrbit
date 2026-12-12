package auth

import (
	"context"

	"talentorbit/backend/internal/store"
)

// Principal is the authenticated identity resolved from the session cookie.
type Principal struct {
	User    store.User
	Session store.Session
}

type principalKey struct{}

// WithPrincipal stores the authenticated principal on the request context.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext returns the authenticated principal, if any.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
