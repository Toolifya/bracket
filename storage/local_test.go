package storage

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLocalLifecycle(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "disk")
	disk, err := NewLocal(root)
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	t.Cleanup(func() { _ = disk.Close() })
	if disk.Dir() != root {
		t.Fatalf("Dir = %q, want %q", disk.Dir(), root)
	}

	if err := disk.Put(ctx, "docs/readme.txt", []byte("merhaba")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	data, err := disk.Get(ctx, "docs/readme.txt")
	if err != nil || string(data) != "merhaba" {
		t.Fatalf("Get = %q, %v", data, err)
	}
	ok, err := disk.Exists(ctx, "docs/readme.txt")
	if err != nil || !ok {
		t.Fatalf("Exists = %v, %v", ok, err)
	}
	ok, err = disk.Exists(ctx, "docs/missing.txt")
	if err != nil || ok {
		t.Fatalf("missing Exists = %v, %v", ok, err)
	}

	if err := disk.Put(ctx, "docs/a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(ctx, "top.txt", []byte("top")); err != nil {
		t.Fatal(err)
	}
	names, err := disk.List(ctx, "docs")
	if err != nil {
		t.Fatalf("List docs: %v", err)
	}
	if got := strings.Join(names, ","); got != "docs/a.txt,docs/readme.txt" {
		t.Fatalf("List docs = %q", got)
	}
	names, err = disk.List(ctx, "")
	if err != nil {
		t.Fatalf("List root: %v", err)
	}
	if got := strings.Join(names, ","); got != "docs/a.txt,docs/readme.txt,top.txt" {
		t.Fatalf("List root = %q", got)
	}
	if names, err := disk.List(ctx, "missing"); err != nil || len(names) != 0 {
		t.Fatalf("List missing = %#v, %v", names, err)
	}

	file, err := disk.Open(ctx, "top.txt")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		t.Fatalf("Stat = %v, %v", info, err)
	}
	_ = file.Close()

	if err := disk.Delete(ctx, "docs/readme.txt"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := disk.Delete(ctx, "docs/readme.txt"); err != nil {
		t.Fatalf("idempotent Delete: %v", err)
	}
	if _, err := disk.Get(ctx, "docs/readme.txt"); err == nil {
		t.Fatal("Get succeeded after Delete")
	}

	if _, err := fs.ReadFile(disk.FS(), "top.txt"); err != nil {
		t.Fatalf("FS ReadFile: %v", err)
	}
}

func TestLocalValidation(t *testing.T) {
	ctx := context.Background()
	disk, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = disk.Close() })

	for _, name := range []string{"", "../secret", "docs/../secret", "/etc/passwd", "a\\b"} {
		if _, err := disk.Get(ctx, name); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("Get(%q) = %v", name, err)
		}
	}
	var nilDisk *Local
	if _, err := nilDisk.Get(ctx, "x"); !errors.Is(err, ErrNilDisk) {
		t.Errorf("nil Get = %v", err)
	}
	if err := disk.Put(nil, "x", nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := disk.Get(canceled, "x"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled = %v", err)
	}
}

func TestLocalSymlinkCannotEscapeRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink privileges")
	}
	ctx := context.Background()
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	disk, err := NewLocal(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = disk.Close() })
	if _, err := disk.Get(ctx, "escape/secret.txt"); err == nil {
		t.Fatal("symlink escaped the disk root")
	}
	if err := disk.Put(ctx, "escape/new.txt", []byte("x")); err == nil {
		t.Fatal("Put followed a symlink outside the disk root")
	}
}
