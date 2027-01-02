package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"calculator-backend/internal/app"
	"calculator-backend/internal/observability"
)

// syncBuffer lets the test read logs written by server goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// runLogged runs the app with a real logger, performs fn against it, stops it and returns both outputs.
func runLogged(t *testing.T, fn func(baseURL string)) (structured, console string, port string) {
	t.Helper()
	var jsonOut, consoleOut syncBuffer
	ln := listenEphemeral(t)
	logger := observability.New(&jsonOut, &consoleOut, observability.Options{Level: slog.LevelInfo, Console: true})
	a := app.New(testConfig(t), app.WithListener(ln), app.WithEventLogger(logger), app.WithOutput(io.Discard))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.RunContext(ctx) }()

	baseURL := "http://" + ln.Addr().String()
	fn(baseURL)
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("RunContext() error = %v", err)
	}
	return jsonOut.String(), consoleOut.String(), strings.TrimPrefix(baseURL, "http://127.0.0.1:")
}

func TestLifecycleEventsAreLoggedInBothOutputs(t *testing.T) {
	structured, console, port := runLogged(t, func(baseURL string) { get(t, baseURL+"/healthz", nil) })

	for _, want := range []string{"[INFO] server started on :" + port, "[INFO] server shutting down (signal: shutdown)"} {
		if !strings.Contains(console, want) {
			t.Errorf("console is missing %q:\n%s", want, console)
		}
	}
	for _, want := range []string{`"msg":"server started"`, `"version":"dev"`, `"msg":"server shutting down"`, `"signal":"shutdown"`} {
		if !strings.Contains(structured, want) {
			t.Errorf("structured log is missing %s:\n%s", want, structured)
		}
	}
}

func TestApplicationLogsEachResponseWithItsRequestID(t *testing.T) {
	var header, body string
	structured, console, _ := runLogged(t, func(baseURL string) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, baseURL+"/api/v1/calculate",
			strings.NewReader(`{"operation":"add","a":1,"b":2}`))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		header, body = resp.Header.Get("X-Request-ID"), string(raw)
	})

	if header == "" {
		t.Fatal("response has no X-Request-ID")
	}
	var response map[string]any
	for _, line := range strings.Split(strings.TrimSpace(structured), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %v", err)
		}
		if entry["event"] == "response" {
			response = entry
		}
	}
	if response == nil || response["request_id"] != header || response["response"] != body {
		t.Errorf("response entry = %v, want request_id %q and response %q", response, header, body)
	}
	if want := "[RES] " + header + " 200 "; !strings.Contains(console, want) {
		t.Errorf("console is missing %q:\n%s", want, console)
	}
}
