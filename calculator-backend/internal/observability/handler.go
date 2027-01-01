package observability

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
)

const timestampLayout = "2006-01-02T15:04:05.000Z"

// NewHandler returns the handler behind every log call. It is the single point
// that guarantees "every structured entry has a console mirror": Handle writes
// the JSON entry and the console line from the same record, and no other code
// path writes to either output. A nil console writer or Options.Console=false
// turns only the mirror off.
func NewHandler(structured, console io.Writer, opts Options) slog.Handler {
	opts = opts.withDefaults()
	jsonHandler := slog.NewJSONHandler(structured, &slog.HandlerOptions{
		Level:       opts.Level,
		ReplaceAttr: replaceAttr,
	}).WithAttrs([]slog.Attr{slog.Group("service",
		slog.String("name", opts.ServiceName),
		slog.String("version", opts.ServiceVersion),
		slog.String("environment", opts.Environment),
	)})

	h := &mirrorHandler{structured: jsonHandler, level: opts.Level}
	if opts.Console && console != nil {
		h.console = &consoleSink{w: console}
	}
	return h
}

// replaceAttr shapes the JSON entry: timestamp in UTC ISO-8601, and redaction
// of sensitive attributes.
func replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch a.Key {
		case slog.TimeKey:
			return slog.String("timestamp", a.Value.Time().UTC().Format(timestampLayout))
		case slog.LevelKey:
			return slog.String(slog.LevelKey, strings.ToUpper(a.Value.String()))
		}
	}
	if a.Value.Kind() != slog.KindGroup && IsSensitiveKey(a.Key) {
		return slog.String(a.Key, RedactedValue)
	}
	return a
}

type consoleSink struct {
	mu sync.Mutex
	w  io.Writer
}

func (c *consoleSink) writeLine(line string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := io.WriteString(c.w, line+"\n")
	return err
}

type mirrorHandler struct {
	structured slog.Handler
	console    *consoleSink // nil when the mirror is disabled
	level      slog.Level
	prefix     string  // dotted group path applied to console fields
	preset     []field // attributes added through WithAttrs
}

func (h *mirrorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *mirrorHandler) Handle(ctx context.Context, r slog.Record) error {
	err := h.structured.Handle(ctx, r)
	if h.console == nil {
		return err
	}
	line := formatConsole(r.Level, r.Message, h.fields(r))
	return errors.Join(err, h.console.writeLine(line))
}

func (h *mirrorHandler) fields(r slog.Record) []field {
	out := append([]field(nil), h.preset...)
	r.Attrs(func(a slog.Attr) bool {
		out = flatten(out, h.prefix, a)
		return true
	})
	return out
}

func (h *mirrorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.structured = h.structured.WithAttrs(attrs)
	clone.preset = append([]field(nil), h.preset...)
	for _, a := range attrs {
		clone.preset = flatten(clone.preset, h.prefix, a)
	}
	return &clone
}

func (h *mirrorHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.structured = h.structured.WithGroup(name)
	clone.prefix = h.prefix + name + "."
	return &clone
}
