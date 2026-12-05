package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateContainerScheduleAndPolicy covers the full generator path for a
// schedule and a policy whose functions are resolved through the container.
func TestGenerateContainerScheduleAndPolicy(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"app.go": `package demo

import (
	"context"

	"github.com/Toolifya/bracket/auth"
)

//bracket:inject
type App struct{}

//bracket:schedule cleanup 0 3 * * * -> @App.Cleanup
func (a *App) Cleanup(ctx context.Context) error { return nil }

//bracket:policy admin -> @App.Admin
func (a *App) Admin(ctx context.Context, user *auth.User) error { return nil }
`,
	})

	if _, err := Generate(dir); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	checks := map[string][]string{
		"schedules_gen.go": {
			"func SchedulesWith(container *Container) []scheduler.Task",
			"Run: container.App.Cleanup",
		},
		"policies_gen.go": {
			"func PoliciesWith(container *Container) []auth.Policy",
			`auth.NewPolicy("admin", container.App.Admin),`,
			"func CheckPolicyWith(ctx context.Context, container *Container, user *auth.User, name string) error",
		},
	}
	for name, wants := range checks {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(content)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q:\n%s", name, want, text)
			}
		}
	}
}
