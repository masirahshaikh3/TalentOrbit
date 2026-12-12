package httpx

import (
	"context"
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "request_id"

// WithRequestID stores the request id on the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID returns the request id stored on the context ("" if absent).
func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// ErrorFromRequest writes a structured error using the request id from the
// request context, so every handler produces traceable error envelopes.
func ErrorFromRequest(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	Error(w, status, code, message, RequestID(r.Context()))
}
