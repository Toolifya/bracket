package middleware

import "testing"

func BenchmarkNegotiateCompressor(b *testing.B) {
	compressors := []Compressor{Gzip(0), Deflate(0)}
	header := "gzip, deflate, br;q=0.8"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := negotiateCompressor(header, compressors); got == nil {
			b.Fatal("no compressor selected")
		}
	}
}
