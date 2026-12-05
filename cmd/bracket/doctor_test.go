package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDoctor(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"app.go": "package demo\n\n//bracket:route GET / -> Home\nfunc Home() {}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"doctor", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale project exit = %d, stdout = %q", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "out of date") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("generate exit = %d, stderr = %q", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"doctor", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("healthy project exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "up to date") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunDoctorMissingGoMod(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"doctor", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout.String(), "go.mod") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
