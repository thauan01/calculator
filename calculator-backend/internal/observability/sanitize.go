package observability

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

// MaxBodyBytes is the largest request/response body logged before truncation.
const MaxBodyBytes = 4096

// Truncate caps s at max bytes without splitting a UTF-8 rune and appends an
// explicit marker saying how many bytes were dropped.
func Truncate(s string, limit int) string {
	limit = clamp(limit)
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s...[truncated %d bytes]", s[:cut], len(s)-cut)
}

func clamp(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// RedactedValue replaces the value of every sensitive field.
const RedactedValue = "[REDACTED]"

// sensitiveStems are matched as substrings of the normalized key, so variants
// such as X-Api-Key, api_key and access_token are all covered.
var sensitiveStems = []string{
	"authorization", "cookie", "password", "passwd",
	"secret", "token", "api-key", "apikey",
}

// IsSensitiveKey reports whether a header or attribute name must never be logged.
//
// This layer exists even though the calculator handles no PII: the HTTP layer
// sits behind proxies and, later, gateways that add Authorization or Cookie
// headers, and logging them by accident would leak credentials. The handler
// applies it to every attribute, so a future "headers" field is safe by default.
func IsSensitiveKey(key string) bool {
	normalized := strings.ReplaceAll(strings.ToLower(key), "_", "-")
	for _, stem := range sensitiveStems {
		if strings.Contains(normalized, stem) {
			return true
		}
	}
	return false
}

// RedactHeaders returns a copy of h with the values of sensitive headers masked.
func RedactHeaders(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for name, values := range h {
		if IsSensitiveKey(name) {
			out[name] = []string{RedactedValue}
			continue
		}
		out[name] = append([]string(nil), values...)
	}
	return out
}
