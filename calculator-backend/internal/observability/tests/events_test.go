package tests

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"calculator-backend/internal/observability"
)

var timestampPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)

func TestStructuredEntryShape(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())

	logger.ServerStarted(context.Background(), 8080, "1.2.3")

	entry, _ := onlyEntry(t, s)
	if ts, _ := entry["timestamp"].(string); !timestampPattern.MatchString(ts) {
		t.Errorf("timestamp = %q, want UTC ISO-8601 with millis", entry["timestamp"])
	}
	if entry["level"] != "INFO" {
		t.Errorf("level = %v, want INFO", entry["level"])
	}
	if entry["msg"] != "server started" {
		t.Errorf("msg = %v, want %q", entry["msg"], "server started")
	}
	if entry["port"] != float64(8080) || entry["version"] != "1.2.3" {
		t.Errorf("port/version = %v/%v", entry["port"], entry["version"])
	}
	service, _ := entry["service"].(map[string]any)
	if service["name"] != "calc" || service["version"] != "1.2.3" || service["environment"] != "test" {
		t.Errorf("service = %v", service)
	}
}

func TestServiceDefaults(t *testing.T) {
	opts := defaultOptions()
	opts.ServiceName, opts.ServiceVersion, opts.Environment = "", "", ""
	logger, s := newLogger(t, opts)

	logger.ServerStopping(context.Background(), "interrupt")

	entry, _ := onlyEntry(t, s)
	service, _ := entry["service"].(map[string]any)
	if service["name"] == "" || service["version"] == "" || service["environment"] == "" {
		t.Errorf("service defaults missing: %v", service)
	}
}

func TestEventsMirrorToConsole(t *testing.T) {
	const reqBody = `{"operation":"add","a":1,"b":2}`
	ctx := context.Background()
	tests := []struct {
		name      string
		emit      func(l observability.Logger)
		wantLevel string
		wantMsg   string
		wantLine  string
	}{
		{
			name:      "server started",
			emit:      func(l observability.Logger) { l.ServerStarted(ctx, 8080, "dev") },
			wantLevel: "INFO", wantMsg: "server started",
			wantLine: "[INFO] server started on :8080",
		},
		{
			name: "request",
			emit: func(l observability.Logger) {
				l.Request(ctx, "abc", "POST", "/api/v1/calculate", []byte(reqBody))
			},
			wantLevel: "INFO", wantMsg: "request received",
			wantLine: `[REQ] abc POST /api/v1/calculate {"operation":"add","a":1,"b":2}`,
		},
		{
			name:      "request without body",
			emit:      func(l observability.Logger) { l.Request(ctx, "abc", "GET", "/healthz", nil) },
			wantLevel: "INFO", wantMsg: "request received",
			wantLine: "[REQ] abc GET /healthz",
		},
		{
			name: "response 200",
			emit: func(l observability.Logger) {
				l.Response(ctx, "abc", 200, 3*time.Millisecond, []byte(`{"result":3}`))
			},
			wantLevel: "INFO", wantMsg: "response published",
			wantLine: `[RES] abc 200 3ms {"result":3}`,
		},
		{
			name: "response 400",
			emit: func(l observability.Logger) {
				l.Response(ctx, "abc", 400, time.Millisecond, []byte(`{"error":"division by zero"}`))
			},
			wantLevel: "WARN", wantMsg: "error response",
			wantLine: `[ERR] abc 400 1ms {"error":"division by zero"}`,
		},
		{
			name: "response 500",
			emit: func(l observability.Logger) {
				l.Response(ctx, "abc", 500, 2*time.Millisecond, []byte(`{"error":"internal error"}`))
			},
			wantLevel: "ERROR", wantMsg: "error response",
			wantLine: `[ERR] abc 500 2ms {"error":"internal error"}`,
		},
		{
			name: "panic",
			emit: func(l observability.Logger) {
				l.Panic(ctx, "abc", "boom", []byte("goroutine 1 [running]"))
			},
			wantLevel: "ERROR", wantMsg: "panic recovered",
			wantLine: "[PANIC] abc boom",
		},
		{
			name:      "shutdown",
			emit:      func(l observability.Logger) { l.ServerStopping(ctx, "interrupt") },
			wantLevel: "INFO", wantMsg: "server shutting down",
			wantLine: "[INFO] server shutting down (signal: interrupt)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, s := newLogger(t, defaultOptions())
			tt.emit(logger)

			entry, console := onlyEntry(t, s)
			if entry["level"] != tt.wantLevel || entry["msg"] != tt.wantMsg {
				t.Errorf("level/msg = %v/%v, want %s/%s", entry["level"], entry["msg"], tt.wantLevel, tt.wantMsg)
			}
			if console != tt.wantLine {
				t.Errorf("console = %q, want %q", console, tt.wantLine)
			}
		})
	}
}

func TestResponseIsLoggedExactlyAsReturned(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())
	body := "{\"error\":\"division by zero\"}\n"

	logger.Response(context.Background(), "id-1", 400, time.Millisecond, []byte(body))

	entry, _ := onlyEntry(t, s)
	if entry["response"] != body {
		t.Errorf("response = %q, want %q", entry["response"], body)
	}
	if entry["error"] != "division by zero" {
		t.Errorf("error = %v, want extracted from JSON body", entry["error"])
	}
	if entry["request_id"] != "id-1" || entry["status"] != float64(400) || entry["latency_ms"] != float64(1) {
		t.Errorf("unexpected fields: %v", entry)
	}
}

func TestPanicKeepsStackOnlyInStructuredLog(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())

	logger.Panic(context.Background(), "id-1", "boom", []byte("goroutine 1 [running]\nmain.main()"))

	entry, console := onlyEntry(t, s)
	stack, _ := entry["stack"].(string)
	if entry["panic"] != "boom" || !strings.Contains(stack, "main.main()") {
		t.Errorf("panic/stack = %v / %v", entry["panic"], entry["stack"])
	}
	if strings.Contains(console, "goroutine") {
		t.Errorf("console must not carry the stack trace: %q", console)
	}
}

func TestConsoleLineIsNeverSplitByInjectedNewlines(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())

	logger.Request(context.Background(), "abc", "POST", "/x", []byte("{\n\"a\":1}\r\n[RES] forged 200 0ms {}"))

	_, console := onlyEntry(t, s)
	if strings.ContainsAny(console, "\r\n") {
		t.Errorf("console line contains raw line breaks: %q", console)
	}
	if !strings.HasPrefix(console, "[REQ] abc POST /x ") {
		t.Errorf("console = %q", console)
	}
}
