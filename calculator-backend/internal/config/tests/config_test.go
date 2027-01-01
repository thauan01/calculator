package tests

import (
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"calculator-backend/internal/config"
)

func env(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := config.Config{
		Port:              8080,
		LogLevel:          slog.LevelInfo,
		LogConsole:        true,
		ServiceVersion:    "dev",
		ShutdownTimeout:   10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
	if got := cfg.Addr(); got != ":8080" {
		t.Errorf("Addr() = %q, want :8080", got)
	}
}

func TestLoadValidValues(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"PORT":                 "9090",
		"CORS_ALLOWED_ORIGINS": " http://localhost:5173 , ,https://calc.example.com",
		"LOG_LEVEL":            "DEBUG",
		"LOG_CONSOLE":          "false",
		"SERVICE_VERSION":      "1.2.3",
		"SHUTDOWN_TIMEOUT":     "3s",
		"READ_HEADER_TIMEOUT":  "1s",
		"READ_TIMEOUT":         "2s",
		"WRITE_TIMEOUT":        "4s",
		"IDLE_TIMEOUT":         "1m",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := config.Config{
		Port:               9090,
		CORSAllowedOrigins: []string{"http://localhost:5173", "https://calc.example.com"},
		LogLevel:           slog.LevelDebug,
		LogConsole:         false,
		ServiceVersion:     "1.2.3",
		ShutdownTimeout:    3 * time.Second,
		ReadHeaderTimeout:  time.Second,
		ReadTimeout:        2 * time.Second,
		WriteTimeout:       4 * time.Second,
		IdleTimeout:        time.Minute,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadLogLevels(t *testing.T) {
	tests := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"WARN":  slog.LevelWarn,
		"Error": slog.LevelError,
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			cfg, err := config.Load(env(map[string]string{"LOG_LEVEL": input}))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.LogLevel != want {
				t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, want)
			}
		})
	}
}

func TestLoadInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{"port not a number", "PORT", "abc"},
		{"port zero", "PORT", "0"},
		{"port too large", "PORT", "65536"},
		{"port negative", "PORT", "-1"},
		{"unknown log level", "LOG_LEVEL", "x"},
		{"bad console flag", "LOG_CONSOLE", "maybe"},
		{"bad duration", "SHUTDOWN_TIMEOUT", "soon"},
		{"zero duration", "READ_HEADER_TIMEOUT", "0s"},
		{"negative duration", "IDLE_TIMEOUT", "-5s"},
		{"duration without unit", "READ_TIMEOUT", "10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(env(map[string]string{tt.key: tt.val}))

			if !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatalf("Load() error = %v, want ErrInvalidConfig", err)
			}
			if !strings.Contains(err.Error(), tt.key) {
				t.Errorf("error %q does not mention %s", err, tt.key)
			}
		})
	}
}

func TestLoadReportsEveryInvalidValue(t *testing.T) {
	_, err := config.Load(env(map[string]string{"PORT": "abc", "LOG_LEVEL": "x"}))

	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	for _, key := range []string{"PORT", "LOG_LEVEL"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}
