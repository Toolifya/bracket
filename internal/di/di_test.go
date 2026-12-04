package di

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/internal/load"
)

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module demo\n\ngo 1.24\n"
	for name, content := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func loadPackage(t *testing.T, dir string) *load.Package {
	t.Helper()
	pkg, err := load.Load(dir)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if err := pkg.EnsureTypes(); err != nil {
		t.Fatalf("EnsureTypes error: %v", err)
	}
	return pkg
}

func scanPackage(t *testing.T, dir string) (*Model, error) {
	t.Helper()
	return Scan(loadPackage(t, dir))
}

const applicationSource = `package demo

import (
	"errors"
	"log/slog"
	"time"
)

//bracket:config
type Config struct {
	Addr    string        ` + "`env:\"ADDR\" default:\":8080\"`" + `
	Debug   bool          ` + "`env:\"DEBUG\" default:\"false\"`" + `
	Timeout time.Duration ` + "`env:\"TIMEOUT\" required:\"true\"`" + `
}

//bracket:provide
func NewRepository(logger *slog.Logger) *Repository {
	return &Repository{Logger: logger}
}

type Repository struct {
	Logger *slog.Logger
}

//bracket:provide
func NewService(repo *Repository, cfg *Config) (*Service, error) {
	if repo == nil || cfg == nil {
		return nil, errors.New("missing dependency")
	}
	return &Service{Repo: repo, Addr: cfg.Addr}, nil
}

type Service struct {
	Repo *Repository
	Addr string
}

//bracket:inject
type App struct {
	Service *Service
	Config  *Config
	Logger  *slog.Logger
	Ignored string ` + "`inject:\"-\"`" + `
}
`

const containerTestSource = `package demo

import (
	"testing"
	"time"
)

func TestContainer(t *testing.T) {
	t.Setenv("TIMEOUT", "3s")

	c, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer error: %v", err)
	}
	if c.Config.Addr != ":8080" {
		t.Errorf("Addr = %q", c.Config.Addr)
	}
	if c.Config.Debug {
		t.Error("Debug should default to false")
	}
	if c.Config.Timeout != 3*time.Second {
		t.Errorf("Timeout = %v", c.Config.Timeout)
	}
	if c.Service == nil || c.Service.Repo == nil || c.Service.Repo.Logger == nil {
		t.Fatal("service graph was not wired")
	}
	if c.Service.Addr != ":8080" {
		t.Errorf("service Addr = %q", c.Service.Addr)
	}
	if c.App == nil || c.App.Service != c.Service || c.App.Config != c.Config {
		t.Fatal("injected struct was not wired")
	}
	if c.App.Logger != c.Logger {
		t.Error("logger was not shared")
	}
}

func TestContainerRequiresConfig(t *testing.T) {
	t.Setenv("TIMEOUT", "")

	if _, err := NewContainer(); err == nil {
		t.Fatal("NewContainer succeeded without a required env var")
	}
}
`

func TestScanRenderAndRunContainer(t *testing.T) {
	dir := writeModule(t, map[string]string{"app.go": applicationSource})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}

	if len(model.Nodes) != 5 {
		t.Fatalf("nodes = %d, want 5", len(model.Nodes))
	}
	if model.Config == nil || model.Config.TypeName != "Config" {
		t.Fatalf("config = %+v", model.Config)
	}
	if len(model.Order) != len(model.Nodes) {
		t.Fatalf("order = %d, nodes = %d", len(model.Order), len(model.Nodes))
	}
	if model.Order[len(model.Order)-1].Kind != KindInject {
		t.Errorf("last node = %v, want inject", nodeLabel(model.Order[len(model.Order)-1]))
	}

	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		"type Container struct",
		"func NewContainer() (*Container, error)",
		"container.Logger = slog.Default()",
		"container.Config, err = bracketLoadConfig()",
		"container.Repository = NewRepository(container.Logger)",
		"container.Service, err = NewService(container.Repository, container.Config)",
		"Service: container.Service",
		"Config:  container.Config",
		"Logger:  container.Logger",
		"func bracketLoadConfig() (*Config, error)",
		`if value := os.Getenv("ADDR"); value != ""`,
		`config.Addr = ":8080"`,
		`return nil, fmt.Errorf("bracket: config: %s is required", "TIMEOUT")`,
		"time.ParseDuration(value)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Ignored") {
		t.Error("inject:\"-\" field was generated")
	}

	// The generated file must replace the old one so the temporary module has
	// exactly one NewContainer.
	if err := os.WriteFile(filepath.Join(dir, OutputFile), source, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "container_test.go"), []byte(containerTestSource), 0o644); err != nil {
		t.Fatal(err)
	}

	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated container failed: %v\n%s", err, output)
	}
}

