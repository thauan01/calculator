package observability

import (
	"context"
	"log/slog"
)

type routineKey struct{}

// Routine marks ctx so that successful traffic logged with it (for example
// health probes) is published at DEBUG instead of INFO. Errors keep their
// WARN/ERROR level, so a failing probe is still visible. Because the level is
// decided before the handler runs, both outputs stay in sync.
func Routine(ctx context.Context) context.Context {
	return context.WithValue(ctx, routineKey{}, true)
}

func isRoutine(ctx context.Context) bool {
	routine, _ := ctx.Value(routineKey{}).(bool)
	return routine
}

// successLevel is the level of a non-error entry: DEBUG for routine traffic, INFO otherwise.
func successLevel(ctx context.Context) slog.Level {
	if isRoutine(ctx) {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}
