package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Toolifya/bracket"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "bracket 1.1.0") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"nope"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunNew(t *testing.T) {
	target := filepath.Join(t.TempDir(), "demo")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", target}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	for _, name := range []string{
		"go.mod",
		"main.go",
		"app/routes.go",
		"app/handlers.go",
		"app/migrations.go",
		"cmd/migrate/main.go",
		".gitignore",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join(target, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}

	generate := exec.Command("go", "generate", "./...")
	generate.Dir = target
	if output, err := generate.CombinedOutput(); err != nil {
		t.Fatalf("go generate: %v\n%s", err, output)
	}
	for _, name := range []string{"app/routes_gen.go", "app/migrations_gen.go"} {
		if _, err := os.Stat(filepath.Join(target, name)); err != nil {
			t.Fatalf("%s was not generated: %v", name, err)
		}
	}

	build := exec.Command("go", "build", "./...")
	build.Dir = target
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestRunNewModuleFlag(t *testing.T) {
	target := filepath.Join(t.TempDir(), "app")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", "-module", "example.com/app", target}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(target, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "module example.com/app") {
		t.Fatalf("go.mod = %s", data)
	}
}

func TestRunNewInteractive(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("demo\nexample.com/demo\n2\n")
	if code := runWithInput([]string{"new"}, input, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(root, "demo", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "module example.com/demo") {
		t.Fatalf("go.mod = %s", data)
	}
	handlers, err := os.ReadFile(filepath.Join(root, "demo", "app", "handlers.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(handlers), "EchoInput") {
		t.Fatalf("handlers.go = %s", handlers)
	}
}

func TestRunNewInteractiveDefaults(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	var stdout, stderr bytes.Buffer
	if code := runWithInput([]string{"new"}, strings.NewReader("\n\n\n"), &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(root, "bracket-app", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "module example.com/bracket-app") {
		t.Fatalf("go.mod = %s", data)
	}
}

func TestRunNewInteractiveInvalidTemplate(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	var stdout, stderr bytes.Buffer
	input := strings.NewReader("demo\nexample.com/demo\n99\n")
	if code := runWithInput([]string{"new"}, input, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "unknown template") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "demo")); !os.IsNotExist(err) {
		t.Fatalf("demo directory was created: %v", err)
	}
}

func TestRunNewTemplates(t *testing.T) {
	for _, template := range []string{"minimal", "api", "web"} {
		t.Run(template, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), template)
			var stdout, stderr bytes.Buffer
			if code := run([]string{"new", "-template", template, target}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
			}
			if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
				t.Fatal(err)
			}
			if template == "web" {
				for _, name := range []string{"app/views.go", "app/views/layout.html", "app/views/home.html"} {
					if _, err := os.Stat(filepath.Join(target, name)); err != nil {
						t.Fatalf("missing %s: %v", name, err)
					}
				}
			}
			generate := exec.Command("go", "generate", "./...")
			generate.Dir = target
			if output, err := generate.CombinedOutput(); err != nil {
				t.Fatalf("go generate: %v\n%s", err, output)
			}
			build := exec.Command("go", "build", "./...")
			build.Dir = target
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, output)
			}
		})
	}
}

func TestRunNewWithoutLocalModule(t *testing.T) {
	target := filepath.Join(t.TempDir(), "demo")
	t.Chdir(t.TempDir())

	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", target}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(target, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "replace ") {
		t.Fatalf("published scaffold contains a replace directive:\n%s", text)
	}
	if want := "require github.com/Toolifya/bracket v" + bracket.Version; !strings.Contains(text, want) {
		t.Fatalf("go.mod does not contain %q:\n%s", want, text)
	}
}

