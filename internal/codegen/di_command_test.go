package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateContainerCommand covers the full generator path for a command
// whose handler is resolved through the container with @Controller.Method.
func TestGenerateContainerCommand(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"app.go": `package demo

import "context"

//bracket:inject
type App struct{}

//bracket:command hello -> @App.Hello
func (a *App) Hello(ctx context.Context, args []string) error { return nil }
`,
	})

	result, err := Generate(dir)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if result.Commands != 1 || !result.CommandsChanged {
		t.Fatalf("result = %+v", result)
	}

	content, err := os.ReadFile(filepath.Join(dir, "commands_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, want := range []string{
		"func CommandsWith(container *Container) []console.Command",
		`console.New("hello", container.App.Hello),`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("commands_gen.go missing %q:\n%s", want, text)
		}
	}
}
