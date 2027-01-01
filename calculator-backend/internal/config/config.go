package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidConfig wraps every problem found while reading the environment.
var ErrInvalidConfig = errors.New("invalid configuration")

const (
	defaultPort              = 8080
	defaultShutdownTimeout   = 10 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 10 * time.Second
	defaultWriteTimeout      = 10 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultServiceVersion    = "dev"
	maxPort                  = 65535
)

// Config holds the runtime settings of the service.
type Config struct {
	Port               int
	CORSAllowedOrigins []string
	LogLevel           slog.Level
	LogConsole         bool
	ServiceVersion     string

	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

// Addr is the listen address for the HTTP server.
func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// FromEnv loads the configuration from the process environment, falling back to
// values from a .env file for variables that are not set.
func FromEnv() (Config, error) {
	fileValues, err := ReadDotEnv(dotEnvPaths...)
	if err != nil {
		return Config{}, fmt.Errorf("loading config: %w", err)
	}
	return Load(withFallback(os.Getenv, fileValues))
}

// Load builds a Config from getenv; unset or empty variables use their default.
// All invalid values are reported together, each wrapping ErrInvalidConfig.
func Load(getenv func(string) string) (Config, error) {
	l := loader{getenv: getenv}
	cfg := Config{
		Port:               l.port("PORT", defaultPort),
		CORSAllowedOrigins: splitCSV(getenv("CORS_ALLOWED_ORIGINS")),
		LogLevel:           l.logLevel("LOG_LEVEL", slog.LevelInfo),
		LogConsole:         l.boolean("LOG_CONSOLE", true),
		ServiceVersion:     l.str("SERVICE_VERSION", defaultServiceVersion),
		ShutdownTimeout:    l.duration("SHUTDOWN_TIMEOUT", defaultShutdownTimeout),
		ReadHeaderTimeout:  l.duration("READ_HEADER_TIMEOUT", defaultReadHeaderTimeout),
		ReadTimeout:        l.duration("READ_TIMEOUT", defaultReadTimeout),
		WriteTimeout:       l.duration("WRITE_TIMEOUT", defaultWriteTimeout),
		IdleTimeout:        l.duration("IDLE_TIMEOUT", defaultIdleTimeout),
	}
	if err := errors.Join(l.errs...); err != nil {
		return Config{}, fmt.Errorf("loading config: %w", err)
	}
	return cfg, nil
}

// loader reads typed values and accumulates errors instead of stopping at the first one.
type loader struct {
	getenv func(string) string
	errs   []error
}

func (l *loader) fail(key, value, reason string) {
	l.errs = append(l.errs, fmt.Errorf("%w: %s=%q: %s", ErrInvalidConfig, key, value, reason))
}

func (l *loader) str(key, def string) string {
	if v := strings.TrimSpace(l.getenv(key)); v != "" {
		return v
	}
	return def
}

func (l *loader) port(key string, def int) int {
	v := l.str(key, "")
	if v == "" {
		return def
	}
	port, err := strconv.Atoi(v)
	if err != nil || port < 1 || port > maxPort {
		l.fail(key, v, "must be an integer between 1 and 65535")
		return def
	}
	return port
}

func (l *loader) logLevel(key string, def slog.Level) slog.Level {
	v := l.str(key, "")
	if v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	l.fail(key, v, "must be one of debug, info, warn, error")
	return def
}

func (l *loader) boolean(key string, def bool) bool {
	v := l.str(key, "")
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		l.fail(key, v, "must be a boolean")
		return def
	}
	return b
}

func (l *loader) duration(key string, def time.Duration) time.Duration {
	v := l.str(key, "")
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		l.fail(key, v, "must be a positive duration such as 5s")
		return def
	}
	return d
}

// splitCSV trims entries and drops blank ones.
func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
