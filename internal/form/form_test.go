package form

import (
	"fmt"
	"os"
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
	return Scan(pkg)
}

func formTag(name string) string {
	return "`form:\"" + name + "\"`"
}

func TestScanAndRenderForm(t *testing.T) {
	input := strings.Join([]string{
		"package demo",
		"",
		"type Status int",
		"",
		"type CreateUser struct {",
		"\tName    string   " + formTag("name"),
		"\tAge     int      " + formTag("age"),
		"\tScore   float64  " + formTag("score"),
		"\tActive  bool     " + formTag("active"),
		"\tTags    []string " + formTag("tags"),
		"\tFlags   []bool   " + formTag("flags"),
		"\tCount   *int     " + formTag("count"),
		"\tIgnored string   " + formTag("-"),
		"\tPlain   string",
		"}",
		"",
		"type Metrics struct {",
		"\tTotal Status " + formTag("total"),
		"\tNote  *Status " + formTag("note"),
		"}",
		"",
		"type Plain struct {",
		"\tName string",
		"}",
	}, "\n")
	dir := writeModule(t, map[string]string{"input.go": input})

	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if len(model.Types) != 2 {
		t.Fatalf("types = %d, want 2", len(model.Types))
	}
	if model.Types[0].Name != "CreateUser" || len(model.Types[0].Fields) != 7 {
		t.Fatalf("type = %+v", model.Types[0])
	}
	if model.Types[1].Name != "Metrics" || len(model.Types[1].Fields) != 2 {
		t.Fatalf("type = %+v", model.Types[1])
	}

	source, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(source)
	for _, want := range []string{
		"func (value *CreateUser) BindForm(form url.Values) error",
		"func (value *Metrics) BindForm(form url.Values) error",
		"value.Name = string(raw[0])",
		"parsed, err := strconv.ParseInt(text, 10, strconv.IntSize)",
		"value.Age = int(parsed)",
		"parsed, err := strconv.ParseFloat(text, 64)",
		"math.IsNaN(parsed) || math.IsInf(parsed, 0)",
		"switch strings.ToLower(text) {",
		"value.Count = &converted",
		"value.Tags = append(value.Tags, string(text))",
		"value.Flags = items",
		"value.Total = Status(parsed)",
		"value.Note = &converted",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Ignored") || strings.Contains(text, "Plain") {
		t.Errorf("unrelated fields were generated:\n%s", text)
	}
}

func TestNoFormTags(t *testing.T) {
	input := strings.Join([]string{
		"package demo",
		"",
		"type Plain struct {",
		"\tName string",
		"}",
	}, "\n")
	dir := writeModule(t, map[string]string{"input.go": input})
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
		t.Fatalf("source = %q, want nil", source)
	}
}

func TestScanFormErrors(t *testing.T) {
	cases := map[string]struct {
		body string
		want string
	}{
		"unsupported": {
			body: strings.Join([]string{
				"type Bad struct {",
				"\tValue struct{} " + formTag("value"),
				"}",
			}, "\n"),
			want: "unsupported type",
		},
		"duplicate": {
			body: strings.Join([]string{
				"type Bad struct {",
				"\tFirst  string " + formTag("name"),
				"\tSecond string " + formTag("name"),
				"}",
			}, "\n"),
			want: "declared more than once",
		},
		"existing": {
			body: strings.Join([]string{
				"type Bad struct {",
				"\tName string " + formTag("name"),
				"}",
				"",
				"func (b Bad) BindForm() error { return nil }",
			}, "\n"),
			want: "already declares a BindForm method",
		},
		"generic": {
			body: strings.Join([]string{
				"type Bad[T any] struct {",
				"\tName string " + formTag("name"),
				"}",
			}, "\n"),
			want: "generic type",
		},
		"blank": {
			body: strings.Join([]string{
				"type Bad struct {",
				"\t_ string " + formTag("blank"),
				"}",
			}, "\n"),
			want: "blank fields",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := writeModule(t, map[string]string{"input.go": "package demo\n\n" + tc.body + "\n"})
			_, err := scanPackage(t, dir)
			if err == nil {
				t.Fatal("expected scan error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
