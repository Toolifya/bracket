package database

import "testing"

func TestRebind(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		dialect Dialect
		want    string
	}{
		{"question passes through", "SELECT * FROM users WHERE id = ?", Question{}, "SELECT * FROM users WHERE id = ?"},
		{"nil dialect defaults to question", "SELECT ?", nil, "SELECT ?"},
		{"backtick passes through", "SELECT \x60why?\x60, ?", Backtick{}, "SELECT \x60why?\x60, ?"},
		{"dollar positions", "SELECT * FROM users WHERE id = ? AND name = ?", Dollar{}, "SELECT * FROM users WHERE id = $1 AND name = $2"},
		{"bracket positions", "SELECT * FROM users WHERE id = ? AND name = ?", Bracket{}, "SELECT * FROM users WHERE id = @p1 AND name = @p2"},
		{"single quoted question", "SELECT 'why?', ?", Dollar{}, "SELECT 'why?', $1"},
		{"double quoted question", "SELECT \x22why?\x22, ?", Dollar{}, "SELECT \x22why?\x22, $1"},
		{"backtick quoted question", "SELECT \x60why?\x60, ?", Dollar{}, "SELECT \x60why?\x60, $1"},
		{"escaped quote", "SELECT 'it''s ?', ?", Dollar{}, "SELECT 'it''s ?', $1"},
		{"line comment", "SELECT ? -- why?\n, ?", Dollar{}, "SELECT $1 -- why?\n, $2"},
		{"block comment", "SELECT ? /* why? */, ?", Dollar{}, "SELECT $1 /* why? */, $2"},
		{"unterminated quote", "SELECT 'why?", Dollar{}, "SELECT 'why?"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Rebind(testCase.query, testCase.dialect); got != testCase.want {
				t.Errorf("Rebind() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestPlaceholderCount(t *testing.T) {
	cases := []struct {
		query string
		want  int
	}{
		{"", 0},
		{"id = ?", 1},
		{"id = ? AND role = ?", 2},
		{"'?' \x22?\x22 \x60?\x60", 0},
		{"-- ?\n?", 1},
		{"/* ? */ ?", 1},
		{"'it''s ?' ?", 1},
	}

	for _, testCase := range cases {
		if got := placeholderCount(testCase.query); got != testCase.want {
			t.Errorf("placeholderCount(%q) = %d, want %d", testCase.query, got, testCase.want)
		}
	}
}
