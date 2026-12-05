package database

import "testing"

const rebindBenchQuery = "SELECT * FROM users WHERE id = ? AND role = ? AND active = ?"

func BenchmarkRebindQuestion(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := Rebind(rebindBenchQuery, Question{}); got != rebindBenchQuery {
			b.Fatal(got)
		}
	}
}

func BenchmarkRebindBacktick(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := Rebind(rebindBenchQuery, Backtick{}); got != rebindBenchQuery {
			b.Fatal(got)
		}
	}
}

func BenchmarkRebindDollar(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Rebind(rebindBenchQuery, Dollar{})
	}
}
