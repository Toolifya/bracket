package load

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	base := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
	}
	for name, content := range files {
		base[name] = content
	}
	for name, content := range base {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadAndTypeCheck(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"demo.go": `package demo

type Greeter struct {
	Message string
}

func NewGreeter() *Greeter {
	return &Greeter{Message: "hi"}
}
`,
	})

	pkg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if pkg.Name != "demo" {
		t.Fatalf("package name = %q", pkg.Name)
	}
	if err := pkg.EnsureTypes(); err != nil {
		t.Fatalf("EnsureTypes error: %v", err)
	}
	if pkg.ImportPath != "demo" {
		t.Fatalf("import path = %q", pkg.ImportPath)
	}
	if len(pkg.TypeErrors) != 0 {
		t.Fatalf("type errors: %v", pkg.TypeErrors)
	}
	if object := pkg.Types().Scope().Lookup("NewGreeter"); object == nil {
		t.Fatal("NewGreeter not found in type scope")
	}
}

func TestLoadExcludesGeneratedFiles(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"demo.go": `package demo

func Home() {}
`,
		"routes_gen.go": `package demo

func Generated() {
	missing()
}
`,
	})

	pkg, err := Load(dir, "routes_gen.go")
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if len(pkg.Files) != 1 {
		t.Fatalf("files = %d, want 1", len(pkg.Files))
	}
	if err := pkg.EnsureTypes(); err != nil {
		t.Fatalf("EnsureTypes error: %v", err)
	}
	if len(pkg.TypeErrors) != 0 {
		t.Fatalf("type errors: %v", pkg.TypeErrors)
	}
}

func TestGeneratedNames(t *testing.T) {
	if !Generated(RoutesFile) || !Generated(ContainerFile) || !Generated(ValidateFile) || !Generated(ViewsFile) {
		t.Fatal("Generated should accept generated file names")
	}
	if Generated("main.go") {
		t.Fatal("Generated accepted a source file")
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("Load succeeded on a missing directory")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load succeeded on a directory without Go files")
	}
}

func TestLoadExample(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	pkg, err := Load(filepath.Join(root, "examples", "hello"), "routes_gen.go", "container_gen.go")
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if pkg.Name != "main" {
		t.Errorf("package name = %q", pkg.Name)
	}
	if err := pkg.EnsureTypes(); err != nil {
		t.Fatalf("EnsureTypes error: %v", err)
	}
	if object := pkg.Types().Scope().Lookup("Home"); object == nil {
		t.Error("Home not found in type scope")
	}
}
