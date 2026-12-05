package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNewRejectsInvalidModule(t *testing.T) {
	target := filepath.Join(t.TempDir(), "demo")
	var stdout, stderr bytes.Buffer
	code := run([]string{"new", "-module", "bad path", target}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid module path") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
