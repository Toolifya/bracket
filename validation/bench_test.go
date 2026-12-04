package validation

import "testing"

func BenchmarkLength(b *testing.B) {
	value := "merhaba dünya"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if Length(value) == 0 {
			b.Fatal("zero length")
		}
	}
}

func BenchmarkEmail(b *testing.B) {
	value := "ada@example.com"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !Email(value) {
			b.Fatal("invalid email")
		}
	}
}
