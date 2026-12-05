package main

import (
	"bufio"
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

func runNew(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(stderr)
	module := flags.String("module", "", "Go module path for the new project")
	replace := flags.String("replace", "", "path to the bracket module root")
	template := flags.String("template", "", "project template: minimal, api or web")
	flags.Usage = func() {
		fmt.Fprint(stderr, `usage: bracket new [options] [dir]

Without a directory, bracket new starts an interactive project creator.

options:
  -module path      Go module path (default example.com/<name>)
  -replace dir      use a local bracket checkout instead of the published module
  -template name    minimal, api or web (default minimal)
`)
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return 2
	}

	var options newOptions
	if flags.NArg() == 0 {
		var err error
		options, err = promptNew(stdin, stdout, *module, *replace, *template)
		if err != nil {
			fmt.Fprintf(stderr, "bracket: %v\n", err)
			return 1
		}
	} else {
		options = newOptions{
			dir:      flags.Arg(0),
			module:   strings.TrimSpace(*module),
			replace:  strings.TrimSpace(*replace),
			template: strings.TrimSpace(*template),
		}
		if options.template == "" {
			options.template = templateMinimal
		}
	}
	options.module = strings.TrimSpace(options.module)
	if options.module == "" {
		options.module = defaultModuleFor(options.dir)
	}
	if !validModulePath(options.module) {
		fmt.Fprintf(stderr, "bracket: invalid module path %q\n", options.module)
		return 2
	}
	options.template = strings.ToLower(strings.TrimSpace(options.template))
	if !validTemplate(options.template) {
		fmt.Fprintf(stderr, "bracket: unknown template %q (want minimal, api or web)\n", options.template)
		return 2
	}

	absDir, err := filepath.Abs(options.dir)
	if err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	root := strings.TrimSpace(options.replace)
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

	name := options.module
	if err := scaffold(absDir, name, absRoot, options.template); err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, `created %s

  template: %s
  module:   %s

next:
  cd %s
  go generate ./...
  go run .

migrations:
  DATABASE_DRIVER=sqlite DATABASE_DSN=file:app.db go run ./cmd/migrate
`, absDir, options.template, name, options.dir)
	return 0
}

type newOptions struct {
	dir      string
	module   string
	replace  string
	template string
}

const (
	templateMinimal = "minimal"
	templateAPI     = "api"
	templateWeb     = "web"
)

func promptNew(stdin io.Reader, stdout io.Writer, module, replace, template string) (newOptions, error) {
	reader := bufio.NewReader(stdin)
	name, err := promptLine(reader, stdout, "Project name", "bracket-app")
	if err != nil {
		return newOptions{}, err
	}
	defaultModule := strings.TrimSpace(module)
	if defaultModule == "" {
		defaultModule = defaultModuleFor(name)
	}
	modulePath, err := promptLine(reader, stdout, "Module path", defaultModule)
	if err != nil {
		return newOptions{}, err
	}
	template = strings.ToLower(strings.TrimSpace(template))
	if template == "" {
		fmt.Fprintln(stdout, "\nTemplate:")
		fmt.Fprintln(stdout, "  1) minimal  health endpoint and migration")
		fmt.Fprintln(stdout, "  2) api      JSON API with validation and middleware")
		fmt.Fprintln(stdout, "  3) web      server-rendered HTML page")
		choice, err := promptLine(reader, stdout, "Choose template", "1")
		if err != nil {
			return newOptions{}, err
		}
		template = templateFromChoice(choice)
	}
	if !validTemplate(template) {
		return newOptions{}, fmt.Errorf("unknown template %q (want minimal, api or web)", template)
	}
	return newOptions{
		dir:      name,
		module:   modulePath,
		replace:  replace,
		template: template,
	}, nil
}

func promptLine(reader *bufio.Reader, out io.Writer, label, defaultValue string) (string, error) {
	fmt.Fprintf(out, "? %s", label)
	if defaultValue != "" {
		fmt.Fprintf(out, " (%s)", defaultValue)
	}
	fmt.Fprint(out, ": ")
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("input closed")
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultValue, nil
	}
	return line, nil
}

func templateFromChoice(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "minimal", "m":
		return templateMinimal
	case "2", "api":
		return templateAPI
	case "3", "web":
		return templateWeb
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func validTemplate(value string) bool {
	switch value {
	case templateMinimal, templateAPI, templateWeb:
		return true
	default:
		return false
	}
}

// validModulePath accepts the characters Go allows in a module path and
// rejects separators that could break the generated go.mod or Go source.
func validModulePath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") || strings.Contains(path, "//") {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	for index := 0; index < len(path); index++ {
		char := path[index]
		switch {
		case char >= 'a' && char <= 'z',
			char >= 'A' && char <= 'Z',
			char >= '0' && char <= '9',
			char == '/', char == '.', char == '-', char == '_', char == '~':
		default:
			return false
		}
	}
	return true
}

