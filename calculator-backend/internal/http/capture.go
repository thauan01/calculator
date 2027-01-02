package httpapi

import (
	"bytes"
	"net/http"
)

// maxCapturedBytes bounds the memory used to keep a response body for logging.
// The logger then truncates what it publishes to observability.MaxBodyBytes.
const maxCapturedBytes = 64 << 10

// captureWriter records what is sent to the client (status, size and a bounded
// copy of the body) without changing it.
type captureWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	size        int
	body        bytes.Buffer
}

func newCaptureWriter(w http.ResponseWriter) *captureWriter {
	return &captureWriter{ResponseWriter: w, status: http.StatusOK}
}

func (c *captureWriter) WriteHeader(status int) {
	if !c.wroteHeader {
		c.status, c.wroteHeader = status, true
	}
	c.ResponseWriter.WriteHeader(status)
}

func (c *captureWriter) Write(p []byte) (int, error) {
	c.wroteHeader = true
	n, err := c.ResponseWriter.Write(p)
	c.size += n
	if room := maxCapturedBytes - c.body.Len(); room > 0 {
		c.body.Write(p[:min(n, room)])
	}
	return n, err
}

// Flush keeps streaming responses working when the underlying writer supports it.
func (c *captureWriter) Flush() {
	c.wroteHeader = true
	_ = http.NewResponseController(c.ResponseWriter).Flush()
}

// Unwrap lets http.ResponseController reach the original writer.
func (c *captureWriter) Unwrap() http.ResponseWriter { return c.ResponseWriter }
