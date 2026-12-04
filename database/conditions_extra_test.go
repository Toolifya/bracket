package database

import (
	"errors"
	"testing"
)

func TestSelectComparisonHelpers(t *testing.T) {
	assertBuild(t,
		Table("items").
			WhereNe("status", "deleted").
			WhereGt("score", 10).
			WhereGte("level", 2).
			WhereLt("price", 100).
			WhereLte("stock", 0),
		"SELECT * FROM items WHERE (status <> ?) AND (score > ?) AND (level >= ?) AND (price < ?) AND (stock <= ?)",
		"deleted", 10, 2, 100, 0)
}

func TestWhereContainsEscapesWildcards(t *testing.T) {
	assertBuild(t,
		Table("anime").WhereContains("title", "50%_off!"),
		`SELECT * FROM anime WHERE (title LIKE ? ESCAPE '!')`,
		`%50!%!_off!!%`)
}

func TestWhereContainsInvalidColumn(t *testing.T) {
	_, _, err := Table("anime").WhereContains("title; DROP", "x").Build()
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("error = %v, want ErrInvalidIdentifier", err)
	}
}
