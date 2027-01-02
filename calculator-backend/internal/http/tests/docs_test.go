package tests

import (
	"net/http"
	"strings"
	"testing"

	httpapi "calculator-backend/internal/http"
)

func TestDocsRoutes(t *testing.T) {
	spec := "openapi: 3.0.3\n"
	h := httpapi.NewRouter(&fakeCalculator{}, httpapi.WithDocs([]byte(spec)))

	tests := []struct {
		name            string
		path            string
		wantContentType string
		wantBody        string
	}{
		{"spec", "/openapi.yaml", "application/yaml", spec},
		{"ui", "/docs", "text/html; charset=utf-8", `url: "/openapi.yaml"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(h, request{method: http.MethodGet, path: tt.path})
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestDocsRoutesRejectNonGet(t *testing.T) {
	h := httpapi.NewRouter(&fakeCalculator{}, httpapi.WithDocs([]byte("openapi: 3.0.3\n")))

	rec := serve(h, request{method: http.MethodPost, path: "/openapi.yaml"})
	assertResponse(t, rec, http.StatusMethodNotAllowed, `{"error":"method not allowed"}`)
}

func TestDocsRoutesDisabledByDefault(t *testing.T) {
	h := httpapi.NewRouter(&fakeCalculator{})

	for _, path := range []string{"/openapi.yaml", "/docs"} {
		rec := serve(h, request{method: http.MethodGet, path: path})
		assertResponse(t, rec, http.StatusNotFound, `{"error":"not found"}`)
	}
}
