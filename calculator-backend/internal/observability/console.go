package observability

import (
	"fmt"
	"log/slog"
	"strings"
	"unicode"
)

// field is one flattened key/value pair used to render console lines.
type field struct {
	key   string
	value string
}

// flatten appends a to out, expanding groups into dotted keys and masking
// sensitive values.
func flatten(out []field, prefix string, a slog.Attr) []field {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return out
	}
	if a.Value.Kind() == slog.KindGroup {
		groupPrefix := prefix
		if a.Key != "" {
			groupPrefix += a.Key + "."
		}
		for _, child := range a.Value.Group() {
			out = flatten(out, groupPrefix, child)
		}
		return out
	}
	value := a.Value.String()
	if IsSensitiveKey(a.Key) {
		value = RedactedValue
	}
	return append(out, field{key: prefix + a.Key, value: value})
}

func lookup(fields []field, key string) string {
	for i := len(fields) - 1; i >= 0; i-- {
		if fields[i].key == key {
			return oneLine(fields[i].value)
		}
	}
	return ""
}

// formatConsole renders the human-readable line of a record. Known events use
// the fixed formats of the spec; any other entry falls back to a generic line,
// so no entry is ever left without a console equivalent.
func formatConsole(level slog.Level, msg string, f []field) string {
	id := lookup(f, keyRequestID)
	switch lookup(f, keyEvent) {
	case eventServerStarted:
		return fmt.Sprintf("[INFO] server started on :%s", lookup(f, keyPort))
	case eventServerStopping:
		return fmt.Sprintf("[INFO] server shutting down (signal: %s)", lookup(f, keySignal))
	case eventRequest:
		return join("[REQ]", id, lookup(f, keyMethod), lookup(f, keyPath), lookup(f, keyBody))
	case eventResponse:
		return join("[RES]", id, lookup(f, keyStatus), lookup(f, keyLatency)+"ms", lookup(f, keyResponse))
	case eventErrorResponse:
		return join("[ERR]", id, lookup(f, keyStatus), lookup(f, keyLatency)+"ms", lookup(f, keyResponse))
	case eventPanic:
		return join("[PANIC]", id, lookup(f, keyPanic))
	}
	return genericLine(level, msg, f)
}

func genericLine(level slog.Level, msg string, f []field) string {
	parts := []string{"[" + level.String() + "]", oneLine(msg)}
	for _, kv := range f {
		parts = append(parts, kv.key+"="+oneLine(kv.value))
	}
	return join(parts...)
}

func join(parts ...string) string {
	kept := parts[:0:0]
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}

// oneLine keeps a value on a single console line: surrounding whitespace is
// trimmed and control characters are escaped, so a body cannot forge log lines.
func oneLine(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case unicode.IsControl(r):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
