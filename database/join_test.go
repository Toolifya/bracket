package database

import (
	"errors"
	"strings"
	"testing"
)

func TestSelectJoin(t *testing.T) {
	assertBuild(t,
		Select("users.id", "posts.title").From("users").
			Join("posts", "posts.user_id", "users.id").
			WhereEq("users.active", true),
		"SELECT users.id, posts.title FROM users JOIN posts ON posts.user_id = users.id WHERE (users.active = ?)", true)
}

func TestSelectLeftJoinGroupHaving(t *testing.T) {
	assertBuild(t,
		SelectRaw("users.id", "COUNT(posts.id)").From("users").
			LeftJoin("posts", "posts.user_id", "users.id").
			GroupBy("users.id").
			Having("COUNT(posts.id) > ?", 3).
			OrderBy("users.id").
			Limit(10),
		"SELECT users.id, COUNT(posts.id) FROM users LEFT JOIN posts ON posts.user_id = users.id GROUP BY users.id HAVING (COUNT(posts.id) > ?) ORDER BY users.id ASC LIMIT ?", 3, 10)
}

func TestSelectMultipleJoins(t *testing.T) {
	assertBuild(t,
		Table("users").
			Join("posts", "posts.user_id", "users.id").
			LeftJoin("comments", "comments.post_id", "posts.id"),
		"SELECT * FROM users JOIN posts ON posts.user_id = users.id LEFT JOIN comments ON comments.post_id = posts.id")
}

func TestSelectRawColumns(t *testing.T) {
	assertBuild(t, SelectRaw("COUNT(*)").From("users"), "SELECT COUNT(*) FROM users")
	assertBuild(t, Select("id").From("users").RawColumns("COUNT(*)"), "SELECT COUNT(*) FROM users")
	assertBuild(t, SelectRaw("COUNT(*)").From("users").Columns("id"), "SELECT id FROM users")
}

func TestSelectJoinValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *SelectBuilder
		wantErr string
	}{
		{"empty join table", Table("users").Join("", "a", "b"), "join table is empty"},
		{"invalid join table", Table("users").Join("posts; DROP", "a", "b"), ""},
		{"invalid join left", Table("users").Join("posts", "a; DROP", "b"), ""},
		{"invalid join right", Table("users").Join("posts", "a", "b; DROP"), ""},
		{"invalid group column", Table("users").GroupBy("id; DROP"), ""},
		{"having arg mismatch", Table("users").Having("COUNT(*) > ?"), "placeholders"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, _, err := testCase.builder.Build()
			if err == nil {
				t.Fatal("Build succeeded, want error")
			}
			if testCase.wantErr == "" {
				if !errors.Is(err, ErrInvalidIdentifier) {
					t.Fatalf("error = %v, want ErrInvalidIdentifier", err)
				}
				return
			}
			if !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, testCase.wantErr)
			}
		})
	}
}
