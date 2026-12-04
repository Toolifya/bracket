package http

import (
	"bufio"
	"net"
	stdhttp "net/http"
	"testing"
)

type hijackWriter struct {
	header stdhttp.Header
	conn   net.Conn
	reader *bufio.ReadWriter
}

func (w *hijackWriter) Header() stdhttp.Header { return w.header }

func (w *hijackWriter) Write(p []byte) (int, error) { return len(p), nil }

func (w *hijackWriter) WriteHeader(int) {}

func (w *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.conn, w.reader, nil
}

func TestResponseWriterHijack(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	writer := &hijackWriter{
		header: make(stdhttp.Header),
		conn:   server,
		reader: bufio.NewReadWriter(bufio.NewReader(server), bufio.NewWriter(server)),
	}
	response := NewResponseWriter(writer)

	conn, readWriter, err := response.Hijack()
	if err != nil {
		t.Fatalf("Hijack: %v", err)
	}
	if conn != server || readWriter != writer.reader {
		t.Fatal("Hijack returned the wrong connection")
	}
	if !response.Wrote() || response.Status() != StatusSwitchingProtocols {
		t.Fatalf("response = wrote %v status %d", response.Wrote(), response.Status())
	}
}

func TestResponseWriterHijackNil(t *testing.T) {
	var response *ResponseWriter
	if _, _, err := response.Hijack(); err == nil {
		t.Fatal("nil response writer hijacked")
	}
	if _, _, err := NewResponseWriter(nil).Hijack(); err == nil {
		t.Fatal("nil underlying writer hijacked")
	}
}
