package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// dotEnvPaths are searched in order; the first existing file is used. The parent
// directory covers running from calculator-backend with the .env at the repository root.
var dotEnvPaths = []string{".env", "../.env"}

// ParseDotEnv reads KEY=VALUE lines. Blank lines and lines starting with # are ignored,
// an optional "export " prefix is accepted, and one pair of surrounding quotes is removed.
func ParseDotEnv(r io.Reader) (map[string]string, error) {
	values := map[string]string{}
	scanner := bufio.NewScanner(r)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("%w: .env line %d: expected KEY=VALUE", ErrInvalidConfig, lineNo)
		}
		values[key] = unquote(strings.TrimSpace(value))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading .env: %w", err)
	}
	return values, nil
}

// ReadDotEnv parses the first file in paths that exists; with none, it returns an empty map.
func ReadDotEnv(paths ...string) (map[string]string, error) {
	for _, path := range paths {
		values, err := parseFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}
		return values, nil
	}
	return map[string]string{}, nil
}

func parseFile(path string) (map[string]string, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return ParseDotEnv(f)
}

// withFallback prefers a non-empty value from primary and otherwise uses fallback.
func withFallback(primary func(string) string, fallback map[string]string) func(string) string {
	return func(key string) string {
		if v := primary(key); v != "" {
			return v
		}
		return fallback[key]
	}
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
