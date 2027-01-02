package app

import (
	"fmt"
	"io"
	"net"
	"strings"

	"calculator-backend/internal/config"
)

// writeBanner prints the human-friendly startup message in a single write.
func writeBanner(w io.Writer, cfg config.Config, port int) {
	base := fmt.Sprintf("http://localhost:%d", port)

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("  🚀  Calculator API is up and running!\n")
	b.WriteString("\n")
	fmt.Fprintf(&b, "  🌐  Port:      %d\n", port)
	fmt.Fprintf(&b, "  ➜   Local:     %s\n", base)
	fmt.Fprintf(&b, "  ➜   Calculate: POST %s/api/v1/calculate\n", base)
	fmt.Fprintf(&b, "  ➜   Health:    GET  %s/healthz\n", base)
	fmt.Fprintf(&b, "  📖  Docs:      %s/docs\n", base)
	b.WriteString("\n")
	fmt.Fprintf(&b, "  🔖  Version:   %s\n", cfg.ServiceVersion)
	fmt.Fprintf(&b, "  🔓  CORS:      %s\n", describeOrigins(cfg.CORSAllowedOrigins))
	b.WriteString("\n")
	b.WriteString("  ⏹️   Press Ctrl+C to stop\n")
	b.WriteString("\n")

	_, _ = io.WriteString(w, b.String())
}

func writeShutdownMessage(w io.Writer) {
	_, _ = io.WriteString(w, "\n  👋  Shutting down gracefully... see you soon!\n\n")
}

func describeOrigins(origins []string) string {
	if len(origins) == 0 {
		return "no cross-origin access (set CORS_ALLOWED_ORIGINS)"
	}
	return strings.Join(origins, ", ")
}

// listenPort reports the port actually bound, which differs from the configured
// one when an injected listener uses an ephemeral port.
func listenPort(addr net.Addr, fallback int) int {
	if tcp, ok := addr.(*net.TCPAddr); ok {
		return tcp.Port
	}
	return fallback
}
