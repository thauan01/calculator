package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

// Event names stored under keyEvent; the console mirror picks its line format from them.
const (
	eventServerStarted  = "server_started"
	eventServerStopping = "server_stopping"
	eventRequest        = "request"
	eventResponse       = "response"
	eventErrorResponse  = "error_response"
	eventPanic          = "panic"
)

// Attribute keys shared by the structured entries and the console formatter.
const (
	keyEvent     = "event"
	keyRequestID = "request_id"
	keyMethod    = "method"
	keyPath      = "path"
	keyBody      = "body"
	keyStatus    = "status"
	keyLatency   = "latency_ms"
	keyResponse  = "response"
	keyError     = "error"
	keyPanic     = "panic"
	keyStack     = "stack"
	keyPort      = "port"
	keyVersion   = "version"
	keySignal    = "signal"
)

const (
	statusClientError = 400
	statusServerError = 500
)

func (l *eventLogger) ServerStarted(ctx context.Context, port int, version string) {
	l.log.LogAttrs(ctx, slog.LevelInfo, "server started",
		slog.String(keyEvent, eventServerStarted),
		slog.Int(keyPort, port),
		slog.String(keyVersion, version))
}

func (l *eventLogger) ServerStopping(ctx context.Context, signal string) {
	l.log.LogAttrs(ctx, slog.LevelInfo, "server shutting down",
		slog.String(keyEvent, eventServerStopping),
		slog.String(keySignal, signal))
}

func (l *eventLogger) Request(ctx context.Context, id, method, path string, body []byte) {
	l.log.LogAttrs(ctx, successLevel(ctx), "request received",
		slog.String(keyEvent, eventRequest),
		slog.String(keyRequestID, id),
		slog.String(keyMethod, method),
		slog.String(keyPath, path),
		slog.String(keyBody, Truncate(string(body), MaxBodyBytes)))
}

func (l *eventLogger) Response(ctx context.Context, id string, status int, latency time.Duration, body []byte) {
	level, event, msg := successLevel(ctx), eventResponse, "response published"
	switch {
	case status >= statusServerError:
		level, event, msg = slog.LevelError, eventErrorResponse, "error response"
	case status >= statusClientError:
		level, event, msg = slog.LevelWarn, eventErrorResponse, "error response"
	}

	attrs := []slog.Attr{
		slog.String(keyEvent, event),
		slog.String(keyRequestID, id),
		slog.Int(keyStatus, status),
		slog.Int64(keyLatency, latency.Milliseconds()),
	}
	if event == eventErrorResponse {
		if text := errorMessage(body); text != "" {
			attrs = append(attrs, slog.String(keyError, text))
		}
	}
	attrs = append(attrs, slog.String(keyResponse, Truncate(string(body), MaxBodyBytes)))
	l.log.LogAttrs(ctx, level, msg, attrs...)
}

func (l *eventLogger) Panic(ctx context.Context, id string, recovered any, stack []byte) {
	l.log.LogAttrs(ctx, slog.LevelError, "panic recovered",
		slog.String(keyEvent, eventPanic),
		slog.String(keyRequestID, id),
		slog.String(keyPanic, fmt.Sprint(recovered)),
		slog.String(keyStack, string(stack)))
}

// errorMessage extracts the "error" field of the API's JSON error body.
func errorMessage(body []byte) string {
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}
	return payload.Error
}
