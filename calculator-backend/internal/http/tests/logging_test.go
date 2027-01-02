package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpapi "calculator-backend/internal/http"
	"calculator-backend/internal/observability"
)

type logSinks struct {
	structured bytes.Buffer
	console    bytes.Buffer
}

func newObsLogger(level slog.Level) (observability.Logger, *logSinks) {
	s := &logSinks{}
	return observability.New(&s.structured, &s.console, observability.Options{Level: level, Console: true}), s
}

func (s *logSinks) entries(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range splitLines(s.structured.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("structured line is not JSON: %v\n%s", err, line)
		}
		out = append(out, entry)
	}
	return out
}

func (s *logSinks) consoleLines() []string { return splitLines(s.console.String()) }

func splitLines(text string) []string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// event returns the first entry with the given event name.
func (s *logSinks) event(t *testing.T, name string) map[string]any {
	t.Helper()
	for _, e := range s.entries(t) {
		if e["event"] == name {
			return e
		}
	}
	t.Fatalf("no %q entry in logs:\n%s", name, s.structured.String())
	return nil
}

func statusOf(entry map[string]any) int {
	v, _ := entry["status"].(float64)
	return int(v)
}

func (s *logSinks) hasEvent(t *testing.T, name string) bool {
	t.Helper()
	for _, e := range s.entries(t) {
		if e["event"] == name {
			return true
		}
	}
	return false
}

func observedRouter(log observability.Logger, opts ...httpapi.Option) http.Handler {
	opts = append(opts, httpapi.WithMiddleware(httpapi.DefaultMiddleware(log, httpapi.NewCORS())...))
	return httpapi.NewRouter(&fakeCalculator{result: 3}, opts...)
}

type call struct {
	method  string
	path    string
	body    string
	headers map[string]string
}

func do(h http.Handler, c call) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), c.method, c.path, strings.NewReader(c.body))
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func calculate(body string) call {
	return call{method: http.MethodPost, path: calcPath, body: body, headers: map[string]string{"Content-Type": contentJSON}}
}

func TestLoggedResponseIsByteIdenticalToTheOneReturned(t *testing.T) {
	tests := []struct {
		name  string
		call  call
		event string
	}{
		{"success", calculate(`{"operation":"add","a":1,"b":2}`), "response"},
		{"bad request", calculate(`not json`), "error_response"},
		{"not found", call{method: http.MethodGet, path: "/nope"}, "error_response"},
		{"method not allowed", call{method: http.MethodGet, path: calcPath}, "error_response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, sinks := newObsLogger(slog.LevelInfo)

			rec := do(observedRouter(log), tt.call)

			entry := sinks.event(t, tt.event)
			if got := entry["response"]; got != rec.Body.String() {
				t.Errorf("logged response = %q, returned %q", got, rec.Body.String())
			}
			if got := statusOf(entry); got != rec.Code {
				t.Errorf("logged status = %d, returned %d", got, rec.Code)
			}
		})
	}
}

func TestEveryStructuredEntryHasAConsoleLine(t *testing.T) {
	log, sinks := newObsLogger(slog.LevelInfo)
	h := observedRouter(log)

	do(h, calculate(`{"operation":"add","a":1,"b":2}`))
	do(h, calculate(`not json`))

	if s, c := len(sinks.entries(t)), len(sinks.consoleLines()); s != 4 || c != s {
		t.Fatalf("structured=%d console=%d, want 4 and 4\n%s", s, c, sinks.console.String())
	}
}

func TestRequestAndResponseShareTheRequestID(t *testing.T) {
	log, sinks := newObsLogger(slog.LevelInfo)

	rec := do(observedRouter(log), calculate(`{"operation":"add","a":1,"b":2}`))

	id := rec.Header().Get("X-Request-ID")
	if len(id) != 32 {
		t.Fatalf("generated X-Request-ID = %q, want 32 hex characters", id)
	}
	if got := sinks.event(t, "request")["request_id"]; got != id {
		t.Errorf("request log id = %v, header %q", got, id)
	}
	if got := sinks.event(t, "response")["request_id"]; got != id {
		t.Errorf("response log id = %v, header %q", got, id)
	}
	lines := sinks.consoleLines()
	wantReq := "[REQ] " + id + " POST /api/v1/calculate "
	wantRes := "[RES] " + id + " 200 "
	if !strings.HasPrefix(lines[0], wantReq) || !strings.HasPrefix(lines[1], wantRes) {
		t.Errorf("console lines = %q, want prefixes %q and %q", lines, wantReq, wantRes)
	}
}

