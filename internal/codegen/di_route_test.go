package codegen

import (
	"strings"
	"testing"

	"github.com/Toolifya/bracket/internal/di"
)

func TestScanDIHandler(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"routes.go": `package demo

//bracket:route GET /todos -> @TodoController.Index
`,
	})
	pkg, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	route := pkg.Routes[0]
	if route.DIController != "TodoController" || route.DIMethod != "Index" {
		t.Fatalf("route = %+v", route)
	}
	if route.Handler != "@TodoController.Index" {
		t.Fatalf("handler = %q", route.Handler)
	}
}

func TestScanDIHandlerErrors(t *testing.T) {
	for _, handler := range []string{"@TodoController", "@.Index", "@Todo-Controller.Index", "@TodoController."} {
		dir := writePackage(t, map[string]string{
			"routes.go": "package demo\n\n//bracket:route GET /todos -> " + handler + "\n",
		})
		if _, err := Scan(dir); err == nil {
			t.Fatalf("handler %q accepted", handler)
		}
	}
}

func TestRenderWithDIHandlers(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"app.go": `package demo

//bracket:provide
func NewTodoController() *TodoController { return &TodoController{} }

type TodoController struct{}

//bracket:route GET /todos -> @TodoController.Index
`,
	})
	pkg, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	model, err := di.Scan(pkg.loaded)
	if err != nil {
		t.Fatal(err)
	}
	source, err := RenderWith(pkg, model)
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, want := range []string{
		"func RegisterRoutesWith(r *http.Router, container *Container)",
		"container, err := NewContainer()",
		"r.Get(\"/todos\", container.TodoController.Index)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
}

func TestRenderWithDIHandlerErrors(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"routes.go": `package demo

//bracket:route GET /todos -> @MissingController.Index
`,
	})
	pkg, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	model, err := di.Scan(pkg.loaded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RenderWith(pkg, model); err == nil || !strings.Contains(err.Error(), "no //bracket:provide") {
		t.Fatalf("RenderWith error = %v", err)
	}
	if _, err := Render(pkg); err == nil || !strings.Contains(err.Error(), "needs a container provider") {
		t.Fatalf("Render error = %v", err)
	}
}
