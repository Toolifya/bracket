package middleware

import (
	"bufio"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"io"
	"net"
	stdhttp "net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/Toolifya/bracket/http"
)

// CompressedWriter is the writer returned by a Compressor. It must implement
// io.WriteCloser and expose Flush.
type CompressedWriter interface {
	io.WriteCloser
	Flush() error
}

// Compressor is a response compression codec. bracket does not import any
// codec library: applications can adapt a third-party encoder (for example
// Brotli) by implementing this interface, keeping the framework dependency
// free.
type Compressor interface {
	// Encoding is the Content-Encoding token, for example "gzip" or "br".
	Encoding() string
	// NewWriter wraps w with a compressing writer. The returned writer is
	// closed exactly once by the middleware.
	NewWriter(w io.Writer) (CompressedWriter, error)
}

// CompressConfig configures Compress.
type CompressConfig struct {
	// Level is the gzip level used by the default compressor. Zero uses
	// gzip.DefaultCompression. It is ignored when Compressors is set.
	Level int
	// Compressors lists codecs to negotiate in server preference order. Empty
	// uses gzip.
	Compressors []Compressor
	// Types lists content type prefixes to compress. Empty uses a text/JSON/JS
	// /XML/SVG default set.
	Types []string
}

var defaultCompressibleTypes = []string{
	"text/",
	"application/json",
	"application/javascript",
	"application/xml",
	"application/xhtml+xml",
	"image/svg+xml",
	"application/manifest+json",
	"application/wasm",
}

// Gzip returns the built-in gzip compressor. A level of zero uses
// gzip.DefaultCompression. Returned writers are pooled across requests.
func Gzip(level int) Compressor { return &gzipCompressor{level: level} }

// Deflate returns the built-in deflate (zlib) compressor. A level of zero uses
// zlib.DefaultCompression. Returned writers are pooled across requests.
func Deflate(level int) Compressor { return &deflateCompressor{level: level} }

// Compress compresses responses with gzip when the client accepts it.
func Compress() http.Middleware {
	return CompressWith(CompressConfig{})
}

// CompressWith is Compress with explicit configuration.
func CompressWith(config CompressConfig) http.Middleware {
	compressors := config.Compressors
	if len(compressors) == 0 {
		level := config.Level
		if level == 0 {
			level = gzip.DefaultCompression
		}
		if level < gzip.HuffmanOnly || level > gzip.BestCompression {
			panic("middleware: invalid compression level")
		}
		compressors = []Compressor{Gzip(level)}
	}
	compressors = append([]Compressor(nil), compressors...)
	types := append([]string(nil), config.Types...)

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil || c.Writer == nil {
				return http.Internal("middleware: request context is missing")
			}
			if c.Request.Method == http.MethodHead ||
				c.Request.Header.Get("Range") != "" ||
				c.Writer.Header().Get("Content-Encoding") != "" {
				return next(c)
			}
			compressor := negotiateCompressor(c.Request.Header.Get("Accept-Encoding"), compressors)
			if compressor == nil {
				return next(c)
			}

			appendVary(c.Writer.Header(), "Accept-Encoding")
			wrapped := &compressWriter{writer: c.Writer, compressor: compressor, types: types}
			c.Writer = http.NewResponseWriter(wrapped)
			c.OnFinish(wrapped.close)
			return next(c)
		}
	}
}

type gzipCompressor struct {
	level int
	pool  sync.Pool
}

func (*gzipCompressor) Encoding() string { return "gzip" }

func (g *gzipCompressor) NewWriter(w io.Writer) (CompressedWriter, error) {
	level := g.level
	if level == 0 {
		level = gzip.DefaultCompression
	}
	if level < gzip.HuffmanOnly || level > gzip.BestCompression {
		return nil, errors.New("middleware: invalid gzip level")
	}
	if value := g.pool.Get(); value != nil {
		writer := value.(*gzip.Writer)
		writer.Reset(w)
		return &pooledGzip{writer: writer, pool: &g.pool}, nil
	}
	writer, err := gzip.NewWriterLevel(w, level)
	if err != nil {
		return nil, err
	}
	return &pooledGzip{writer: writer, pool: &g.pool}, nil
}

type pooledGzip struct {
	writer *gzip.Writer
	pool   *sync.Pool
	closed bool
}

func (p *pooledGzip) Write(data []byte) (int, error) { return p.writer.Write(data) }
func (p *pooledGzip) Flush() error                   { return p.writer.Flush() }

func (p *pooledGzip) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	err := p.writer.Close()
	p.writer.Reset(io.Discard)
	p.pool.Put(p.writer)
	return err
}

type deflateCompressor struct {
	level int
	pool  sync.Pool
}

func (*deflateCompressor) Encoding() string { return "deflate" }

func (d *deflateCompressor) NewWriter(w io.Writer) (CompressedWriter, error) {
	level := d.level
	if level == 0 {
		level = zlib.DefaultCompression
	}
	if level < zlib.HuffmanOnly || level > zlib.BestCompression {
		return nil, errors.New("middleware: invalid deflate level")
	}
	if value := d.pool.Get(); value != nil {
		writer := value.(*zlib.Writer)
		writer.Reset(w)
		return &pooledDeflate{writer: writer, pool: &d.pool}, nil
	}
	writer, err := zlib.NewWriterLevel(w, level)
	if err != nil {
		return nil, err
	}
	return &pooledDeflate{writer: writer, pool: &d.pool}, nil
}

