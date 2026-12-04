package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/view"
)

func TestExampleViewsWithFuncs(t *testing.T) {
	engine, err := NewViewsWith(view.WithFuncs(template.FuncMap{
		"upper": strings.ToUpper,
	}))
	if err != nil {
		t.Fatalf("NewViewsWith: %v", err)
	}

	var output bytes.Buffer
	if err := engine.RenderWriter(&output, "home", map[string]string{
		"Title":     "bracket",
		"Framework": "bracket",
		"Message":   "merhaba",
		"Footer":    "alt bilgi",
	}); err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
	if !strings.Contains(output.String(), "merhaba") {
		t.Fatalf("output = %q", output.String())
	}
}
