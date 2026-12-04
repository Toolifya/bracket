package database

import (
	"errors"
	"strings"
	"testing"
)

func TestDeleteBuild(t *testing.T) {
	assertBuild(t,
		DeleteFrom("users").WhereEq("id", 7).WhereIn("role", "guest", "spam"),
		"DELETE FROM users WHERE (id = ?) AND (role IN (?, ?))",
		7, "guest", "spam")
}

func TestDeleteAllRequiresOptIn(t *testing.T) {
	_, _, err := DeleteFrom("users").Build()
	if !errors.Is(err, ErrNoCondition) {
		t.Fatalf("error = %v, want ErrNoCondition", err)
	}

	assertBuild(t, DeleteFrom("users").All(), "DELETE FROM users")
}

func TestDeleteAlias(t *testing.T) {
	assertBuild(t, Delete("users").WhereEq("id", 1), "DELETE FROM users WHERE (id = ?)", 1)
}

func TestDeleteValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *DeleteBuilder
		wantErr error
	}{
		{"no table", DeleteFrom("").WhereEq("id", 1), errors.New("requires a table")},
		{"invalid table", DeleteFrom("users; DROP").WhereEq("id", 1), ErrInvalidIdentifier},
		{"invalid where column", DeleteFrom("users").WhereEq("id; DROP", 1), ErrInvalidIdentifier},
		{"where mismatch", DeleteFrom("users").Where("id = ?"), errors.New("placeholders")},
		{"blank where", DeleteFrom("users").Where(" "), errors.New("where condition is empty")},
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
