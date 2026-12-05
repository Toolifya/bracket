package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGenerateModels(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"model.go": "package demo\n\n" +
			"//bracket:model\n" +
			"type User struct {\n" +
			"\tID     int    `db:\"id\"`\n" +
			"\tName   string `db:\"name\"`\n" +
			"\tSecret string `db:\"-\"`\n" +
			"}\n",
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
	content, err := os.ReadFile(filepath.Join(dir, "models_gen.go"))
	if err != nil {
		t.Fatalf("models_gen.go: %v", err)
	}
	text := string(content)
	for _, want := range []string{
		`const UserColumns = "id,name"`,
		"func ScanUser(rows *sql.Rows) (*User, error)",
		"&value.ID, &value.Name",
		"func ScanUserSlice(rows *sql.Rows) ([]User, error)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("models_gen.go missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Secret") {
		t.Error("db:- field was included in the generated scan")
	}

	build := exec.Command("go", "build", "model.go", "models_gen.go")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestRunGenerateModelEmbeddedField(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"model.go": "package demo\n\n" +
			"type Base struct { ID int }\n\n" +
			"//bracket:model\n" +
			"type User struct {\n" +
			"\tBase\n" +
			"\tName string\n" +
			"}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "named fields") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