func TestRunNewRejectsNonEmptyDir(t *testing.T) {
	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "keep.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"new", target}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "not empty") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunGenerateValidation(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"input.go": `package demo

type CreateUser struct {
	Name  string ` + "`json:\"name\" validate:\"required,min=2\"`" + `
	Email string ` + "`json:\"email\" validate:\"required,email\"`" + `
}
`,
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
	if _, err := os.Stat(filepath.Join(dir, "validate_gen.go")); err != nil {
		t.Fatalf("generated validation missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "validated type") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	if err := os.WriteFile(filepath.Join(dir, "input.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "validate_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("validation was not removed: %v", err)
	}
}

func TestRunGenerateContainer(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module demo\n\ngo 1.24\n",
		"app.go": `package demo

import "log/slog"

//bracket:config
type Config struct {
	Addr string ` + "`env:\"ADDR\" default:\":8080\"`" + `
}

//bracket:provide
func NewLogger(config *Config) *slog.Logger {
	return slog.Default()
}

//bracket:inject
type App struct {
	Config *Config
	Logger *slog.Logger
}
`,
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
	if _, err := os.Stat(filepath.Join(dir, "container_gen.go")); err != nil {
		t.Fatalf("generated container missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "components") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "container_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("container was not removed: %v", err)
	}
}

func TestRunGenerateCommands(t *testing.T) {
	dir := t.TempDir()
	source := `package demo

import "context"

//bracket:command greet
func Greet(ctx context.Context, args []string) error { return nil }
`
	files := map[string]string{
		"go.mod":      "module demo\n\ngo 1.24\n",
		"commands.go": source,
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
	if _, err := os.Stat(filepath.Join(dir, "commands_gen.go")); err != nil {
		t.Fatalf("generated commands missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "1 command") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	source += `
//bracket:command hello
func Hello(ctx context.Context, args []string) error { return nil }
`
	if err := os.WriteFile(filepath.Join(dir, "commands.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "commands_gen.go is out of date") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "2 commands") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	if err := os.WriteFile(filepath.Join(dir, "commands.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "commands_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("commands were not removed: %v", err)
	}
	if !strings.Contains(stdout.String(), "removed") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunGenerateSchedules(t *testing.T) {
	dir := t.TempDir()
	source := `package demo

import "context"

//bracket:schedule cleanup */5 * * * *
func Cleanup(ctx context.Context) error { return nil }
`
	files := map[string]string{
		"go.mod":       "module demo\n\ngo 1.24\n",
		"schedules.go": source,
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
	if _, err := os.Stat(filepath.Join(dir, "schedules_gen.go")); err != nil {
		t.Fatalf("generated schedules missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "1 scheduled task") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	source += `
//bracket:schedule heartbeat 0 3 * * *
func Heartbeat(ctx context.Context) error { return nil }
`
	if err := os.WriteFile(filepath.Join(dir, "schedules.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "schedules_gen.go is out of date") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "2 scheduled tasks") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunGenerateMigrations(t *testing.T) {
	dir := t.TempDir()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	moduleRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	source := `package demo

import (
	"context"

	"github.com/Toolifya/bracket/database"
)

//bracket:migration 001_first
func First(ctx context.Context, tx *database.Tx) error { return nil }
`
	for name, content := range map[string]string{
		"go.mod":        fmt.Sprintf("module demo\n\ngo 1.24\n\nrequire github.com/Toolifya/bracket v0.0.0\n\nreplace github.com/Toolifya/bracket => %s\n", moduleRoot),
		"migrations.go": source,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "migrations_gen.go")); err != nil {
		t.Fatalf("generated migrations missing: %v", err)
	}
	if !strings.Contains(stdout.String(), "1 migration") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	source += `
//bracket:migration 002_second
func Second(ctx context.Context, tx *database.Tx) error { return nil }
`
	if err := os.WriteFile(filepath.Join(dir, "migrations.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "migrations_gen.go is out of date") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunGenerate(t *testing.T) {
	dir := t.TempDir()
	source := `package demo

//bracket:route GET /health -> Health
`
	if err := os.WriteFile(filepath.Join(dir, "routes.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"generate", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "routes_gen.go")); err != nil {
		t.Fatalf("generated file missing: %v", err)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("check exit code = %d, stderr = %q", code, stderr.String())
	}

	if err := os.WriteFile(filepath.Join(dir, "routes.go"), []byte(source+`//bracket:route GET /ready -> Ready
`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"generate", "-check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "out of date") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
