package database

import (
	"errors"
	"strings"
	"testing"
)

func TestInsertBuildOneRow(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("name", "email").Values("Ada", "ada@example.com"),
		"INSERT INTO users (name, email) VALUES (?, ?)",
		"Ada", "ada@example.com")
}

func TestInsertBuildManyRows(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("name", "age").
			Values("Ada", 36).
			Values("Grace", 45),
		"INSERT INTO users (name, age) VALUES (?, ?), (?, ?)",
		"Ada", 36, "Grace", 45)
}

func TestInsertAlias(t *testing.T) {
	assertBuild(t, Insert("users").Columns("id").Values(1), "INSERT INTO users (id) VALUES (?)", 1)
}

func TestInsertValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *InsertBuilder
		wantErr error
	}{
		{"no table", InsertInto("").Columns("id").Values(1), errors.New("requires a table")},
		{"invalid table", InsertInto("users; DROP").Columns("id").Values(1), ErrInvalidIdentifier},
		{"no columns", InsertInto("users").Values(1), errors.New("at least one column")},
		{"invalid column", InsertInto("users").Columns("id; DROP").Values(1), ErrInvalidIdentifier},
		{"no rows", InsertInto("users").Columns("id"), errors.New("at least one row")},
		{"row mismatch", InsertInto("users").Columns("id", "name").Values(1), errors.New("column count")},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, _, err := testCase.builder.Build()
			if err == nil {
				t.Fatal("Build succeeded, want error")
			}
			if errors.Is(testCase.wantErr, ErrInvalidIdentifier) {
				if !errors.Is(err, ErrInvalidIdentifier) {
					t.Fatalf("error = %v, want ErrInvalidIdentifier", err)
				}
				return
			}
			if !strings.Contains(err.Error(), testCase.wantErr.Error()) {
				t.Fatalf("error = %v, want containing %q", err, testCase.wantErr)
			}
		})
	}
}
