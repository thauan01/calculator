package tests

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"calculator-backend/internal/observability"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"shorter than limit", "abc", 10, "abc"},
		{"exactly the limit", "abcde", 5, "abcde"},
		{"ascii cut", "abcdefgh", 5, "abcde...[truncated 3 bytes]"},
		{"never splits a multibyte rune", "aé€b", 3, "aé...[truncated 4 bytes]"},
		{"limit inside first rune", "€", 1, "...[truncated 3 bytes]"},
		{"zero limit", "abc", 0, "...[truncated 3 bytes]"},
		{"negative limit behaves as zero", "abc", -5, "...[truncated 3 bytes]"},
		{"empty", "", 4, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := observability.Truncate(tt.in, tt.max)
			if got != tt.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.max, got, tt.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("result is not valid UTF-8: %q", got)
			}
		})
	}
}

func TestLargeBodyIsTruncatedInBothOutputsAndKeepsLogValid(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())
	body := `{"result":"` + strings.Repeat("é", observability.MaxBodyBytes) + `"}`

	logger.Response(context.Background(), "id", 200, time.Millisecond, []byte(body))

	entry, console := onlyEntry(t, s)
	response, _ := entry["response"].(string)
	marker := "...[truncated"
	if !strings.Contains(response, marker) || !strings.Contains(console, marker) {
		t.Fatalf("truncation marker missing\nresponse tail=%q\nconsole tail=%q",
			response[len(response)-40:], console[len(console)-40:])
	}
	if len(response) > observability.MaxBodyBytes+len("...[truncated 99999 bytes]") {
		t.Errorf("logged response too large: %d bytes", len(response))
	}
	if !utf8.ValidString(response) {
		t.Error("logged response is not valid UTF-8")
	}
}

func TestBodyWithinLimitIsNotTruncated(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())
	body := strings.Repeat("a", observability.MaxBodyBytes)

	logger.Request(context.Background(), "id", "POST", "/x", []byte(body))

	entry, _ := onlyEntry(t, s)
	if entry["body"] != body {
		t.Error("body at the limit must be logged untouched")
	}
}

func TestIsSensitiveKey(t *testing.T) {
	tests := map[string]bool{
		"Authorization":       true,
		"proxy-authorization": true,
		"Cookie":              true,
		"Set-Cookie":          true,
		"X-Api-Key":           true,
		"api_key":             true,
		"password":            true,
		"client_secret":       true,
		"access_token":        true,
		"X-Auth-Token":        true,
		"Content-Type":        false,
		"request_id":          false,
		"method":              false,
		"response":            false,
	}
	for key, want := range tests {
		if got := observability.IsSensitiveKey(key); got != want {
			t.Errorf("IsSensitiveKey(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestRedactHeaders(t *testing.T) {
	in := http.Header{
		"Authorization": {"Bearer super-secret"},
		"Cookie":        {"session=abc"},
		"Content-Type":  {"application/json"},
		"X-Request-Id":  {"abc"},
	}

	out := observability.RedactHeaders(in)

	for _, name := range []string{"Authorization", "Cookie"} {
		if got := out.Get(name); got != observability.RedactedValue {
			t.Errorf("%s = %q, want %q", name, got, observability.RedactedValue)
		}
	}
	if out.Get("Content-Type") != "application/json" || out.Get("X-Request-Id") != "abc" {
		t.Errorf("non-sensitive headers must be kept: %v", out)
	}
	if in.Get("Authorization") != "Bearer super-secret" {
		t.Error("RedactHeaders must not mutate its input")
	}
}

func TestHandlerRedactsSensitiveAttributes(t *testing.T) {
	logger, s := newSlog(defaultOptions())

	logger.Info("headers", "Authorization", "Bearer super-secret", "cookie", "session=abc", "method", "POST")

	for name, out := range map[string]string{"structured": s.structured.String(), "console": s.console.String()} {
		if strings.Contains(out, "super-secret") || strings.Contains(out, "session=abc") {
			t.Errorf("%s output leaks a secret: %s", name, out)
		}
		if !strings.Contains(out, observability.RedactedValue) || !strings.Contains(out, "POST") {
			t.Errorf("%s output = %s", name, out)
		}
	}
}
