package httpapi

import "net/http"

const (
	calculatePath       = "/api/v1/calculate"
	defaultMaxBodyBytes = 1 << 20 // 1 MiB
)

type config struct {
	maxBodyBytes int64
	middlewares  []Middleware
	openAPISpec  []byte
}

// Option customizes NewRouter.
type Option func(*config)

// WithMaxBodyBytes sets the request body limit; non-positive values are ignored.
func WithMaxBodyBytes(n int64) Option {
	return func(c *config) {
		if n > 0 {
			c.maxBodyBytes = n
		}
	}
}

// WithMiddleware wraps the whole router (including 404/405 responses);
// the first middleware given is the outermost.
func WithMiddleware(middlewares ...Middleware) Option {
	return func(c *config) { c.middlewares = append(c.middlewares, middlewares...) }
}

// NewRouter builds the API handler for the given calculator.
func NewRouter(calc Calculator, opts ...Option) http.Handler {
	cfg := config{maxBodyBytes: defaultMaxBodyBytes}
	for _, opt := range opts {
		opt(&cfg)
	}
	h := &handler{calc: calc, maxBodyBytes: cfg.maxBodyBytes}

	mux := http.NewServeMux()
	mux.Handle(calculatePath, allowMethod(http.MethodPost, h.calculate))
	mux.Handle("/healthz", allowMethod(http.MethodGet, healthz))
	mux.Handle("/readyz", allowMethod(http.MethodGet, readyz))
	registerDocs(mux, cfg.openAPISpec)
	mux.HandleFunc("/", notFound)

	return Chain(mux, cfg.middlewares...)
}
