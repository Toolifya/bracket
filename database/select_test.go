package database

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func assertBuild(t *testing.T, builder Builder, wantQuery string, wantArgs ...any) {
	t.Helper()
	query, args, err := builder.Build()
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	if query != wantQuery {
		t.Errorf("query = %q, want %q", query, wantQuery)
	}
	if len(wantArgs) == 0 && len(args) == 0 {
		return
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestSelectBuild(t *testing.T) {
	assertBuild(t,
		Select("id", "name").From("users").WhereEq("id", 42),
		"SELECT id, name FROM users WHERE (id = ?)", 42)
}

func TestSelectBuildAllClauses(t *testing.T) {
	builder := Select("*").From("users").
		Where("role = ?", "admin").
		WhereIn("id", 1, 2, 3).
		WhereNull("deleted_at").
		WhereNotNull("email").
		OrderBy("name").
		OrderByDesc("id").
		Limit(10).
		Offset(20)

	assertBuild(t, builder,
		"SELECT * FROM users WHERE (role = ?) AND (id IN (?, ?, ?)) AND (deleted_at IS NULL) AND (email IS NOT NULL) ORDER BY name ASC, id DESC LIMIT ? OFFSET ?",
		"admin", 1, 2, 3, 10, 20)
}

func TestSelectDefaultsToAllColumns(t *testing.T) {
	assertBuild(t, Table("users"), "SELECT * FROM users")
	assertBuild(t, Table("users").Columns("users.*"), "SELECT users.* FROM users")
}

func TestSelectWhereInEmptyMatchesNothing(t *testing.T) {
	assertBuild(t, Table("users").WhereIn("id"), "SELECT * FROM users WHERE (1 = 0)")
}

func TestSelectValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *SelectBuilder
		wantErr error
	}{
		{"no table", Select("id"), errors.New("select requires a table")},
		{"blank table", Table("   "), errors.New("select requires a table")},
		{"negative limit", Table("users").Limit(-1), errors.New("limit cannot be negative")},
		{"negative offset", Table("users").Limit(1).Offset(-1), errors.New("offset cannot be negative")},
		{"offset without limit", Table("users").Offset(1), errors.New("offset requires a limit")},
		{"blank where", Table("users").Where("  "), errors.New("where condition is empty")},
		{"where arg mismatch", Table("users").Where("id = ?"), errors.New("placeholders")},
		{"extra where args", Table("users").Where("id = 1", 2), errors.New("placeholders")},
		{"empty column", Table("users").Columns(""), ErrInvalidIdentifier},
		{"invalid column", Table("users").Columns("id; DROP"), ErrInvalidIdentifier},
		{"invalid order column", Table("users").OrderBy("name DESC"), ErrInvalidIdentifier},
		{"invalid table", Table("users; DROP"), ErrInvalidIdentifier},
		{"digit-leading table", Table("1users"), ErrInvalidIdentifier},
		{"digit-leading column", Table("users").Columns("1id"), ErrInvalidIdentifier},
		{"invalid where column", Table("users").WhereEq("id; DROP", 1), ErrInvalidIdentifier},
		{"invalid where in column", Table("users").WhereIn("id; DROP", 1), ErrInvalidIdentifier},
		{"invalid where null column", Table("users").WhereNull("id; DROP"), ErrInvalidIdentifier},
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

func TestSelectQuoteProtectsPlaceholderCount(t *testing.T) {
	assertBuild(t,
		Table("users").Where("note = 'why?' AND id = ?", 7),
		"SELECT * FROM users WHERE (note = 'why?' AND id = ?)", 7)
}
