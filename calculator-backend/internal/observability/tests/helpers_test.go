package tests

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"calculator-backend/internal/observability"
)

type sinks struct {
	structured bytes.Buffer
	console    bytes.Buffer
}

func newLogger(t *testing.T, opts observability.Options) (observability.Logger, *sinks) {
	t.Helper()
	s := &sinks{}
	return observability.New(&s.structured, &s.console, opts), s
}

func defaultOptions() observability.Options {
	return observability.Options{
		Level:          -4,
		Console:        true,
		ServiceName:    "calc",
		ServiceVersion: "1.2.3",
		Environment:    "test",
	}
}

func lines(buf *bytes.Buffer) []string {
	text := strings.TrimRight(buf.String(), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func decode(t *testing.T, line string) map[string]any {
	t.Helper()
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("structured line is not valid JSON: %v\n%s", err, line)
	}
	return entry
}

func onlyEntry(t *testing.T, s *sinks) (map[string]any, string) {
	t.Helper()
	structured, console := lines(&s.structured), lines(&s.console)
	if len(structured) != 1 || len(console) != 1 {
		t.Fatalf("want exactly 1 structured and 1 console line, got %d and %d\nstructured=%q\nconsole=%q",
			len(structured), len(console), structured, console)
	}
	return decode(t, structured[0]), console[0]
}
