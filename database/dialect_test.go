package database

import "testing"

func TestDialectPlaceholders(t *testing.T) {
	cases := []struct {
		name    string
		dialect Dialect
		first   string
		second  string
	}{
		{"question", Question{}, "?", "?"},
		{"dollar", Dollar{}, "$1", "$2"},
		{"backtick", Backtick{}, "?", "?"},
		{"bracket", Bracket{}, "@p1", "@p2"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.dialect.Placeholder(1); got != testCase.first {
				t.Errorf("Placeholder(1) = %q, want %q", got, testCase.first)
			}
			if got := testCase.dialect.Placeholder(2); got != testCase.second {
				t.Errorf("Placeholder(2) = %q, want %q", got, testCase.second)
			}
		})
	}
}

func TestDialectQuoteEscapes(t *testing.T) {
	cases := []struct {
		name    string
		dialect Dialect
		input   string
		want    string
	}{
		{"question", Question{}, `a"b`, `"a""b"`},
		{"dollar", Dollar{}, `a"b`, `"a""b"`},
		{"backtick", Backtick{}, "a`b", "`a``b`"},
		{"bracket", Bracket{}, "a]b", "[a]]b]"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.dialect.Quote(testCase.input); got != testCase.want {
				t.Errorf("Quote(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestRebindDialects(t *testing.T) {
	query := "SELECT * FROM t WHERE a = ? AND b = ?"
	cases := []struct {
		dialect Dialect
		want    string
	}{
		{Question{}, "SELECT * FROM t WHERE a = ? AND b = ?"},
		{Backtick{}, "SELECT * FROM t WHERE a = ? AND b = ?"},
		{Dollar{}, "SELECT * FROM t WHERE a = $1 AND b = $2"},
		{Bracket{}, "SELECT * FROM t WHERE a = @p1 AND b = @p2"},
	}
	for _, testCase := range cases {
		if got := Rebind(query, testCase.dialect); got != testCase.want {
			t.Errorf("Rebind(%T) = %q, want %q", testCase.dialect, got, testCase.want)
		}
	}
}

func TestDialectFromEnv(t *testing.T) {
	cases := map[string]Dialect{
		"":          Question{},
		"sqlite":    Question{},
		"mysql":     Backtick{},
		"backtick":  Backtick{},
		"postgres":  Dollar{},
		"dollar":    Dollar{},
		"sqlserver": Bracket{},
		"mssql":     Bracket{},
	}
	for value, want := range cases {
		got, err := dialectFromEnv(value)
		if err != nil {
			t.Fatalf("dialectFromEnv(%q): %v", value, err)
		}
		if got != want {
			t.Errorf("dialectFromEnv(%q) = %T, want %T", value, got, want)
		}
	}
	if _, err := dialectFromEnv("oracle"); err == nil {
		t.Fatal("dialectFromEnv(oracle) succeeded, want error")
	}
}
