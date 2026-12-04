package middleware

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func compressKernel(handler http.HandlerFunc) *http.Kernel {
	router := http.NewRouter()
	router.Get("/", handler)
	kernel := http.NewKernel(router)
	kernel.Use(Compress())
	return kernel
}

func serveCompressed(t *testing.T, kernel *http.Kernel, method, accept, rangeHeader string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/", nil)
	if accept != "" {
		request.Header.Set("Accept-Encoding", accept)
	}
	if rangeHeader != "" {
		request.Header.Set("Range", rangeHeader)
	}
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	return recorder
}

func gunzip(t *testing.T, data []byte) string {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	return string(body)
}

func TestCompressJSON(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	if !strings.Contains(recorder.Header().Get("Vary"), "Accept-Encoding") {
		t.Errorf("Vary = %q", recorder.Header().Get("Vary"))
	}
	if body := gunzip(t, recorder.Body.Bytes()); !strings.Contains(body, `"status":"ok"`) {
		t.Fatalf("body = %q", body)
	}
}

func TestCompressRemovesContentLength(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		c.Writer.Header().Set("Content-Length", "16")
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.WriteHeader(http.StatusOK)
		_, err := c.Writer.Write([]byte(`{"status":"ok"}`))
		return err
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	if got := recorder.Header().Get("Content-Length"); got != "" {
		t.Fatalf("Content-Length = %q, want removed", got)
	}
}

func TestCompressNotRequested(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		return c.String(http.StatusOK, "plain")
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	if recorder.Body.String() != "plain" {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestCompressSkipsBinary(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		return c.Bytes(http.StatusOK, "image/png", []byte{1, 2, 3})
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("binary content was compressed: %q", got)
	}
}

func TestCompressSkipsRangeAndHead(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		return c.String(http.StatusOK, "body")
	})
	if got := serveCompressed(t, kernel, http.MethodGet, "gzip", "bytes=0-1").Header().Get("Content-Encoding"); got != "" {
		t.Errorf("range request compressed: %q", got)
	}
	if got := serveCompressed(t, kernel, http.MethodHead, "gzip", "").Header().Get("Content-Encoding"); got != "" {
		t.Errorf("HEAD request compressed: %q", got)
	}
}

func TestCompressNoContent(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if recorder.Code != http.StatusNoContent || recorder.Header().Get("Content-Encoding") != "" {
		t.Fatalf("response = %d, encoding = %q", recorder.Code, recorder.Header().Get("Content-Encoding"))
	}
}

func TestCompressSkipsEventStream(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.WriteHeader(http.StatusOK)
		_, err := c.Writer.Write([]byte("data: hello\n\n"))
		return err
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("event stream was compressed: %q", got)
	}
	if recorder.Body.String() != "data: hello\n\n" {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestCompressSkipsEventStreamHelper(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		stream, err := c.EventStream()
		if err != nil {
			return err
		}
		return stream.Send("hello", "world")
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("event stream was compressed: %q", got)
	}
	if got := recorder.Body.String(); got != "event: hello\ndata: world\n\n" {
		t.Fatalf("body = %q", got)
	}
}

func TestCompressSkipsAlreadyEncoded(t *testing.T) {
	kernel := compressKernel(func(c *http.Context) error {
		c.Writer.Header().Set("Content-Encoding", "br")
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.WriteHeader(http.StatusOK)
		_, err := c.Writer.Write([]byte(`{"a":1}`))
		return err
	})
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if got := recorder.Header().Get("Content-Encoding"); got != "br" {
		t.Fatalf("Content-Encoding = %q", got)
	}
}

func TestCompressPanicResponse(t *testing.T) {
	kernel := compressKernel(func(*http.Context) error { panic("boom") })
	recorder := serveCompressed(t, kernel, http.MethodGet, "gzip", "")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	if body := gunzip(t, recorder.Body.Bytes()); !strings.Contains(body, "500") {
		t.Fatalf("body = %q", body)
	}
}

func TestCompressInvalidLevel(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("invalid level did not panic")
		}
	}()
	CompressWith(CompressConfig{Level: 99})
}

func TestCompressNilContext(t *testing.T) {
	err := Compress()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestParseAcceptEncoding(t *testing.T) {
	parsed := parseAcceptEncoding("gzip;q=0.5, br, *;q=0.1")
	if parsed["gzip"] != 0.5 || parsed["br"] != 1 || parsed["*"] != 0.1 {
		t.Fatalf("parsed = %v", parsed)
	}
	if len(parseAcceptEncoding("")) != 0 {
		t.Fatal("empty header should parse to no tokens")
	}
	if got := parseAcceptEncoding("gzip;q=0.5, gzip;q=1")["gzip"]; got != 0.5 {
		t.Fatalf("duplicate token = %v, want first value", got)
	}
}

func TestNegotiateCompressor(t *testing.T) {
	gzip := Gzip(0)
	deflate := Deflate(0)
	br := xorCodec{name: "br"}

	tests := []struct {
		header    string
		available []Compressor
		want      string
	}{
		{"br", []Compressor{gzip, br}, "br"},
		{"gzip, br", []Compressor{gzip, br}, "gzip"},
		{"br;q=0.5, gzip;q=1", []Compressor{br, gzip}, "gzip"},
		{"*", []Compressor{deflate, br}, "deflate"},
		{"identity", []Compressor{gzip}, ""},
		{"", []Compressor{gzip}, ""},
		{"gzip;q=0, *;q=1", []Compressor{gzip, br}, "br"},
		{"br, gzip", []Compressor{br, gzip}, "br"},
	}
	for _, test := range tests {
		got := negotiateCompressor(test.header, test.available)
		name := ""
		if got != nil {
			name = got.Encoding()
		}
		if name != test.want {
			t.Errorf("negotiate(%q) = %q, want %q", test.header, name, test.want)
		}
	}
}

type xorCodec struct{ name string }

func (c xorCodec) Encoding() string { return c.name }

func (c xorCodec) NewWriter(w io.Writer) (CompressedWriter, error) {
	return &xorWriter{writer: w}, nil
}

type xorWriter struct{ writer io.Writer }

func (x *xorWriter) Write(p []byte) (int, error) {
	buffer := make([]byte, len(p))
	for index, value := range p {
		buffer[index] = value ^ 0x5A
	}
	return x.writer.Write(buffer)
}

func (*xorWriter) Flush() error { return nil }
func (*xorWriter) Close() error { return nil }

func xorDecode(data []byte) string {
	buffer := make([]byte, len(data))
	for index, value := range data {
		buffer[index] = value ^ 0x5A
	}
	return string(buffer)
}

func TestCompressCustomCodec(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	kernel := http.NewKernel(router)
	kernel.Use(CompressWith(CompressConfig{Compressors: []Compressor{xorCodec{name: "x-xor"}}}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "x-xor")
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Content-Encoding"); got != "x-xor" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	if body := xorDecode(recorder.Body.Bytes()); !strings.Contains(body, `"status":"ok"`) {
		t.Fatalf("body = %q", body)
	}
}

func TestCompressDeflate(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	kernel := http.NewKernel(router)
	kernel.Use(CompressWith(CompressConfig{Compressors: []Compressor{Deflate(0)}}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "deflate")
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Content-Encoding"); got != "deflate" {
		t.Fatalf("Content-Encoding = %q", got)
	}
	reader, err := zlib.NewReader(recorder.Body)
	if err != nil {
		t.Fatalf("zlib.NewReader: %v", err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("deflate read: %v", err)
	}
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("body = %q", body)
	}
}
