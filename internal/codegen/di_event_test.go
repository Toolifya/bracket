package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateContainerListener covers the full generator path for an event
// listener whose function is resolved through the container.
func TestGenerateContainerListener(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"app.go": `package demo

import "context"

//bracket:inject
type App struct{}

//bracket:event user.registered
type UserRegistered struct {
	Email string
}

//bracket:listener user.registered -> @App.OnRegistered
func (a *App) OnRegistered(ctx context.Context, event *UserRegistered) error { return nil }
`,
	})

	if _, err := Generate(dir); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "events_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, want := range []string{
		"func NewEventsWith(container *Container) (*Events, error)",
		"event.Typed(container.App.OnRegistered)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("events_gen.go missing %q:\n%s", want, text)
		}
	}
}
