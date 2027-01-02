// Package observability provides the structured logger (slog JSON) and its
// human-readable console mirror. Every entry written to the structured output
// is mirrored to the console by a single component, the handler in handler.go.
package observability

import (
	"context"
	"io"
	"log/slog"
	"time"
)

// HTTPLogger is what the HTTP middlewares depend on.
type HTTPLogger interface {
	// Request logs a received request; body is truncated to MaxBodyBytes.
	Request(ctx context.Context, id, method, path string, body []byte)
	// Response logs a published JSON response; the level follows the status
	// (INFO for 2xx/3xx, WARN for 4xx, ERROR for 5xx).
	Response(ctx context.Context, id string, status int, latency time.Duration, body []byte)
	// Panic logs a recovered panic with its stack trace.
	Panic(ctx context.Context, id string, recovered any, stack []byte)
}

// LifecycleLogger is what the application bootstrap depends on.
type LifecycleLogger interface {
	ServerStarted(ctx context.Context, port int, version string)
	ServerStopping(ctx context.Context, signal string)
}

// Logger groups every event the service publishes.
type Logger interface {
	HTTPLogger
	LifecycleLogger
}

const (
	defaultServiceName    = "calculator-backend"
	defaultServiceVersion = "dev"
	defaultEnvironment    = "local"
)

// Options configures the structured logger and its console mirror.
type Options struct {
	Level          slog.Level
	Console        bool // LOG_CONSOLE: turns only the console mirror on or off
	ServiceName    string
	ServiceVersion string
	Environment    string
}

func (o Options) withDefaults() Options {
	if o.ServiceName == "" {
		o.ServiceName = defaultServiceName
	}
	if o.ServiceVersion == "" {
		o.ServiceVersion = defaultServiceVersion
	}
	if o.Environment == "" {
		o.Environment = defaultEnvironment
	}
	return o
}

type eventLogger struct {
	log *slog.Logger
}

// New builds a Logger writing structured JSON to structured and, when enabled,
// the equivalent readable lines to console.
func New(structured, console io.Writer, opts Options) Logger {
	return &eventLogger{log: slog.New(NewHandler(structured, console, opts))}
}

// NewFromSlog adapts an existing slog.Logger; the caller owns its handler, so
// no console mirror is added.
func NewFromSlog(l *slog.Logger) Logger {
	return &eventLogger{log: l}
}
