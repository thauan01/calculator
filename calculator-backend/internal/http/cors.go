package httpapi

import (
	"net/http"
	"strings"
)

const (
	corsWildcard     = "*"
	corsAllowMethods = "GET, POST, OPTIONS"
	corsAllowHeaders = "Content-Type, X-Request-ID"
)

type corsConfig struct {
	allowAll bool
	origins  map[string]struct{}
}

// CORSOption customizes NewCORS.
type CORSOption func(*corsConfig)

// WithAllowedOrigins sets the origins allowed to call the API cross-origin.
// "*" allows any origin; with no (non-blank) origins, cross-origin requests get no CORS headers.
func WithAllowedOrigins(origins ...string) CORSOption {
	return func(c *corsConfig) {
		for _, origin := range origins {
			origin = strings.TrimSpace(origin)
			switch origin {
			case "":
			case corsWildcard:
				c.allowAll = true
			default:
				c.origins[origin] = struct{}{}
			}
		}
	}
}

func (c *corsConfig) allows(origin string) bool {
	if origin == "" {
		return false
	}
	if c.allowAll {
		return true
	}
	_, ok := c.origins[origin]
	return ok
}

// NewCORS adds CORS headers for allowed origins and answers preflight requests
// with 204 so they never reach the router (which would reply 405 to OPTIONS).
func NewCORS(opts ...CORSOption) Middleware {
	cfg := corsConfig{origins: map[string]struct{}{}}
	for _, opt := range opts {
		opt(&cfg)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The response depends on Origin, so caches must key on it.
			w.Header().Add("Vary", "Origin")

			origin := r.Header.Get("Origin")
			if !cfg.allows(origin) {
				next.ServeHTTP(w, r)
				return
			}

			if cfg.allowAll {
				w.Header().Set("Access-Control-Allow-Origin", corsWildcard)
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}

			if isPreflight(r) {
				w.Header().Set("Access-Control-Allow-Methods", corsAllowMethods)
				w.Header().Set("Access-Control-Allow-Headers", corsAllowHeaders)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isPreflight(r *http.Request) bool {
	return r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
}
