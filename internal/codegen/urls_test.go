package codegen

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouteNames(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"routes.go": `package demo

//bracket:route GET /users/{id} -> Show name=user.show requireJSON
//bracket:route GET /health -> Health name=health
`,
	})
	pkg, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Routes) != 2 {
		t.Fatalf("routes = %d", len(pkg.Routes))
	}
	if pkg.Routes[0].Name != "user.show" || pkg.Routes[0].URLMethod != "UserShow" {
		t.Fatalf("route 0 = %+v", pkg.Routes[0])
	}
	if len(pkg.Routes[0].Middleware) != 1 || pkg.Routes[0].Middleware[0] != "requireJSON" {
		t.Fatalf("middleware = %v", pkg.Routes[0].Middleware)
	}
	if pkg.Routes[1].URLMethod != "Health" {
		t.Fatalf("route 1 = %+v", pkg.Routes[1])
	}
}

func TestRouteNameErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "empty",
			body: `//bracket:route GET /x -> X name=`,
			want: "route name must not be empty",
		},
		{
			name: "starts with digit",
			body: `//bracket:route GET /x -> X name=1user`,
			want: "must start with a letter",
		},
		{
			name: "invalid character",
			body: `//bracket:route GET /x -> X name=user/show`,
			want: "may only contain",
		},
		{
			name: "duplicate name",
			body: `//bracket:route GET /a -> A name=user.show
//bracket:route GET /b -> B name=user.show`,
			want: "duplicate route name",
		},
		{
			name: "method collision",
			body: `//bracket:route GET /a -> A name=user.show
//bracket:route GET /b -> B name=user-show`,
			want: "maps to UserShow",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writePackage(t, map[string]string{"routes.go": "package demo\n\n" + test.body + "\n"})
			_, err := Scan(dir)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestRenderURLs(t *testing.T) {
	source, err := RenderURLs(Package{
		Name: "demo",
		Routes: []Route{
			{Pattern: "/users/{id}", Name: "user.show", URLMethod: "UserShow"},
			{Pattern: "/files/{path...}", Name: "file", URLMethod: "File"},
			{Pattern: "/health", Name: "health", URLMethod: "Health"},
			{Pattern: "/users/{type}", Name: "typed", URLMethod: "Typed"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, want := range []string{
		"type URLs struct{}",
		"func (URLs) UserShow(id string) string",
		`return http.PathFor("/users/{id}", id)`,
		"func (URLs) File(path string) string",
		`return http.PathFor("/files/{path...}", path)`,
		"func (URLs) Health() string",
		`return "/health"`,
		"func (URLs) Typed(ptype string) string",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
}

func TestRenderURLsEmpty(t *testing.T) {
	source, err := RenderURLs(Package{Name: "demo", Routes: []Route{{Pattern: "/health"}}})
	if err != nil {
		t.Fatal(err)
	}
	if source != nil {
		t.Fatalf("source = %q, want nil", source)
	}
}

func TestGenerateAndRemoveURLs(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"routes.go": `package demo

//bracket:route GET /users/{id} -> Show name=user.show
`,
	})

	result, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if result.URLs != 1 || !result.URLsChanged {
		t.Fatalf("result = %+v", result)
	}
	path := filepath.Join(dir, "urls_gen.go")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "func (URLs) UserShow(id string) string") {
		t.Fatalf("urls_gen.go = %s", content)
	}

	result, err = Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if result.URLsChanged {
		t.Fatal("Check reported stale URLs")
	}

	if err := os.WriteFile(filepath.Join(dir, "routes.go"), []byte(`package demo

//bracket:route GET /users/{id} -> Show
`), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if result.URLs != 0 || !result.URLsChanged {
		t.Fatalf("result after removing name = %+v", result)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("urls_gen.go still exists: %v", err)
	}
}
