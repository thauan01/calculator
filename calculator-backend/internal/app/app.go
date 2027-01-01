// Package app wires configuration, domain and HTTP layers into a runnable service.
package app

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"

	"calculator-backend/internal/calculator"
	"calculator-backend/internal/config"
	httpapi "calculator-backend/internal/http"
)

// Application owns the HTTP server and its lifecycle.
type Application struct {
	cfg      config.Config
	log      *slog.Logger
	out      io.Writer
	server   *http.Server
	listener net.Listener
}

// Option customizes New.
type Option func(*Application)

// WithOutput sets where the human-friendly console messages go (stdout by default).
func WithOutput(w io.Writer) Option {
	return func(a *Application) {
		if w != nil {
			a.out = w
		}
	}
}

// WithListener serves on l instead of opening cfg.Addr(); used to bind ephemeral ports in tests.
func WithListener(l net.Listener) Option {
	return func(a *Application) { a.listener = l }
}

// WithLogger replaces the default JSON logger.
func WithLogger(l *slog.Logger) Option {
	return func(a *Application) {
		if l != nil {
			a.log = l
		}
	}
}

// NewApplication builds the application from the process environment.
func NewApplication() (*Application, error) {
	cfg, err := config.FromEnv()
	if err != nil {
		return nil, fmt.Errorf("creating application: %w", err)
	}
	return New(cfg), nil
}

// New builds the application dependencies in order: logger, router, server.
func New(cfg config.Config, opts ...Option) *Application {
	a := &Application{cfg: cfg, log: newLogger(cfg), out: os.Stdout}
	for _, opt := range opts {
		opt(a)
	}

	a.server = &http.Server{
		Addr:              cfg.Addr(),
		Handler:           a.newHandler(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	return a
}

func newLogger(cfg config.Config) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})
	return slog.New(handler)
}

// newHandler puts CORS outside recover so that even a recovered 500 carries CORS headers.
func (a *Application) newHandler() http.Handler {
	return httpapi.NewRouter(
		calculator.NewService(),
		httpapi.WithMiddleware(
			httpapi.NewCORS(httpapi.WithAllowedOrigins(a.cfg.CORSAllowedOrigins...)),
			httpapi.NewRecover(httpapi.WithPanicHandler(a.logPanic)),
		),
	)
}

func (a *Application) logPanic(r *http.Request, recovered any, stack []byte) {
	a.log.Error("panic recovered",
		"method", r.Method,
		"path", r.URL.Path,
		"panic", fmt.Sprint(recovered),
		"stack", string(stack),
	)
}
