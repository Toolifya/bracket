package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func BenchmarkNewRequestID(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := newRequestID(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkNewRequestIDUnbuffered measures the previous per-request approach:
// allocate a buffer, call crypto/rand for every id, then encode it.
func BenchmarkNewRequestIDUnbuffered(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buffer := make([]byte, requestIDBytes)
		if _, err := rand.Read(buffer); err != nil {
			b.Fatal(err)
		}
		_ = base64.RawURLEncoding.EncodeToString(buffer)
	}
}