type pooledDeflate struct {
	writer *zlib.Writer
	pool   *sync.Pool
	closed bool
}

func (p *pooledDeflate) Write(data []byte) (int, error) { return p.writer.Write(data) }
func (p *pooledDeflate) Flush() error                   { return p.writer.Flush() }

func (p *pooledDeflate) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	err := p.writer.Close()
	p.writer.Reset(io.Discard)
	p.pool.Put(p.writer)
	return err
}

type compressWriter struct {
	writer     stdhttp.ResponseWriter
	compressor Compressor
	types      []string

	status      int
	wroteHeader bool
	decided     bool
	closed      bool
	encoder     CompressedWriter
}

func (w *compressWriter) Header() stdhttp.Header { return w.writer.Header() }

func (w *compressWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	w.wroteHeader = true
}

func (w *compressWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(stdhttp.StatusOK)
	}
	if !w.decided {
		w.decide(p)
	}
	if w.encoder != nil {
		return w.encoder.Write(p)
	}
	return w.writer.Write(p)
}

func (w *compressWriter) decide(sample []byte) {
	w.decided = true
	if !w.shouldCompress(sample) {
		w.writer.WriteHeader(w.statusOrDefault())
		return
	}
	encoder, err := w.compressor.NewWriter(w.writer)
	if err != nil {
		w.writer.WriteHeader(w.statusOrDefault())
		return
	}
	header := w.writer.Header()
	header.Set("Content-Encoding", w.compressor.Encoding())
	header.Del("Content-Length")
	w.encoder = encoder
	w.writer.WriteHeader(w.statusOrDefault())
}

func (w *compressWriter) shouldCompress(sample []byte) bool {
	status := w.statusOrDefault()
	if status == stdhttp.StatusNoContent || status == stdhttp.StatusNotModified || status == stdhttp.StatusPartialContent {
		return false
	}
	if w.writer.Header().Get("Content-Encoding") != "" {
		return false
	}
	contentType := w.writer.Header().Get("Content-Type")
	if contentType == "" && len(sample) > 0 {
		contentType = stdhttp.DetectContentType(sample)
		w.writer.Header().Set("Content-Type", contentType)
	}
	return compressible(contentType, w.types)
}

func (w *compressWriter) statusOrDefault() int {
	if w.status == 0 {
		return stdhttp.StatusOK
	}
	return w.status
}

// Flush implements http.Flusher. Streaming responses without a known content
// type (for example SSE) are not compressed.
func (w *compressWriter) Flush() {
	if !w.wroteHeader {
		w.WriteHeader(stdhttp.StatusOK)
	}
	if !w.decided {
		w.decide(nil)
	}
	if w.encoder != nil {
		_ = w.encoder.Flush()
	}
	if flusher, ok := w.writer.(stdhttp.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack disables compression and delegates to the underlying writer.
func (w *compressWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.writer.(stdhttp.Hijacker)
	if !ok {
		return nil, nil, errors.New("middleware: underlying writer does not support hijacking")
	}
	w.decided = true
	return hijacker.Hijack()
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (w *compressWriter) Unwrap() stdhttp.ResponseWriter { return w.writer }

func (w *compressWriter) close() error {
	if w == nil || w.closed {
		return nil
	}
	w.closed = true
	if !w.decided {
		w.writer.WriteHeader(w.statusOrDefault())
		return nil
	}
	if w.encoder != nil {
		return w.encoder.Close()
	}
	return nil
}

// negotiateCompressor picks the server-preferred codec with the highest client
// quality value. It returns nil when no codec is acceptable.
func negotiateCompressor(header string, compressors []Compressor) Compressor {
	if len(compressors) == 0 {
		return nil
	}
	accepted := parseAcceptEncoding(header)
	if len(accepted) == 0 {
		return nil
	}
	wildcard, hasWildcard := accepted["*"]
	var best Compressor
	bestQuality := 0.0
	for _, compressor := range compressors {
		if compressor == nil {
			continue
		}
		quality, ok := accepted[strings.ToLower(compressor.Encoding())]
		if !ok {
			if !hasWildcard {
				continue
			}
			quality = wildcard
		}
		if quality <= 0 || quality <= bestQuality {
			continue
		}
		best = compressor
		bestQuality = quality
	}
	return best
}

// parseAcceptEncoding returns encoding -> quality. The first value wins for
// duplicate tokens.
func parseAcceptEncoding(header string) map[string]float64 {
	result := make(map[string]float64)
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, params, _ := strings.Cut(part, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		quality := 1.0
		for _, parameter := range strings.Split(params, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
				continue
			}
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
				quality = parsed
			}
		}
		if _, exists := result[name]; !exists {
			result[name] = quality
		}
	}
	return result
}

func compressible(contentType string, types []string) bool {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	if contentType == "" || strings.HasPrefix(contentType, "text/event-stream") {
		return false
	}
	list := types
	if len(list) == 0 {
		list = defaultCompressibleTypes
	}
	for _, prefix := range list {
		if strings.HasPrefix(contentType, strings.ToLower(prefix)) {
			return true
		}
	}
	return false
}
