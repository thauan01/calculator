package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	httpapi "calculator-backend/internal/http"
)

const (
	originA = "http://localhost:5173"
	originB = "https://calc.example.com"
)

func corsRouter(origins ...string) http.Handler {
	return httpapi.NewRouter(
		&fakeCalculator{result: 3},
		httpapi.WithMiddleware(httpapi.NewCORS(httpapi.WithAllowedOrigins(origins...))),
	)
}

func serveWithHeaders(h http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func preflight(h http.Handler, origin string) *httptest.ResponseRecorder {
	return serveWithHeaders(h, http.MethodOptions, calcPath, map[string]string{
		"Origin":                        origin,
		"Access-Control-Request-Method": http.MethodPost,
	})
}

func TestCORSAllowOriginOnActualRequests(t *testing.T) {
	tests := []struct {
		name      string
		allowed   []string
		origin    string
		wantAllow string
		wantVary  string
	}{
		{"listed origin is echoed", []string{originA, originB}, originB, originB, "Origin"},
		{"first listed origin", []string{originA, originB}, originA, originA, "Origin"},
		{"unlisted origin gets no CORS header", []string{originA}, originB, "", "Origin"},
		{"wildcard allows any origin", []string{"*"}, originB, "*", "Origin"},
		{"empty list blocks cross-origin", nil, originA, "", "Origin"},
		{"blank entries are ignored", []string{" ", ""}, originA, "", "Origin"},
		{"entries are trimmed", []string{" " + originA + " "}, originA, originA, "Origin"},
		{"origin match is exact", []string{originA}, originA + ".evil.com", "", "Origin"},
		{"no Origin header", []string{originA}, "", "", "Origin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := map[string]string{}
			if tt.origin != "" {
				headers["Origin"] = tt.origin
			}

			rec := serveWithHeaders(corsRouter(tt.allowed...), http.MethodGet, "/healthz", headers)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("Allow-Origin = %q, want %q", got, tt.wantAllow)
			}
			if got := rec.Header().Get("Vary"); got != tt.wantVary {
				t.Errorf("Vary = %q, want %q", got, tt.wantVary)
			}
		})
	}
}

func TestCORSPreflightAllowed(t *testing.T) {
	rec := preflight(corsRouter(originA), originA)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("preflight body = %q, want empty", rec.Body.String())
	}
	want := map[string]string{
		"Access-Control-Allow-Origin":  originA,
		"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, X-Request-ID",
		"Vary":                         "Origin",
	}
	for header, value := range want {
		if got := rec.Header().Get(header); got != value {
			t.Errorf("%s = %q, want %q", header, got, value)
		}
	}
}

func TestCORSPreflightWildcard(t *testing.T) {
	rec := preflight(corsRouter("*"), originB)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Allow-Origin = %q, want *", got)
	}
}

func TestCORSPreflightFromDisallowedOriginGetsNoCORSHeaders(t *testing.T) {
	rec := preflight(corsRouter(originA), originB)

	if rec.Code == http.StatusNoContent {
		t.Error("disallowed preflight must not be answered with 204")
	}
	for _, header := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Methods", "Access-Control-Allow-Headers"} {
		if got := rec.Header().Get(header); got != "" {
			t.Errorf("%s = %q, want empty", header, got)
		}
	}
}

func TestCORSOptionsWithoutOriginIsNotAPreflight(t *testing.T) {
	rec := serveWithHeaders(corsRouter(originA), http.MethodOptions, calcPath, nil)

	assertResponse(t, rec, http.StatusMethodNotAllowed, `{"error":"method not allowed"}`)
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "" {
		t.Errorf("Allow-Methods = %q, want empty", got)
	}
}

func TestCORSHeadersAreAlsoSetOnErrorResponses(t *testing.T) {
	rec := serveWithHeaders(corsRouter(originA), http.MethodGet, "/missing", map[string]string{"Origin": originA})

	assertResponse(t, rec, http.StatusNotFound, `{"error":"not found"}`)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != originA {
		t.Errorf("Allow-Origin = %q, want %q", got, originA)
	}
}

func TestCORSAndRecoverCompose(t *testing.T) {
	h := httpapi.Chain(
		panicking(panicSecret),
		httpapi.NewCORS(httpapi.WithAllowedOrigins(originA)),
		httpapi.NewRecover(),
	)

	rec := serveWithHeaders(h, http.MethodGet, "/", map[string]string{"Origin": originA})

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