func TestScanWithoutAnnotations(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"plain.go": `package demo

func Home() {}
`,
	})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if !model.Empty() {
		t.Fatalf("model is not empty: %+v", model)
	}
	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if source != nil {
		t.Fatalf("Render returned %d bytes for an empty model", len(source))
	}
}

func TestGeneratedNamesAvoidCollisions(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"config.go": `package demo

import "time"

//bracket:config
type Config struct {
	Wait time.Duration ` + "`env:\"WAIT\" default:\"1s\"`" + `
}
`,
		"app.go": `package demo

var container = "reserved by the test"

//bracket:provide
func c() *C { return &C{} }

type C struct{}

//bracket:provide
func NewClock() *time { return &time{} }

type time struct{}

//bracket:inject
type App struct {
	Thing *C
	Clock *time
	Cfg   *Config
}
`,
	})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		"container2 := &Container{}",
		"container2.C = c()",
		"container2.Time = NewClock()", "time2.ParseDuration(value)",
		"type Container struct {",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "container.ParseDuration") {
		t.Errorf("local variable shadowed the time import:\n%s", text)
	}
}

func TestReservedGeneratedNames(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"app.go": `package demo

type Container struct{}

//bracket:inject
type App struct{}
`,
	})
	_, err := scanPackage(t, dir)
	if err == nil {
		t.Fatal("Scan succeeded, want reserved-name error")
	}
	if !strings.Contains(err.Error(), "reserved for generated container") {
		t.Fatalf("error = %q", err)
	}
}

func TestScanErrors(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			name: "provide on variable",
			source: `package demo

//bracket:provide
var A = 1
`,
			wantErr: "must annotate a function or type",
		},
		{
			name: "provide generic",
			source: `package demo

//bracket:provide
func NewA[T any]() *A[T] { return nil }

type A[T any] struct{}
`,
			wantErr: "must not be generic",
		},
		{
			name: "provide variadic",
			source: `package demo

//bracket:provide
func NewA(values ...string) *A { return &A{} }

type A struct{}
`,
			wantErr: "must not be variadic",
		},
		{
			name: "grouped type annotation",
			source: `package demo

//bracket:inject
type (
	A struct{}
	B struct{}
)
`,
			wantErr: "single type",
		},
		{
			name: "inject blank field",
			source: `package demo

//bracket:inject
type App struct {
	_ string
}
`,
			wantErr: "blank field",
		},
		{
			name: "missing provider",
			source: `package demo

//bracket:provide
func NewService(repo *Repository) *Service { return &Service{} }

type Repository struct{}
type Service struct{}
`,
			wantErr: "missing provider for *Repository",
		},
		{
			name: "cycle",
			source: `package demo

//bracket:provide
func NewA(b *B) *A { return &A{} }

//bracket:provide
func NewB(a *A) *B { return &B{} }

type A struct{}
type B struct{}
`,
			wantErr: "dependency cycle",
		},
		{
			name: "duplicate provider",
			source: `package demo

//bracket:provide
func NewA() *A { return &A{} }

//bracket:provide
func NewA2() *A { return &A{} }

type A struct{}
`,
			wantErr: "duplicate provider for *A",
		},
		{
			name: "provide on method",
			source: `package demo

type Builder struct{}

//bracket:provide
func (b Builder) Build() *A { return &A{} }

type A struct{}
`,
			wantErr: "does not support methods",
		},
		{
			name: "provide on type",
			source: `package demo

//bracket:provide
type A struct{}
`,
			wantErr: "provide must annotate a function",
		},
		{
			name: "provide with no result",
			source: `package demo

//bracket:provide
func NewA() {}
`,
			wantErr: "must return T or (T, error)",
		},
		{
			name: "provide with three results",
			source: `package demo

//bracket:provide
func NewA() (*A, error, error) { return nil, nil, nil }

type A struct{}
`,
			wantErr: "must return T or (T, error)",
		},
		{
			name: "provide with wrong second result",
			source: `package demo

//bracket:provide
func NewA() (*A, string) { return nil, "" }

type A struct{}
`,
			wantErr: "second result must be error",
		},
		{
			name: "provide with arguments",
			source: `package demo

//bracket:provide extra
func NewA() *A { return &A{} }

type A struct{}
`,
			wantErr: "takes no arguments",
		},
		{
			name: "provide error",
			source: `package demo

//bracket:provide
func NewError() error { return nil }
`,
			wantErr: "cannot provide error",
		},
		{
			name: "inject on function",
			source: `package demo

//bracket:inject
func App() {}
`,
			wantErr: "inject must annotate a type",
		},
		{
			name: "inject on non-struct",
			source: `package demo

//bracket:inject
type App string
`,
			wantErr: "must be a struct",
		},
		{
			name: "inject with missing provider",
			source: `package demo

//bracket:inject
type App struct {
	Name string
}
`,
			wantErr: "missing provider for string",
		},
		{
			name: "combined directives",
			source: `package demo

//bracket:inject
//bracket:config
type App struct{}
`,
			wantErr: "cannot combine",
		},
		{
			name: "duplicate directive",
			source: `package demo

//bracket:provide
//bracket:provide other
func NewA() *A { return &A{} }

type A struct{}
`,
			wantErr: "declared more than once",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeModule(t, map[string]string{"app.go": test.source})
			_, err := scanPackage(t, dir)
			if err == nil {
				t.Fatal("Scan succeeded, want error")
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, test.wantErr)
			}
		})
	}
}

func TestConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			name: "missing env tag",
			source: `package demo

//bracket:config
type Config struct {
	Addr string
}
`,
			wantErr: "needs an env tag",
		},
		{
			name: "duplicate env",
			source: `package demo

//bracket:config
type Config struct {
	Addr string ` + "`env:\"ADDR\"`" + `
	Host string ` + "`env:\"ADDR\"`" + `
}
`,
			wantErr: "already used",
		},
		{
			name: "required and default",
			source: `package demo

//bracket:config
type Config struct {
	Port int ` + "`env:\"PORT\" required:\"true\" default:\"80\"`" + `
}
`,
			wantErr: "cannot be both required and defaulted",
		},
		{
			name: "unsupported type",
			source: `package demo

//bracket:config
type Config struct {
	Names []string ` + "`env:\"NAMES\"`" + `
}
`,
			wantErr: "unsupported type",
		},
		{
			name: "bad default",
			source: `package demo

//bracket:config
type Config struct {
	Port int ` + "`env:\"PORT\" default:\"eighty\"`" + `
}
`,
			wantErr: "default",
		},
		{
			name: "blank field",
			source: `package demo

//bracket:config
type Config struct {
	_ string ` + "`env:\"IGNORED\"`" + `
}
`,
			wantErr: "blank field",
		},
		{
			name: "two configs",
			source: `package demo

//bracket:config
type First struct {
	Addr string ` + "`env:\"ADDR\"`" + `
}

//bracket:config
type Second struct {
	Host string ` + "`env:\"HOST\"`" + `
}
`,
			wantErr: "only one config type",
		},
		{
			name: "config on non-struct",
			source: `package demo

//bracket:config
type Config string
`,
			wantErr: "must be a struct",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeModule(t, map[string]string{"config.go": test.source})
			_, err := scanPackage(t, dir)
			if err == nil {
				t.Fatal("Scan succeeded, want error")
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, test.wantErr)
			}
		})
	}
}

func TestConfigScalarDefaultsAndParsing(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"config.go": `package demo

//bracket:config
type Config struct {
	Name    string  ` + "`env:\"NAME\" default:\"bracket\"`" + `
	Enabled bool    ` + "`env:\"ENABLED\" default:\"true\"`" + `
	Workers int     ` + "`env:\"WORKERS\" default:\"4\"`" + `
	Big     int64   ` + "`env:\"BIG\" default:\"9000000000\"`" + `
	Mask    uint64  ` + "`env:\"MASK\" default:\"18446744073709551615\"`" + `
	Ratio   float64 ` + "`env:\"RATIO\" default:\"0.25\"`" + `
	Skip    string  ` + "`env:\"-\"`" + `
}
`,
	})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		`config.Name = "bracket"`,
		"config.Enabled = true",
		"config.Workers = 4",
		"config.Big = 9000000000",
		"config.Mask = 18446744073709551615",
		"config.Ratio = 0.25",
		"strconv.ParseBool(value)",
		"strconv.Atoi(value)",
		"strconv.ParseInt(value, 10, 64)",
		"strconv.ParseUint(value, 10, 64)",
		"strconv.ParseFloat(value, 64)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, ".Skip") {
		t.Errorf("env:\"-\" field was generated:\n%s", text)
	}
}

func TestLoggerIsProvidedAutomatically(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"app.go": `package demo

import "log/slog"

//bracket:inject
type App struct {
	Logger *slog.Logger
}
`,
	})

	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if model.Config != nil {
		t.Error("Config should be nil")
	}
	if len(model.Nodes) != 2 {
		t.Fatalf("nodes = %d, want logger + inject", len(model.Nodes))
	}
	if model.Nodes[0].Kind != KindLogger {
		t.Errorf("first node = %v, want logger", nodeLabel(model.Nodes[0]))
	}
	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if !strings.Contains(string(source), "container.Logger = slog.Default()") {
		t.Errorf("generated source:\n%s", source)
	}
}