func TestIncomingRequestID(t *testing.T) {
	tests := []struct {
		name     string
		incoming string
		keep     bool
	}{
		{"well-formed id is kept", "client-id_1.2", true},
		{"line break is replaced", "abc\nlevel=ERROR forged", false},
		{"carriage return is replaced", "abc\rdef", false},
		{"space is replaced", "abc def", false},
		{"too long is replaced", strings.Repeat("a", 65), false},
		{"maximum length is kept", strings.Repeat("a", 64), true},
		{"empty is generated", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, sinks := newObsLogger(slog.LevelInfo)
			headers := map[string]string{"X-Request-ID": tt.incoming}

			rec := do(observedRouter(log), call{method: http.MethodGet, path: "/nope", headers: headers})

			got := rec.Header().Get("X-Request-ID")
			if tt.keep != (got == tt.incoming) || got == "" {
				t.Fatalf("X-Request-ID = %q for incoming %q (keep=%v)", got, tt.incoming, tt.keep)
			}
			if logged := sinks.event(t, "request")["request_id"]; logged != got {
				t.Errorf("logged id = %v, header %q", logged, got)
			}
			if strings.Contains(sinks.structured.String(), "forged") || strings.Contains(sinks.console.String(), "forged") {
				t.Error("rejected request id leaked into the logs")
			}
			if s, c := len(sinks.entries(t)), len(sinks.consoleLines()); s != c {
				t.Errorf("structured=%d console=%d, a forged line would break this", s, c)
			}
		})
	}
}

func TestRequestIDIsAvailableInTheContext(t *testing.T) {
	var seen string
	h := httpapi.NewRequestID()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = httpapi.RequestIDFromContext(r.Context())
	}))

	rec := do(h, call{method: http.MethodGet, path: "/", headers: map[string]string{"X-Request-ID": "ctx-1"}})

	if seen != "ctx-1" || rec.Header().Get("X-Request-ID") != "ctx-1" {
		t.Errorf("context id = %q, header %q, want ctx-1", seen, rec.Header().Get("X-Request-ID"))
	}
	if got := httpapi.RequestIDFromContext(context.Background()); got != "" {
		t.Errorf("RequestIDFromContext without middleware = %q, want empty", got)
	}
}

func TestResponseLevelFollowsStatus(t *testing.T) {
	tests := []struct {
		name       string
		call       call
		opts       []httpapi.Option
		wantStatus int
		wantLevel  string
		wantError  string
	}{
		{"200", calculate(`{"operation":"add","a":1,"b":2}`), nil, 200, "INFO", ""},
		{"400", calculate(`not json`), nil, 400, "WARN", "malformed json body"},
		{"404", call{method: http.MethodGet, path: "/nope"}, nil, 404, "WARN", "not found"},
		{"405", call{method: http.MethodGet, path: calcPath}, nil, 405, "WARN", "method not allowed"},
		{"413", calculate(`{"operation":"add","a":1,"b":2}`), []httpapi.Option{httpapi.WithMaxBodyBytes(5)}, 413, "WARN", "request body too large"},
		{"415", call{method: http.MethodPost, path: calcPath, body: `{}`}, nil, 415, "WARN", "content type must be application/json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, sinks := newObsLogger(slog.LevelInfo)

			rec := do(observedRouter(log, tt.opts...), tt.call)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			entries := sinks.entries(t)
			last := entries[len(entries)-1]
			if last["level"] != tt.wantLevel || statusOf(last) != tt.wantStatus {
				t.Errorf("entry level/status = %v/%v, want %s/%d", last["level"], last["status"], tt.wantLevel, tt.wantStatus)
			}
			if got, _ := last["error"].(string); got != tt.wantError {
				t.Errorf("error = %q, want %q", got, tt.wantError)
			}
		})
	}
}

func TestLongRequestBodyIsTruncatedButFullyDelivered(t *testing.T) {
	const size = 5000
	var delivered int
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(r.Body)
		delivered = buf.Len()
		w.WriteHeader(http.StatusNoContent)
	})
	log, sinks := newObsLogger(slog.LevelInfo)
	h := httpapi.Chain(inner, httpapi.DefaultMiddleware(log, httpapi.NewCORS())...)

	do(h, call{method: http.MethodPost, path: calcPath, body: strings.Repeat("a", size)})

	if delivered != size {
		t.Errorf("handler received %d bytes, want %d (body must be restored)", delivered, size)
	}
	body, _ := sinks.event(t, "request")["body"].(string)
	if want := strings.Repeat("a", 4096) + "...[truncated 904 bytes]"; body != want {
		t.Errorf("logged body has length %d, want the 4 KB prefix plus the truncation marker", len(body))
	}
}

func TestSensitiveDataNeverReachesTheLogs(t *testing.T) {
	log, sinks := newObsLogger(slog.LevelDebug)
	headers := map[string]string{"Authorization": "Bearer top-secret", "Cookie": "session=top-secret"}

	do(observedRouter(log), call{method: http.MethodGet, path: "/nope?token=top-secret", headers: headers})

	all := sinks.structured.String() + sinks.console.String()
	if strings.Contains(all, "top-secret") {
		t.Errorf("secret found in logs:\n%s", all)
	}
}

func panickingChain(mw ...httpapi.Middleware) http.Handler {
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	return httpapi.Chain(boom, mw...)
}

