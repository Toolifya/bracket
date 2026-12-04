package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewServeCommand(t *testing.T) {
	dir := t.TempDir()
	command := newServeCommand(context.Background(), dir, "127.0.0.1:9000")

	if command.Dir != dir {
		t.Errorf("Dir = %q, want %q", command.Dir, dir)
	}
	if got := strings.Join(command.Args, " "); got != "go run ." {
		t.Errorf("Args = %q", got)
	}
	if command.Cancel == nil {
		t.Error("Cancel is nil")
	}

	var addr, bracketAddr bool
	for _, env := range command.Env {
		if env == "ADDR=127.0.0.1:9000" {
			addr = true
		}
		if env == "BRACKET_ADDR=127.0.0.1:9000" {
			bracketAddr = true
		}
	}
	if !addr || !bracketAddr {
		t.Errorf("env = %v, want ADDR and BRACKET_ADDR", command.Env)
	}
}

func TestRunServeInvalidDir(t *testing.T) {
	var stdout, stderr bytes.Buffer
	target := filepath.Join(t.TempDir(), "missing")
	if code := runServe([]string{target}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "not a directory") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
