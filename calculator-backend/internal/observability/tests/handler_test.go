package tests

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"calculator-backend/internal/observability"
)

func newSlog(opts observability.Options) (*slog.Logger, *sinks) {
	s := &sinks{}
	return slog.New(observability.NewHandler(&s.structured, &s.console, opts)), s
}

func TestEveryStructuredEntryHasConsoleMirror(t *testing.T) {
	logger, s := newSlog(defaultOptions())
	scoped := logger.With("component", "db").WithGroup("g")

	logger.Debug("debug entry")
	logger.Info("info entry", "k", "v")
	logger.Warn("warn entry")
	logger.Error("error entry", slog.Group("ctx", "a", 1))
	scoped.Info("scoped entry", "x", 2)

	structured, console := lines(&s.structured), lines(&s.console)
	if len(structured) != 5 || len(console) != len(structured) {
		t.Fatalf("structured=%d console=%d, want 5 each\n%s", len(structured), len(console), s.console.String())
	}
	want := []string{
		"[DEBUG] debug entry",
		"[INFO] info entry k=v",
		"[WARN] warn entry",
		"[ERROR] error entry ctx.a=1",
		"[INFO] scoped entry component=db g.x=2",
	}
	for i, line := range console {
		if line != want[i] {
			t.Errorf("console[%d] = %q, want %q", i, line, want[i])
		}
	}
}

func TestLogConsoleFalseRemovesOnlyTheConsole(t *testing.T) {
	opts := defaultOptions()
	opts.Console = false
	logger, s := newLogger(t, opts)

	logger.ServerStarted(context.Background(), 8080, "dev")

	if s.console.Len() != 0 {
		t.Errorf("console must be silent, got %q", s.console.String())
	}
	if n := len(lines(&s.structured)); n != 1 {
		t.Errorf("structured lines = %d, want 1", n)
	}
}

func TestNilConsoleWriterDisablesMirror(t *testing.T) {
	var structured bytes.Buffer
	logger := slog.New(observability.NewHandler(&structured, nil, defaultOptions()))

	logger.Info("still works")

	if structured.Len() == 0 {
		t.Error("structured output missing")
	}
}

func TestLevelControlsBothOutputs(t *testing.T) {
	tests := []struct {
		level slog.Level
		want  []string
	}{
		{slog.LevelDebug, []string{"DEBUG", "INFO", "WARN", "ERROR"}},
		{slog.LevelInfo, []string{"INFO", "WARN", "ERROR"}},
		{slog.LevelWarn, []string{"WARN", "ERROR"}},
		{slog.LevelError, []string{"ERROR"}},
	}
	for _, tt := range tests {
		t.Run(tt.level.String(), func(t *testing.T) {
			opts := defaultOptions()
			opts.Level = tt.level
			logger, s := newSlog(opts)

			logger.Debug("m")
			logger.Info("m")
			logger.Warn("m")
			logger.Error("m")

			structured, console := lines(&s.structured), lines(&s.console)
			if len(structured) != len(tt.want) || len(console) != len(tt.want) {
				t.Fatalf("structured=%d console=%d, want %d", len(structured), len(console), len(tt.want))
			}
			for i, level := range tt.want {
				if got := decode(t, structured[i])["level"]; got != level {
					t.Errorf("structured[%d] level = %v, want %s", i, got, level)
				}
				if !strings.HasPrefix(console[i], "["+level+"]") {
					t.Errorf("console[%d] = %q, want prefix [%s]", i, console[i], level)
				}
			}
		})
	}
}

func TestConcurrentLoggingKeepsLinesIntact(t *testing.T) {
	logger, s := newLogger(t, defaultOptions())
	const workers, each = 8, 50

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				logger.Response(context.Background(), "id", 200, 0, []byte(`{"result":1}`))
			}
		}()
	}
	wg.Wait()

	structured, console := lines(&s.structured), lines(&s.console)
	if len(structured) != workers*each || len(console) != workers*each {
		t.Fatalf("structured=%d console=%d, want %d", len(structured), len(console), workers*each)
	}
	for _, line := range console {
		if line != `[RES] id 200 0ms {"result":1}` {
			t.Fatalf("corrupted console line: %q", line)
		}
	}
}
