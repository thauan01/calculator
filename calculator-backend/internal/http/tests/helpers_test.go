package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator-backend/internal/calculator"
)

const (
	calcPath    = "/api/v1/calculate"
	contentJSON = "application/json"
)

// fakeCalculator records the call and returns a canned result.
type fakeCalculator struct {
	result float64
	err    error

	calls int
	op    calculator.Operation
	a, b  *float64
}

func (f *fakeCalculator) Calculate(op calculator.Operation, a, b *float64) (float64, error) {
	f.calls++
	f.op, f.a, f.b = op, a, b
	return f.result, f.err
}

type request struct {
	method      string
	path        string
	contentType string
	body        string
}

func post(body string) request {
	return request{method: http.MethodPost, path: calcPath, contentType: contentJSON, body: body}
}

func serve(h http.Handler, r request) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), r.method, r.path, strings.NewReader(r.body))
	if r.contentType != "" {
		req.Header.Set("Content-Type", r.contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// assertResponse checks the status, the JSON content type and the exact body.
func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d (body %s)", rec.Code, status, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != contentJSON {
		t.Errorf("Content-Type = %q, want %q", got, contentJSON)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %s, want %s", got, body)
	}
}

func ptr(v float64) *float64 { return &v }

func deref(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func equalPtr(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
