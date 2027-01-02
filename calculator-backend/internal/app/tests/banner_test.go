package tests

import (
	"bytes"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"calculator-backend/internal/app"
	"calculator-backend/internal/config"
)

// runAndStop starts the app on an ephemeral port, stops it, and returns what it printed and the port.
func runAndStop(t *testing.T, cfg config.Config) (output string, port string) {
	t.Helper()
	ln := listenEphemeral(t)
	var out bytes.Buffer
	a := app.New(cfg, app.WithListener(ln), app.WithLogger(quietLogger()), app.WithOutput(&out))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.RunContext(ctx) }()

	// Wait until the server answers, which happens after the banner is written.
	get(t, "http://"+ln.Addr().String()+"/healthz", nil)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RunContext() error = %v", err)
		}
	case <-time.After(waitTimeout):
		t.Fatal("RunContext did not return")
	}

	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split address: %v", err)
	}
	return out.String(), port
}

func TestStartupBannerShowsPortAndEndpoints(t *testing.T) {
	cfg := testConfig(t, "http://localhost:5173")
	cfg.ServiceVersion = "9.9.9"

	out, port := runAndStop(t, cfg)

	for _, want := range []string{
		"🚀",
		"Calculator API is up and running!",
		"Port:      " + port,
		"http://localhost:" + port,
		"POST http://localhost:" + port + "/api/v1/calculate",
		"GET  http://localhost:" + port + "/healthz",
		"Docs:      http://localhost:" + port + "/docs\n",
		"9.9.9",
		"http://localhost:5173",
		"Ctrl+C",
		"Shutting down gracefully",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}

func TestStartupBannerExplainsEmptyCORS(t *testing.T) {
	out, _ := runAndStop(t, testConfig(t))

	if !strings.Contains(out, "set CORS_ALLOWED_ORIGINS") {
		t.Errorf("output does not explain how to enable CORS:\n%s", out)
	}
}

func TestConsoleMessagesCanBeDisabled(t *testing.T) {
	cfg := testConfig(t)
	cfg.LogConsole = false

	out, _ := runAndStop(t, cfg)

	if out != "" {
		t.Errorf("output = %q, want empty when LogConsole is false", out)
	}
}
