package httpapi

import (
	"net/http"
	"runtime/debug"
)

// PanicHandler is notified when a handler panics, before the 500 is written.
// It receives the recovered value and the stack trace of the panicking goroutine.
type PanicHandler func(r *http.Request, recovered any, stack []byte)

type recoverConfig struct {
	onPanic PanicHandler
}

// RecoverOption customizes NewRecover.
type RecoverOption func(*recoverConfig)

// WithPanicHandler registers the extension point used to log recovered panics;
// a nil handler is ignored.
func WithPanicHandler(h PanicHandler) RecoverOption {
	return func(c *recoverConfig) {
		if h != nil {
			c.onPanic = h
		}
	}
}

// NewRecover turns a panic in the wrapped handler into a generic JSON 500.
// The panic value is only passed to the PanicHandler, never to the client.
func NewRecover(opts ...RecoverOption) Middleware {
	cfg := recoverConfig{onPanic: func(*http.Request, any, []byte) {}}
	for _, opt := range opts {
		opt(&cfg)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				// net/http uses this sentinel to abort a response on purpose.
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				cfg.onPanic(r, recovered, debug.Stack())
				writeError(w, errInternal)
			}()
			next.ServeHTTP(w, r)
		})
	}
}
