package database

import (
	"errors"
	"strings"
	"testing"
)

func TestSelectDistinct(t *testing.T) {
	assertBuild(t,
		Select("role").Distinct().From("users"),
		"SELECT DISTINCT role FROM users")
}

func TestSelectCTE(t *testing.T) {
	assertBuild(t,
		Select("id").From("active").
			With("active", "SELECT id FROM users WHERE active = ?", true),
		"WITH active AS (SELECT id FROM users WHERE active = ?) SELECT id FROM active",
		true)
}

func TestSelectMultipleCTEsKeepArgumentOrder(t *testing.T) {
	assertBuild(t,
		Table("a").
			With("x", "SELECT ? AS v", 1).
			With("y", "SELECT ? AS v", 2).
			WhereEq("id", 3),
		"WITH x AS (SELECT ? AS v), y AS (SELECT ? AS v) SELECT * FROM a WHERE (id = ?)",
		1, 2, 3)
}

func TestSelectUnion(t *testing.T) {
	assertBuild(t,
		Select("id").From("a").Union("SELECT id FROM b WHERE id > ?", 10),
		"SELECT id FROM a UNION SELECT id FROM b WHERE id > ?",
		10)
}

func TestSelectUnionAllWithOrderAndLimit(t *testing.T) {
	assertBuild(t,
		Select("id").From("a").UnionAll("SELECT id FROM b").OrderBy("id").Limit(5),
		"SELECT id FROM a UNION ALL SELECT id FROM b ORDER BY id ASC LIMIT ?",
		5)
}

func TestSelectRightAndFullJoin(t *testing.T) {
	assertBuild(t,
		Select("a.id").From("a").RightJoin("b", "a.id", "b.a_id"),
		"SELECT a.id FROM a RIGHT JOIN b ON a.id = b.a_id")
	assertBuild(t,
		Select("a.id").From("a").FullJoin("b", "a.id", "b.a_id"),
		"SELECT a.id FROM a FULL JOIN b ON a.id = b.a_id")
}

func TestSelectPredicates(t *testing.T) {
	assertBuild(t,
		Table("users").
			WhereNotIn("id", 1, 2).
			WhereBetween("age", 18, 65).
			WhereNotBetween("score", 0, 10).
			WhereLike("name", "A%").
			WhereNotLike("email", "%@example.com"),
		"SELECT * FROM users WHERE (id NOT IN (?, ?)) AND (age BETWEEN ? AND ?) AND (score NOT BETWEEN ? AND ?) AND (name LIKE ?) AND (email NOT LIKE ?)",
		1, 2, 18, 65, 0, 10, "A%", "%@example.com")
}

func TestSelectNotInEmptyMatchesEverything(t *testing.T) {
	assertBuild(t, Table("users").WhereNotIn("id"), "SELECT * FROM users WHERE (1 = 1)")
}

func TestSelectLocking(t *testing.T) {
	assertBuild(t, Table("users").WhereEq("id", 1).ForUpdate(),
		"SELECT * FROM users WHERE (id = ?) FOR UPDATE", 1)
	assertBuild(t, Table("users").WhereEq("id", 1).ForShare(),
		"SELECT * FROM users WHERE (id = ?) FOR SHARE", 1)
}

func TestSelectFeatureValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *SelectBuilder
		wantErr error
	}{
		{"invalid cte name", Table("a").With("x; DROP", "SELECT 1"), ErrInvalidIdentifier},
		{"empty cte query", Table("a").With("x", " "), errors.New("cte query is empty")},
		{"cte arg mismatch", Table("a").With("x", "SELECT ?", 1, 2), errors.New("placeholder and argument mismatch")},
		{"empty union query", Table("a").Union(" "), errors.New("union query is empty")},
		{"union arg mismatch", Table("a").Union("SELECT ?"), errors.New("placeholder and argument mismatch")},
		{"invalid not in column", Table("a").WhereNotIn("id; DROP", 1), ErrInvalidIdentifier},
		{"invalid between column", Table("a").WhereBetween("id; DROP", 1, 2), ErrInvalidIdentifier},
		{"invalid like column", Table("a").WhereLike("id; DROP", "x"), ErrInvalidIdentifier},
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

func TestInsertOnConflictDoUpdateExpr(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("id", "name").Values(1, "Ada").
			OnConflict("id").DoUpdate("name", Expr("excluded.name")),
		"INSERT INTO users (id, name) VALUES (?, ?) ON CONFLICT (id) DO UPDATE SET name = excluded.name",
		1, "Ada")
}

