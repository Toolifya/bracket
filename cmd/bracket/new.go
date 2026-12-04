package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Toolifya/bracket"
)

type scaffoldFile struct {
	path    string
	content string
}

func runNew(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(stderr)
	module := flags.String("module", "", "Go module path for the new project")
	replace := flags.String("replace", "", "path to the bracket module root")
	flags.Usage = func() {
		fmt.Fprint(stderr, `usage: bracket new [-module path] [-replace dir] <dir>

Creates a minimal bracket project with an app package and a migrate command.
When -replace is omitted, a parent module is used if found; otherwise the
scaffold requires the published module at the current version.
`)
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}

	dir := flags.Arg(0)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	root := strings.TrimSpace(*replace)
	absRoot := ""
	if root != "" {
		absRoot, err = filepath.Abs(root)
		if err != nil {
			fmt.Fprintf(stderr, "bracket: %v\n", err)
			return 1
		}
	} else if found, ok := findBracketRoot(); ok {
		absRoot, err = filepath.Abs(found)
		if err != nil {
			fmt.Fprintf(stderr, "bracket: %v\n", err)
			return 1
		}
	}
	if absRoot != "" {
		if _, err := os.Stat(filepath.Join(absRoot, "go.mod")); err != nil {
			fmt.Fprintf(stderr, "bracket: %s is not a Go module\n", absRoot)
			return 1
		}
	}

	name := *module
	if name == "" {
		name = filepath.Base(absDir)
	}
	if err := scaffold(absDir, name, absRoot); err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, `created %s

next:
  cd %s
  go generate ./...
  go run .

migrations:
  DATABASE_DRIVER=sqlite DATABASE_DSN=file:app.db go run ./cmd/migrate
`, absDir, dir)
	return 0
}

// findBracketRoot walks up from the current directory looking for the bracket
// module. It lets "bracket new" scaffold a working replace directive without
// asking the user for a path.
func findBracketRoot() (string, bool) {
	if value := os.Getenv("BRACKET_ROOT"); value != "" {
		if abs, err := filepath.Abs(value); err == nil {
			return abs, true
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		if modulePath(dir) == bracket.Module {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func modulePath(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func scaffold(dir, name, root string) error {
	if info, err := os.Stat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s exists and is not a directory", dir)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("%s is not empty", dir)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	files := []scaffoldFile{
		{"go.mod", goModTemplate(name, root)},
		{"main.go", render(mainTemplate, name)},
		{"app/routes.go", render(routesTemplate, name)},
		{"app/handlers.go", render(handlersTemplate, name)},
		{"app/migrations.go", migrationsTemplate},
		{"cmd/migrate/main.go", render(migrateTemplate, name)},
		{".gitignore", gitignoreTemplate},
		{"README.md", render(readmeTemplate, name)},
	}
	for _, file := range files {
		path := filepath.Join(dir, file.path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(file.content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func render(template, module string) string {
	template = strings.ReplaceAll(template, "__MODULE__", module)
	template = strings.ReplaceAll(template, "__BRACKET_MODULE__", bracket.Module)
	return strings.ReplaceAll(template, "__VERSION__", bracket.Version)
}

func goModTemplate(name, root string) string {
	if root == "" {
		return fmt.Sprintf(`module %s

go 1.24

require %s v%s
`, name, bracket.Module, bracket.Version)
	}
	return fmt.Sprintf(`module %s

go 1.24

require %s v0.0.0

replace %s => %s
`, name, bracket.Module, bracket.Module, filepath.ToSlash(root))
}

const mainTemplate = `package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"__MODULE__/app"
	"github.com/Toolifya/bracket/http"
)

func main() {
	router := http.NewRouter()
	app.RegisterRoutes(router)

	kernel := http.NewKernel(router)
	kernel.SetShutdownTimeout(10 * time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("listening on %s", address())
	if err := kernel.Run(ctx, address()); err != nil {
		log.Fatal(err)
	}
}

func address() string {
	if value := os.Getenv("ADDR"); value != "" {
		return value
	}
	return ":8080"
}
`

const routesTemplate = `package app

//go:generate go mod download __BRACKET_MODULE__
//go:generate go run __BRACKET_MODULE__/cmd/bracket generate .

// Routes are discovered from these comments by bracket generate; no runtime
// reflection is involved.
//
//bracket:route GET / -> Home
//bracket:route GET /health -> Health
`

const handlersTemplate = `package app

import "github.com/Toolifya/bracket/http"

// Home replies with a small JSON greeting.
func Home(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "hello from __MODULE__"})
}

// Health reports that the process is alive.
func Health(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
`

const migrationsTemplate = `package app

import (
	"context"

	"github.com/Toolifya/bracket/database"
)

//bracket:migration 0001_init
func Init(ctx context.Context, tx *database.Tx) error {
	return nil
}
`

const migrateTemplate = `package main

import (
	"context"
	"log"

	"__MODULE__/app"
	"github.com/Toolifya/bracket/database"
)

func main() {
	applied, err := database.MigrateFromEnv(context.Background(), app.Migrations)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("applied %d migration(s)", len(applied))
}
`

const gitignoreTemplate = `/bin/
*.test
*.out
coverage.*
.DS_Store
`

const readmeTemplate = `# __MODULE__

Generated by bracket __VERSION__. The go.mod file requires the published
module, or uses a replace directive when scaffolded from a local checkout.

## Run

    go generate ./...
    go run .
    curl http://localhost:8080/health

Set the ADDR environment variable to change the listen address.

## Migrations

    DATABASE_DRIVER=sqlite DATABASE_DSN=file:app.db go run ./cmd/migrate

Import your SQL driver in cmd/migrate/main.go before running migrations. The
migrate command uses DATABASE_DRIVER, DATABASE_DSN and DATABASE_DIALECT.
`
