package tests

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	httpapi "calculator-backend/internal/http"
)

const panicSecret = "secret-panic-detail"

func panicking(v any) http.Handler {
	return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(v) })
}

func TestRecoverReturnsGenericJSON500(t *testing.T) {
	tests := []struct {
		name  string
		panic any
	}{
		{"string panic", panicSecret},
		{"error panic", errors.New(panicSecret)},
		{"non-string panic", struct{ secret string }{panicSecret}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := httpapi.NewRecover()(panicking(tt.panic))

			rec := serve(h, post(`{}`))

			assertResponse(t, rec, http.StatusInternalServerError, `{"error":"internal server error"}`)
			if strings.Contains(rec.Body.String(), panicSecret) {
				t.Errorf("body leaks the panic message: %s", rec.Body.String())
			}
		})
	}
}

func TestRecoverCallsPanicHandler(t *testing.T) {
	var (
		calls     int
		gotReq    *http.Request
		gotValue  any
		gotStack  []byte
		onPanicFn = func(r *http.Request, v any, stack []byte) {
			calls++
			gotReq, gotValue, gotStack = r, v, stack
		}
	)
	h := httpapi.NewRecover(httpapi.WithPanicHandler(onPanicFn))(panicking(panicSecret))

	serve(h, post(`{}`))

	if calls != 1 {
		t.Fatalf("panic handler calls = %d, want 1", calls)
	}
	if gotReq == nil || gotReq.URL.Path != calcPath {
		t.Errorf("panic handler request = %v, want path %s", gotReq, calcPath)
	}
	if gotValue != panicSecret {
		t.Errorf("panic value = %v, want %q", gotValue, panicSecret)
	}
	if !strings.Contains(string(gotStack), "goroutine") {
		t.Errorf("stack trace missing, got %q", gotStack)
	}
}

func TestRecoverNilPanicHandlerIsIgnored(t *testing.T) {
	h := httpapi.NewRecover(httpapi.WithPanicHandler(nil))(panicking(panicSecret))

	assertResponse(t, serve(h, post(`{}`)), http.StatusInternalServerError, `{"error":"internal server error"}`)
}

func TestRecoverPassesThroughWithoutPanic(t *testing.T) {
	called := false
	h := httpapi.NewRecover(httpapi.WithPanicHandler(func(*http.Request, any, []byte) { called = true }))(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentJSON)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))

	assertResponse(t, serve(h, post(`{}`)), http.StatusOK, `{"ok":true}`)
	if called {
		t.Error("panic handler called without a panic")
	}
}

func TestRecoverRepanicsOnAbortHandler(t *testing.T) {
	h := httpapi.NewRecover()(panicking(http.ErrAbortHandler))

	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", got)
		}
	}()
	serve(h, post(`{}`))
	t.Fatal("expected http.ErrAbortHandler to propagate")
}
