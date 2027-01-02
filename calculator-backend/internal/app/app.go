// Package app wires configuration, domain and HTTP layers into a runnable service.
package app

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"

	"calculator-backend/docs"
	"calculator-backend/internal/calculator"
	"calculator-backend/internal/config"
	httpapi "calculator-backend/internal/http"
	"calculator-backend/internal/observability"
)

// Application owns the HTTP server and its lifecycle.
type Application struct {
	cfg      config.Config
	log      observability.Logger
	out      io.Writer
	server   *http.Server
	listener net.Listener
}

// Option customizes New.
type Option func(*Application)

// WithOutput sets where the console output goes (stdout by default): the
// startup banner and the console mirror of every log entry.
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

// WithLogger replaces the default logger with a plain slog.Logger; no console mirror is added.
func WithLogger(l *slog.Logger) Option {
	return func(a *Application) {
		if l != nil {
			a.log = observability.NewFromSlog(l)
		}
	}
}

// WithEventLogger replaces the default logger with an observability.Logger.
func WithEventLogger(l observability.Logger) Option {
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
	a := &Application{cfg: cfg, out: os.Stdout}
	for _, opt := range opts {
		opt(a)
	}
	if a.log == nil {
		a.log = newLogger(cfg, a.out)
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

// newLogger writes structured JSON to stderr and its readable mirror to the console output.
func newLogger(cfg config.Config, console io.Writer) observability.Logger {
	return observability.New(os.Stderr, console, observability.Options{
		Level:          cfg.LogLevel,
		Console:        cfg.LogConsole,
		ServiceVersion: cfg.ServiceVersion,
	})
}

func (a *Application) newHandler() http.Handler {
	cors := httpapi.NewCORS(httpapi.WithAllowedOrigins(a.cfg.CORSAllowedOrigins...))
	return httpapi.NewRouter(
		calculator.NewService(),
		httpapi.WithDocs(docs.OpenAPI),
		httpapi.WithMiddleware(httpapi.DefaultMiddleware(a.log, cors)...),
	)
}
