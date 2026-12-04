package validate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/internal/load"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = fmt.Sprintf("module demo\n\ngo 1.24\n\nrequire github.com/Toolifya/bracket v0.0.0\n\nreplace github.com/Toolifya/bracket => %s\n", repoRoot(t))
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func scanPackage(t *testing.T, dir string) (*Model, error) {
	t.Helper()
	pkg, err := load.Load(dir, load.RoutesFile, load.ContainerFile, load.ValidateFile)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if err := pkg.EnsureTypes(); err != nil {
		t.Fatalf("EnsureTypes error: %v", err)
	}
	return Scan(pkg)
}

func TestFormTagFieldPath(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"input.go": "package demo\n\ntype FormInput struct {\n\tTitle string `form:\"title\" validate:\"required\"`\n}\n",
	})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	source, err := Render(model)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `errs.Add("title", "is required")`) {
		t.Fatalf("generated source does not use form tag key:\n%s", source)
	}
}

func TestScanAndRenderValidation(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"input.go": `package demo

type CreateUser struct {
	Name    string   ` + "`json:\"name\" validate:\"required,min=2,max=10\"`" + `
	Email   string   ` + "`json:\"email\" validate:\"email\"`" + `
	Age     int      ` + "`json:\"age\" validate:\"min=18,max=120\"`" + `
	Active  bool     ` + "`json:\"active\" validate:\"required\"`" + `
	Tags    []string ` + "`json:\"tags\" validate:\"min=1,max=3\"`" + `
	Code    string   ` + "`json:\"code\" validate:\"len=3\"`" + `
	Ignored string   ` + "`validate:\"-\"`" + `
	Plain   string
}

type Unrelated struct {
	Name string
}
`,
	})

	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if len(model.Types) != 1 {
		t.Fatalf("types = %d, want 1", len(model.Types))
	}
	if model.Types[0].Name != "CreateUser" || len(model.Types[0].Fields) != 6 {
		t.Fatalf("type = %+v", model.Types[0])
	}

	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		"func (value *CreateUser) Validate() error",
		`errs.Add("name", "is required")`,
		`errs.Add("name", "must be at least 2 characters")`,
		`errs.Add("name", "must be at most 10 characters")`,
		`validation.Length(value.Name)`,
		`validation.Email(value.Email)`,
		`value.Age < 18`,
		`value.Age > 120`,
		`!value.Active`,
		`len(value.Tags) < 1`,
		`"must contain at least 1 item"`,
		`validation.Length(value.Code) != 3`,
		`"must be exactly 3 characters"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Ignored") || strings.Contains(text, "Plain") || strings.Contains(text, "Unrelated") {
		t.Errorf("unrelated fields or types were generated:\n%s", text)
	}

	if err := os.WriteFile(filepath.Join(dir, OutputFile), source, 0o644); err != nil {
		t.Fatal(err)
	}
	testSource := `package demo

import (
	"errors"
	"testing"

	"github.com/Toolifya/bracket/validation"
)

func errorsOf(t *testing.T, err error) validation.Errors {
	t.Helper()
	var errs validation.Errors
	if !errors.As(err, &errs) {
		t.Fatalf("error type = %T", err)
	}
	return errs
}

func TestGeneratedValidate(t *testing.T) {
	valid := CreateUser{
		Name:   "ada",
		Email:  "ada@example.com",
		Age:    30,
		Active: true,
		Tags:   []string{"go"},
		Code:   "abc",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid input failed: %v", err)
	}

	empty := CreateUser{}
	errs := errorsOf(t, empty.Validate())
	if errs.Violations()["name"] != "is required" {
		t.Errorf("name = %q", errs.Violations()["name"])
	}
	if errs.Violations()["active"] != "must be true" {
		t.Errorf("active = %q", errs.Violations()["active"])
	}
	if errs.Violations()["email"] != "" {
		t.Errorf("optional email should be skipped, got %q", errs.Violations()["email"])
	}

	short := CreateUser{Name: "a", Email: "nope", Age: 10, Active: true, Tags: []string{"a", "b", "c", "d"}, Code: "toolong"}
	errs = errorsOf(t, short.Validate())
	for field, want := range map[string]string{
		"name":  "must be at least 2 characters",
		"email": "must be a valid email address",
		"age":   "must be at least 18",
		"tags":  "must contain at most 3 items",
		"code":  "must be exactly 3 characters",
	} {
		if errs.Violations()[field] != want {
			t.Errorf("%s = %q, want %q", field, errs.Violations()[field], want)
		}
	}
}
`
	if err := os.WriteFile(filepath.Join(dir, "validate_test.go"), []byte(testSource), 0o644); err != nil {
		t.Fatal(err)
	}

	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated validation failed: %v\n%s", err, output)
	}
}

func TestNoValidationTags(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"plain.go": `package demo

type Plain struct {
	Name string
}
`,
	})
	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if !model.Empty() {
		t.Fatalf("model = %+v", model)
	}
	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if source != nil {
		t.Fatalf("Render returned %d bytes", len(source))
	}
}

func TestValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			name: "unknown rule",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"nope\"`" + `
}
`,
			wantErr: "unknown validate rule",
		},
		{
			name: "empty rule",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"required,\"`" + `
}
`,
			wantErr: "empty rule",
		},
		{
			name: "missing value",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"min\"`" + `
}
`,
			wantErr: "needs an integer value",
		},
		{
			name: "required with value",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"required=yes\"`" + `
}
`,
			wantErr: "does not take a value",
		},
		{
			name: "negative length",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"min=-1\"`" + `
}
`,
			wantErr: "cannot be negative",
		},
		{
			name: "unsupported rule for type",
			source: `package demo

type Input struct {
	Count int ` + "`validate:\"email\"`" + `
}
`,
			wantErr: "is not supported for",
		},
		{
			name: "unsupported field type",
			source: `package demo

type Nested struct{}

type Input struct {
	Nested Nested ` + "`validate:\"required\"`" + `
}
`,
			wantErr: "unsupported type",
		},
		{
			name: "duplicate rule",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"min=1,min=2\"`" + `
}
`,
			wantErr: "declared more than once",
		},
		{
			name: "generic type",
			source: `package demo

type Input[T any] struct {
	Name string ` + "`validate:\"required\"`" + `
}
`,
			wantErr: "generic type",
		},
		{
			name: "existing Validate method",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"required\"`" + `
}

func (i *Input) Validate() error { return nil }
`,
			wantErr: "already declares a Validate method",
		},
		{
			name: "blank field",
			source: `package demo

type Input struct {
	_ string ` + "`validate:\"required\"`" + `
}
`,
			wantErr: "blank fields",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeModule(t, map[string]string{"input.go": test.source})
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
