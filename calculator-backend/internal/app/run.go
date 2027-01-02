package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

// stopSignal is the cancellation cause recorded when the process receives a signal.
type stopSignal string

func (s stopSignal) Error() string { return "received signal: " + string(s) }

// stopReason names what ended the run: the signal received, or "shutdown" for a plain cancellation.
func stopReason(ctx context.Context) string {
	var sig stopSignal
	if errors.As(context.Cause(ctx), &sig) {
		return string(sig)
	}
	return "shutdown"
}

// Run serves until SIGINT/SIGTERM or a server failure, then shuts down gracefully.
func (a *Application) Run() error {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)
	go func() {
		select {
		case sig := <-sigs:
			cancel(stopSignal(sig.String()))
		case <-ctx.Done():
		}
	}()
	return a.RunContext(ctx)
}

// RunContext serves until ctx is cancelled or the server fails, then shuts down
// within the configured timeout.
func (a *Application) RunContext(ctx context.Context) error {
	ln, err := a.listen(ctx)
	if err != nil {
		return err
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- a.server.Serve(ln) }()
	port := listenPort(ln.Addr(), a.cfg.Port)
	a.log.ServerStarted(ctx, port, a.cfg.ServiceVersion)
	if a.cfg.LogConsole {
		writeBanner(a.out, a.cfg, port)
	}

	select {
	case err := <-serveErr:
		return fmt.Errorf("serving http: %w", err)
	case <-ctx.Done():
	}

	a.log.ServerStopping(ctx, stopReason(ctx))
	if a.cfg.LogConsole {
		writeShutdownMessage(a.out)
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.cfg.ShutdownTimeout)
	defer cancel()
	if err := a.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving http: %w", err)
	}
	return nil
}

// Shutdown stops accepting connections and waits for in-flight requests until ctx expires.
func (a *Application) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutting down http server: %w", err)
	}
	return nil
}

func (a *Application) listen(ctx context.Context) (net.Listener, error) {
	if a.listener != nil {
		return a.listener, nil
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", a.server.Addr)
	if err != nil {
		return nil, fmt.Errorf("listening on %s: %w", a.server.Addr, err)
	}
	return ln, nil
}
