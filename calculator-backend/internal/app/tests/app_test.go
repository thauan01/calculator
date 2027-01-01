package tests

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"calculator-backend/internal/app"
	"calculator-backend/internal/config"
)

const waitTimeout = 5 * time.Second

func testConfig(t *testing.T, origins ...string) config.Config {
	t.Helper()
	cfg, err := config.Load(func(string) string { return "" })
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	cfg.CORSAllowedOrigins = origins
	cfg.ShutdownTimeout = time.Second
	return cfg
}

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func listenEphemeral(t *testing.T) net.Listener {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return ln
}

// start runs the application and returns its base URL, a stop func and the channel carrying RunContext's result.
func start(t *testing.T, cfg config.Config) (baseURL string, stop func(), done <-chan error) {
	t.Helper()
	ln := listenEphemeral(t)
	a := app.New(cfg, app.WithListener(ln), app.WithLogger(quietLogger()))

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- a.RunContext(ctx) }()
	t.Cleanup(cancel)

	return "http://" + ln.Addr().String(), cancel, result
}

type response struct {
	status int
	header http.Header
	body   string
}

func get(t *testing.T, url string, headers map[string]string) response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: strings.TrimSpace(string(body))}
}

func TestRunServesAndShutsDownGracefully(t *testing.T) {
	baseURL, stop, done := start(t, testConfig(t))

	resp := get(t, baseURL+"/healthz", nil)
	if resp.status != http.StatusOK || resp.body != `{"status":"healthy"}` {
		t.Fatalf("healthz = %d %s, want 200 healthy", resp.status, resp.body)
	}

	stop()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("RunContext() error = %v, want nil", err)
		}
	case <-time.After(waitTimeout):
		t.Fatal("RunContext did not return after cancellation")
	}
}

func TestRunStopsAcceptingConnectionsAfterShutdown(t *testing.T) {
	baseURL, stop, done := start(t, testConfig(t))
	get(t, baseURL+"/healthz", nil)

	stop()
	if err := <-done; err != nil {
		t.Fatalf("RunContext() error = %v, want nil", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, baseURL+"/healthz", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if resp, err := http.DefaultClient.Do(req); err == nil {
		_ = resp.Body.Close()
		t.Error("request succeeded after shutdown, want connection error")
	}
}

func TestApplicationAppliesConfiguredCORS(t *testing.T) {
	baseURL, _, _ := start(t, testConfig(t, "http://localhost:5173"))

	allowed := get(t, baseURL+"/healthz", map[string]string{"Origin": "http://localhost:5173"})
	if got := allowed.header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("allowed origin header = %q", got)
	}

	blocked := get(t, baseURL+"/healthz", map[string]string{"Origin": "http://evil.example"})
	if got := blocked.header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("blocked origin header = %q, want empty", got)
	}
}

func TestRunListensOnConfiguredPort(t *testing.T) {
	probe := listenEphemeral(t)
	tcpAddr, ok := probe.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listener address is %T, want *net.TCPAddr", probe.Addr())
	}
	port := tcpAddr.Port
	_ = probe.Close()

	cfg := testConfig(t)
	cfg.Port = port
	a := app.New(cfg, app.WithLogger(quietLogger()))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.RunContext(ctx) }()

	url := "http://127.0.0.1:" + strconv.Itoa(port) + "/healthz"
	deadline := time.Now().Add(waitTimeout)
	for {
		if resp, err := tryGet(url); err == nil {
			if resp != http.StatusOK {
				t.Errorf("status = %d, want 200", resp)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not start listening on the configured port")
		}
		time.Sleep(20 * time.Millisecond)
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("RunContext() error = %v, want nil", err)
	}
}

func tryGet(url string) (int, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

func TestRunReturnsServeFailure(t *testing.T) {
	ln := listenEphemeral(t)
	_ = ln.Close()
	a := app.New(testConfig(t), app.WithListener(ln), app.WithLogger(quietLogger()))

	err := a.RunContext(context.Background())

	if err == nil || errors.Is(err, http.ErrServerClosed) {
		t.Errorf("RunContext() error = %v, want a serve failure", err)
	}
}

func TestNewApplicationRejectsInvalidEnvironment(t *testing.T) {
	t.Setenv("PORT", "abc")

	_, err := app.NewApplication()

	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Errorf("NewApplication() error = %v, want ErrInvalidConfig", err)
	}
}
