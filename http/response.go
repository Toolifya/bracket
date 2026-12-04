package http

import (
	"bufio"
	"errors"
	"net"
	stdhttp "net/http"
)

// ResponseWriter records the status and body size while forwarding writes to
// the standard library writer.
type ResponseWriter struct {
	stdhttp.ResponseWriter

	status int
	bytes  int
	wrote  bool
}

// NewResponseWriter wraps w.
func NewResponseWriter(w stdhttp.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{ResponseWriter: w}
}

// WriteHeader records and forwards the first status code only.
func (w *ResponseWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.status = status
	w.wrote = true
	w.ResponseWriter.WriteHeader(status)
}

// Write forwards the body and records its size.
func (w *ResponseWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(stdhttp.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytes += n
	return n, err
}

// Status returns the status code, or 200 if no header has been written yet.
func (w *ResponseWriter) Status() int {
	if w.status == 0 {
		return stdhttp.StatusOK
	}
	return w.status
}

// Bytes returns the number of body bytes written.
func (w *ResponseWriter) Bytes() int {
	return w.bytes
}

// Wrote reports whether a status code has been sent.
func (w *ResponseWriter) Wrote() bool {
	return w.wrote
}

// Flush sends buffered data when the underlying writer supports flushing.
func (w *ResponseWriter) Flush() {
	if !w.wrote {
		w.WriteHeader(stdhttp.StatusOK)
	}
	if f, ok := w.ResponseWriter.(stdhttp.Flusher); ok {
		f.Flush()
	}
}

// Hijack takes over the underlying connection for protocols such as WebSocket.
// The response is marked as started with 101 Switching Protocols so later
// error handling does not write to the hijacked connection.
func (w *ResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if w == nil || w.ResponseWriter == nil {
		return nil, nil, errors.New("http: nil response writer")
	}
	conn, readWriter, err := stdhttp.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	w.status = stdhttp.StatusSwitchingProtocols
	w.wrote = true
	return conn, readWriter, nil
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (w *ResponseWriter) Unwrap() stdhttp.ResponseWriter {
	return w.ResponseWriter
}
