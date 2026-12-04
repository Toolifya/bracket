package routepattern

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input         string
		wantPath      string
		wantSignature string
		want          []Segment
	}{
		{"/", "/", "/", nil},
		{"/health/", "/health", "/health", []Segment{{Kind: Static, Value: "health"}}},
		{"/users/{id}", "/users/{id}", "/users/{}", []Segment{
			{Kind: Static, Value: "users"},
			{Kind: Param, Value: "id"},
		}},
		{"/files/{path...}", "/files/{path...}", "/files/{...}", []Segment{
			{Kind: Static, Value: "files"},
			{Kind: CatchAll, Value: "path"},
		}},
	}

	for _, test := range tests {
		got, err := Parse(test.input)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", test.input, err)
		}
		if got.Path != test.wantPath {
			t.Errorf("Parse(%q).Path = %q, want %q", test.input, got.Path, test.wantPath)
		}
		if got.Signature != test.wantSignature {
			t.Errorf("Parse(%q).Signature = %q, want %q", test.input, got.Signature, test.wantSignature)
		}
		if !reflect.DeepEqual(got.Segments, test.want) {
			t.Errorf("Parse(%q).Segments = %#v, want %#v", test.input, got.Segments, test.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	inputs := []string{
		"",
		"health",
		"/health//x",
		"/users/{",
		"/users/{id",
		"/users/{id}/{id}",
		"/files/{path...}/x",
		"/files/{...}",
		"/files/{path...",
		"/a/../b",
		"/a?x=1",
		"/a#frag",
		"/users/{id}bar",
		"/users/{bad-name}",
	}

	for _, input := range inputs {
		if _, err := Parse(input); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", input)
		}
	}
}