func TestPanicIsLoggedAndClientGetsGeneric500(t *testing.T) {
	log, sinks := newObsLogger(slog.LevelInfo)
	h := panickingChain(httpapi.DefaultMiddleware(log, httpapi.NewCORS())...)

	rec := do(h, call{method: http.MethodGet, path: "/", headers: map[string]string{"X-Request-ID": "req-1"}})

	assertResponse(t, rec, http.StatusInternalServerError, `{"error":"internal server error"}`)
	if got := rec.Header().Get("X-Request-ID"); got != "req-1" {
		t.Errorf("X-Request-ID = %q, want req-1", got)
	}
	panicEntry := sinks.event(t, "panic")
	if panicEntry["level"] != "ERROR" || panicEntry["panic"] != "boom" || panicEntry["request_id"] != "req-1" {
		t.Errorf("panic entry = %v", panicEntry)
	}
	if stack, _ := panicEntry["stack"].(string); !strings.Contains(stack, "goroutine") {
		t.Errorf("panic entry has no stack trace: %q", stack)
	}
	resp := sinks.event(t, "error_response")
	if resp["level"] != "ERROR" || statusOf(resp) != 500 || resp["response"] != rec.Body.String() {
		t.Errorf("500 response entry = %v", resp)
	}
	console := strings.Join(sinks.consoleLines(), "\n")
	for _, want := range []string{"[PANIC] req-1 boom", "[ERR] req-1 500 "} {
		if !strings.Contains(console, want) {
			t.Errorf("console is missing %q:\n%s", want, console)
		}
	}
}

// Recover outside Logging would let the panic unwind through the logger before
// the 500 is written, so the response would never be published.
func TestRecoverMustBeInsideLogging(t *testing.T) {
	log, sinks := newObsLogger(slog.LevelInfo)
	wrong := panickingChain(
		httpapi.NewRequestID(),
		httpapi.NewRecover(httpapi.WithPanicHandler(httpapi.NewPanicLogger(log))),
		httpapi.NewLogging(log),
	)

	do(wrong, call{method: http.MethodGet, path: "/"})

	if sinks.hasEvent(t, "error_response") {
		t.Error("500 was logged although Recover wraps Logging; the test no longer proves the ordering")
	}
}

func TestHealthChecksAreLoggedAtDebug(t *testing.T) {
	t.Run("hidden at info", func(t *testing.T) {
		log, sinks := newObsLogger(slog.LevelInfo)
		h := observedRouter(log)

		do(h, call{method: http.MethodGet, path: "/healthz"})
		do(h, call{method: http.MethodGet, path: "/readyz"})

		if n := len(sinks.entries(t)) + len(sinks.consoleLines()); n != 0 {
			t.Errorf("probes produced %d log lines at info level, want none", n)
		}
	})
	t.Run("visible at debug", func(t *testing.T) {
		log, sinks := newObsLogger(slog.LevelDebug)

		do(observedRouter(log), call{method: http.MethodGet, path: "/healthz"})

		entries := sinks.entries(t)
		if len(entries) != 2 || entries[0]["level"] != "DEBUG" || entries[1]["level"] != "DEBUG" {
			t.Errorf("entries = %v, want request and response at DEBUG", entries)
		}
		if len(sinks.consoleLines()) != 2 {
			t.Errorf("console lines = %q, want 2", sinks.consoleLines())
		}
	})
	t.Run("failing probe stays visible", func(t *testing.T) {
		log, sinks := newObsLogger(slog.LevelInfo)

		do(observedRouter(log), call{method: http.MethodPost, path: "/healthz"})

		entries := sinks.entries(t)
		if len(entries) != 1 || entries[0]["level"] != "WARN" {
			t.Errorf("entries = %v, want the 405 at WARN", entries)
		}
	})
}

func TestCaptureWriterKeepsStatusFlushAndUnwrap(t *testing.T) {
	var flushErr error
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentJSON)
		_, _ = w.Write([]byte(`{"ok":true}`))
		flushErr = http.NewResponseController(w).Flush()
		w.WriteHeader(http.StatusTeapot) // ignored by net/http once the header is sent
	})
	log, sinks := newObsLogger(slog.LevelInfo)
	h := httpapi.Chain(inner, httpapi.DefaultMiddleware(log, httpapi.NewCORS())...)

	rec := do(h, call{method: http.MethodGet, path: "/"})

	if flushErr != nil || !rec.Flushed {
		t.Errorf("flush error = %v, flushed = %v, want the flush to reach the client", flushErr, rec.Flushed)
	}
	entry := sinks.event(t, "response")
	if statusOf(entry) != http.StatusOK || entry["response"] != `{"ok":true}` {
		t.Errorf("entry = %v, want implicit 200 and the body sent", entry)
	}
	if rec.Body.String() != `{"ok":true}` {
		t.Errorf("client body = %q, must be untouched", rec.Body.String())
	}
}
