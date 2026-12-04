package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGenerateBindings(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":   "module demo\n\ngo 1.24\n",
		"input.go": "package demo\n\ntype CreateUser struct {\n\tName string `form:\"name\"`\n}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "bind_gen.go")); err != nil {
		t.Fatalf("generated form binding missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "1 form type") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	source := "package demo\n\ntype CreateUser struct {\n\tName string `form:\"name\"`\n\tAge  int    `form:\"age\"`\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "input.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "bind_gen.go is out of date") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "generated") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	if err := os.WriteFile(filepath.Join(dir, "input.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "bind_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("form binding was not removed: %v", err)
	}
	if !strings.Contains(stdout.String(), "removed") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