func defaultModuleFor(dir string) string {
	base := filepath.Base(strings.TrimSpace(dir))
	var b strings.Builder
	for _, r := range strings.ToLower(base) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case r == ' ', r == '/':
			b.WriteByte('-')
		}
	}
	suffix := strings.Trim(b.String(), "-._")
	if suffix == "" {
		suffix = "bracket-app"
	}
	return "example.com/" + suffix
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

func scaffold(dir, name, root, template string) error {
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
		{"main.go", render(mainTemplateFor(template), name)},
		{"app/routes.go", render(routesTemplateFor(template), name)},
		{"app/handlers.go", render(handlersTemplateFor(template), name)},
		{"app/migrations.go", migrationsTemplate},
		{"cmd/migrate/main.go", render(migrateTemplate, name)},
		{".gitignore", gitignoreTemplate},
		{"README.md", render(readmeTemplate, name)},
	}
	if template == templateWeb {
		files = append(files,
			scaffoldFile{"app/views.go", viewsTemplate},
			scaffoldFile{"app/views/layout.html", layoutTemplate},
			scaffoldFile{"app/views/home.html", homeTemplate},
		)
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

func mainTemplateFor(template string) string {
	if template == templateMinimal {
		return mainTemplate
	}
	return mainServerTemplate
}

func routesTemplateFor(template string) string {
	switch template {
	case templateAPI:
		return routesAPITemplate
	case templateWeb:
		return routesWebTemplate
	default:
		return routesTemplate
	}
}

func handlersTemplateFor(template string) string {
	switch template {
	case templateAPI:
		return handlersAPITemplate
	case templateWeb:
		return handlersWebTemplate
	default:
		return handlersTemplate
	}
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

const mainServerTemplate = `package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"__MODULE__/app"
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/middleware"
)

func main() {
	router := http.NewRouter()
	app.RegisterRoutes(router)

	kernel := http.NewKernel(router)
	kernel.SetShutdownTimeout(10 * time.Second)
	kernel.Use(
		middleware.Logger(),
		middleware.RequestID(),
		middleware.BodyLimit(10 << 20),
		middleware.SecureHeaders(),
		middleware.Compress(),
	)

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

const routesAPITemplate = `package app

//go:generate go mod download __BRACKET_MODULE__
//go:generate go run __BRACKET_MODULE__/cmd/bracket generate .

// Route annotations become a static table at generation time.
//
//bracket:route GET /health -> Health
//bracket:route POST /echo -> Echo
`

const routesWebTemplate = `package app

//go:generate go mod download __BRACKET_MODULE__
//go:generate go run __BRACKET_MODULE__/cmd/bracket generate .

// Route annotations become a static table at generation time. @HomeController
// resolves the handler through the generated container.
//
//bracket:route GET / -> @HomeController.Index
//bracket:route GET /health -> Health
`

const handlersAPITemplate = `package app

import "github.com/Toolifya/bracket/http"

// EchoInput demonstrates generated validation for a JSON request.
type EchoInput struct {
	Message string ` + "`" + `json:"message" validate:"required,min=1"` + "`" + `
}

// Health reports that the process is alive.
func Health(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// Echo validates and returns the request body.
func Echo(c *http.Context) error {
	var input EchoInput
	if err := c.BindJSON(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, input)
}
`

const handlersWebTemplate = `package app

import (
	"sync"

	"github.com/Toolifya/bracket/http"
)

// Greeter is provided once by the generated container and shared by every
// controller that asks for it.
type Greeter struct {
	Message string
}

//bracket:provide
func NewGreeter() *Greeter {
	return &Greeter{Message: "hello from __MODULE__"}
}

// HomeController receives its dependency through the container. The route
// annotation binds it with @HomeController.Index; bracket generate resolves it
// through container_gen.go with no runtime reflection.
//
//bracket:inject
type HomeController struct {
	Greeter *Greeter
}

var views = sync.OnceValues(NewViews)

// Index renders the generated home view inside the layout.
func (h *HomeController) Index(c *http.Context) error {
	engine, err := views()
	if err != nil {
		return err
	}
	return engine.Render(c, http.StatusOK, "home", map[string]string{
		"Title":   "Bracket",
		"Message": h.Greeter.Message,
	})
}

// Health reports that the process is alive.
func Health(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
`

const viewsTemplate = `package app

//bracket:view home
`

const layoutTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
</head>
<body>
  <main>{{template "content" .}}</main>
</body>
</html>
`

const homeTemplate = `<h1>{{.Title}}</h1>
<p>{{.Message}}</p>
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
