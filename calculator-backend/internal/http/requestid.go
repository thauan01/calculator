package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// RequestIDHeader carries the request correlation id in both directions.
const RequestIDHeader = "X-Request-ID"

const (
	maxRequestIDLength = 64
	generatedIDBytes   = 16
)

type requestIDKey struct{}

// RequestIDFromContext returns the id set by NewRequestID, or "" outside that middleware.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// NewRequestID keeps a well-formed incoming X-Request-ID or generates a new one,
// stores it in the request context and always returns it in the response header.
// Incoming ids are restricted to a short, safe alphabet so a client cannot
// inject line breaks or forged fields into the logs.
func NewRequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(RequestIDHeader)
			if !validRequestID(id) {
				id = generateRequestID()
			}
			w.Header().Set(RequestIDHeader, id)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
		})
	}
}

func validRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		if !safeIDByte(id[i]) {
			return false
		}
	}
	return true
}

func safeIDByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return c == '-' || c == '_' || c == '.'
}

// generateRequestID returns 32 hex characters; crypto/rand.Read never fails.
func generateRequestID() string {
	buf := make([]byte, generatedIDBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
