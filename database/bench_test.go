package database

import "testing"

func BenchmarkSelectBuildSimple(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := Select("id", "name").From("users").WhereEq("id", 42).Build(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSelectBuildJoin(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := SelectRaw("users.id", "COUNT(posts.id)").
			From("users").
			LeftJoin("posts", "posts.user_id", "users.id").
			GroupBy("users.id").
			Having("COUNT(posts.id) > ?", 3).
			OrderByDesc("users.id").
			Limit(20).
			Build()
		if err != nil {
			b.Fatal(err)
		}
	}
}
