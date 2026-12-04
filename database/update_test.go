package database

import (
	"errors"
	"strings"
	"testing"
)

func TestUpdateBuild(t *testing.T) {
	assertBuild(t,
		Update("users").
			Set("name", "Ada").
			Set("active", true).
			WhereEq("id", 7).
			WhereIn("role", "admin", "owner"),
		"UPDATE users SET name = ?, active = ? WHERE (id = ?) AND (role IN (?, ?))",
		"Ada", true, 7, "admin", "owner")
}

func TestUpdateAllRequiresOptIn(t *testing.T) {
	_, _, err := Update("users").Set("active", false).Build()
	if !errors.Is(err, ErrNoCondition) {
		t.Fatalf("error = %v, want ErrNoCondition", err)
	}

	assertBuild(t,
		Update("users").Set("active", false).All(),
		"UPDATE users SET active = ?", false)
}

func TestUpdateValidation(t *testing.T) {
	cases := []struct {
		name    string
		builder *UpdateBuilder
		wantErr error
	}{
		{"no table", Update("").Set("name", "Ada"), errors.New("requires a table")},
		{"invalid table", Update("users; DROP").Set("name", "Ada"), ErrInvalidIdentifier},
		{"no assignments", Update("users").WhereEq("id", 1), errors.New("at least one assignment")},
		{"invalid column", Update("users").Set("name; DROP", "Ada"), ErrInvalidIdentifier},
		{"invalid where column", Update("users").Set("name", "Ada").WhereEq("id; DROP", 1), ErrInvalidIdentifier},
		{"where mismatch", Update("users").Set("name", "Ada").Where("id = ?"), errors.New("placeholders")},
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
