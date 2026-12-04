package http

import "testing"

func TestPathFor(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		params  []string
		want    string
	}{
		{"root", "/", nil, "/"},
		{"static", "/health", nil, "/health"},
		{"param", "/users/{id}", []string{"42"}, "/users/42"},
		{"escaped param", "/users/{id}", []string{"a/b c"}, "/users/a%2Fb%20c"},
		{"multiple params", "/users/{id}/posts/{post}", []string{"42", "hello"}, "/users/42/posts/hello"},
		{"catch all", "/files/{path...}", []string{"a/b c.txt"}, "/files/a/b%20c.txt"},
		{"catch all trims slashes", "/files/{path...}", []string{"/a/b/"}, "/files/a/b"},
		{"empty catch all", "/files/{path...}", []string{""}, "/files/"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := PathFor(test.pattern, test.params...); got != test.want {
				t.Fatalf("PathFor(%q, %v) = %q, want %q", test.pattern, test.params, got, test.want)
			}
		})
	}
}

func TestPathForPanics(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		params  []string
	}{
		{"invalid pattern", "users", nil},
		{"missing parameter", "/users/{id}", nil},
		{"extra parameter", "/health", []string{"x"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("PathFor did not panic")
				}
			}()
			PathFor(test.pattern, test.params...)
		})
	}
}
