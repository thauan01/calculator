package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"calculator-backend/internal/observability"
)

// maxPeekedBodyBytes bounds how much of a request body is buffered for logging.
const maxPeekedBodyBytes = 64 << 10

// NewLogging publishes every request and response through log. It must sit
// inside NewRequestID (it reads the id from the context) and outside NewRecover,
// so that the 500 produced for a panic passes through it and is logged too.
//
// Only the path is logged, never the query string or any header, so credentials
// sent in either cannot reach the logs. Health probes are logged at DEBUG.
func NewLogging(log observability.HTTPLogger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if isProbe(r.URL.Path) {
				ctx = observability.Routine(ctx)
			}
			id := RequestIDFromContext(ctx)

			log.Request(ctx, id, r.Method, r.URL.Path, peekBody(r))

			start := time.Now()
			cw := newCaptureWriter(w)
			next.ServeHTTP(cw, r.WithContext(ctx))
			log.Response(ctx, id, cw.status, time.Since(start), cw.body.Bytes())
		})
	}
}

// NewPanicLogger returns the PanicHandler that reports a recovered panic,
// with its request id and stack trace, to log.
func NewPanicLogger(log observability.HTTPLogger) PanicHandler {
	return func(r *http.Request, recovered any, stack []byte) {
		log.Panic(r.Context(), RequestIDFromContext(r.Context()), recovered, stack)
	}
}

// DefaultMiddleware is the API chain, outermost first:
// RequestID -> Logging -> Recover -> CORS -> router.
//
// Recover sits inside Logging so the generic 500 it writes is captured and
// logged like any other response, and outside CORS so it also covers panics in
// CORS; CORS headers are set before the handler runs, so a recovered 500 keeps them.
func DefaultMiddleware(log observability.HTTPLogger, cors Middleware) []Middleware {
	return []Middleware{
		NewRequestID(),
		NewLogging(log),
		NewRecover(WithPanicHandler(NewPanicLogger(log))),
		cors,
	}
}

func isProbe(path string) bool { return path == "/healthz" || path == "/readyz" }

// peekBody reads at most maxPeekedBodyBytes from the request body and puts them
// back in front of the rest, so the handler still receives the complete body
// (and its own size limit keeps working) while memory stays bounded.
func peekBody(r *http.Request) []byte {
	if r.Body == nil || r.Body == http.NoBody {
		return nil
	}
	head, _ := io.ReadAll(io.LimitReader(r.Body, maxPeekedBodyBytes))
	r.Body = &restoredBody{Reader: io.MultiReader(bytes.NewReader(head), r.Body), closer: r.Body}
	return head
}

type restoredBody struct {
	io.Reader
	closer io.Closer
}

func (b *restoredBody) Close() error { return b.closer.Close() }