func TestInsertOnConflictDoUpdateBound(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("id", "name").Values(1, "Ada").
			OnConflict("id").DoUpdate("name", "Bob"),
		"INSERT INTO users (id, name) VALUES (?, ?) ON CONFLICT (id) DO UPDATE SET name = ?",
		1, "Ada", "Bob")
}

func TestInsertDoNothing(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("id").Values(1).OnConflict("id").DoNothing(),
		"INSERT INTO users (id) VALUES (?) ON CONFLICT (id) DO NOTHING", 1)
	assertBuild(t,
		InsertInto("users").Columns("id").Values(1).DoNothing(),
		"INSERT INTO users (id) VALUES (?) ON CONFLICT DO NOTHING", 1)
}

func TestInsertOnDuplicateKey(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("id", "name").Values(1, "Ada").
			OnDuplicateKey("name", Expr("VALUES(name)")),
		"INSERT INTO users (id, name) VALUES (?, ?) ON DUPLICATE KEY UPDATE name = VALUES(name)",
		1, "Ada")
}

func TestInsertReturning(t *testing.T) {
	assertBuild(t,
		InsertInto("users").Columns("id").Values(1).Returning("id", "created_at"),
		"INSERT INTO users (id) VALUES (?) RETURNING id, created_at", 1)
}

func TestInsertFeatureValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *InsertBuilder
		wantErr error
	}{
		{"invalid conflict column", InsertInto("u").Columns("id").Values(1).OnConflict("id; DROP").DoNothing(), ErrInvalidIdentifier},
		{"invalid update column", InsertInto("u").Columns("id").Values(1).OnConflict("id").DoUpdate("x; DROP", 1), ErrInvalidIdentifier},
		{"invalid returning column", InsertInto("u").Columns("id").Values(1).Returning("x; DROP"), ErrInvalidIdentifier},
		{"do update without conflict", InsertInto("u").Columns("id").Values(1).DoUpdate("name", "x"), errors.New("requires OnConflict")},
		{"do nothing with update", InsertInto("u").Columns("id").Values(1).OnConflict("id").DoUpdate("name", "x").DoNothing(), errors.New("cannot combine DoNothing")},
		{"two upsert styles", InsertInto("u").Columns("id").Values(1).OnConflict("id").DoUpdate("name", "x").OnDuplicateKey("name", "y"), errors.New("cannot combine OnConflict")},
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

func TestUpdateExpressionsAndReturning(t *testing.T) {
	assertBuild(t,
		Update("counters").
			Set("name", Expr("upper(name)")).
			Increment("hits", 2).
			WhereEq("id", 1).
			Returning("hits"),
		"UPDATE counters SET name = upper(name), hits = hits + ? WHERE (id = ?) RETURNING hits",
		2, 1)
}

func TestUpdateDecrementAndPredicates(t *testing.T) {
	assertBuild(t,
		Update("users").Decrement("score", 5).
			WhereNotIn("role", "guest").
			WhereBetween("age", 18, 65),
		"UPDATE users SET score = score - ? WHERE (role NOT IN (?)) AND (age BETWEEN ? AND ?)",
		5, "guest", 18, 65)
}

func TestDeleteReturningAndPredicates(t *testing.T) {
	assertBuild(t,
		DeleteFrom("sessions").WhereBetween("expires_at", 1, 2).Returning("id"),
		"DELETE FROM sessions WHERE (expires_at BETWEEN ? AND ?) RETURNING id", 1, 2)
}

func TestUpdateDeleteFeatureValidation(t *testing.T) {
	if _, _, err := Update("u").Set("a", 1).All().Returning("x; DROP").Build(); !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("update returning error = %v", err)
	}
	if _, _, err := DeleteFrom("u").All().Returning("x; DROP").Build(); !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("delete returning error = %v", err)
	}
}

func TestUpdateRejectsColumnInjection(t *testing.T) {
	builders := []*UpdateBuilder{
		Update("users").Set("name = 'pwned', admin", 1).WhereEq("id", 7),
		Update("users").Set("name = admin", 1).WhereEq("id", 7),
		Update("users").Increment("hits = 0, admin", 1).WhereEq("id", 7),
		Update("users").Decrement("hits = 0, admin", 1).WhereEq("id", 7),
	}
	for _, builder := range builders {
		if _, _, err := builder.Build(); !errors.Is(err, ErrInvalidIdentifier) {
			t.Fatalf("Build error = %v, want ErrInvalidIdentifier", err)
		}
	}
}

func TestUpdateDottedColumn(t *testing.T) {
	assertBuild(t,
		Update("users").Set("users.name", "Ada").WhereEq("id", 1),
		"UPDATE users SET users.name = ? WHERE (id = ?)",
		"Ada", 1)
}
