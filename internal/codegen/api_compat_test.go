package codegen

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestGeneratedAPIBackwardCompatibility freezes the public contract emitted by
// every generator. Üretilen kod v1 sözleşmesini korumalıdır; imza değişirse
// test bilinçli olarak kırılır ve sürüm politikası devreye girer.
func TestGeneratedAPIBackwardCompatibility(t *testing.T) {
	dir := writePackage(t, map[string]string{
		"app.go": `package demo

import (
	"context"

	"github.com/Toolifya/bracket/auth"
	"github.com/Toolifya/bracket/database"
)

//bracket:route GET /health -> Health name=health
//bracket:provide
func NewGreeter() *Greeter { return &Greeter{} }

type Greeter struct{}

//bracket:inject
type App struct {
	Greeter *Greeter
}

//bracket:command hello
func Hello(ctx context.Context, args []string) error { return nil }

//bracket:schedule cleanup * * * * *
func Cleanup(ctx context.Context) error { return nil }

//bracket:migration 001_first
func First(ctx context.Context, tx *database.Tx) error { return nil }

//bracket:policy admin
func Admin(ctx context.Context, user *auth.User) error { return nil }

//bracket:event user.registered
type UserRegistered struct {
	Email string
}

//bracket:listener user.registered
func Record(ctx context.Context, event *UserRegistered) error { return nil }

type CreateUser struct {
	Name string "json:\"name\" form:\"name\" validate:\"required\""
}

func Health() {}
`,
		"views.go": `package demo

//bracket:view home
`,
		"views/layout.html": `<!doctype html>{{template "content" .}}`,
		"views/home.html":   `<h1>home</h1>`,
	})

	if _, err := Generate(dir); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	actual := generatedAPI(t, dir)
	golden := filepath.Join("testdata", "generated_api.txt")
	if os.Getenv("UPDATE_GENERATED_API") == "1" {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(actual), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read %s: %v (run UPDATE_GENERATED_API=1 go test ./internal/codegen -run TestGeneratedAPIBackwardCompatibility)", golden, err)
	}
	if actual != string(want) {
		t.Fatalf("generated API changed:\n--- got ---\n%s\n--- want ---\n%s", actual, want)
	}
}

func generatedAPI(t *testing.T, dir string) string {
	t.Helper()
	files := []string{
		"routes_gen.go",
		"urls_gen.go",
		"container_gen.go",
		"validate_gen.go",
		"bind_gen.go",
		"migrations_gen.go",
		"commands_gen.go",
		"schedules_gen.go",
		"policies_gen.go",
		"views_gen.go",
		"events_gen.go",
	}
	fset := token.NewFileSet()
	var declarations []string
	for _, name := range files {
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.FuncDecl:
				if !typed.Name.IsExported() {
					continue
				}
				clone := *typed
				clone.Doc = nil
				clone.Body = nil
				declarations = append(declarations, formatDeclaration(t, fset, &clone))
			case *ast.GenDecl:
				switch typed.Tok {
				case token.TYPE:
					for _, specification := range typed.Specs {
						typedSpec, ok := specification.(*ast.TypeSpec)
						if !ok || !typedSpec.Name.IsExported() {
							continue
						}
						clone := *typedSpec
						clone.Doc = nil
						clone.Comment = nil
						if structure, ok := clone.Type.(*ast.StructType); ok {
							clone.Type = publicFields(structure)
						}
						declaration := &ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{&clone}}
						declarations = append(declarations, formatDeclaration(t, fset, declaration))
					}
				case token.CONST, token.VAR:
					var specifications []ast.Spec
					for _, specification := range typed.Specs {
						typedSpec, ok := specification.(*ast.ValueSpec)
						if !ok || !anyExported(typedSpec.Names) {
							continue
						}
						clone := *typedSpec
						clone.Doc = nil
						clone.Comment = nil
						specifications = append(specifications, &clone)
					}
					if len(specifications) > 0 {
						declaration := &ast.GenDecl{Tok: typed.Tok, Specs: specifications}
						declarations = append(declarations, formatDeclaration(t, fset, declaration))
					}
				}
			}
		}
	}
	sort.Strings(declarations)
	return strings.Join(declarations, "\n\n") + "\n"
}

func publicFields(structure *ast.StructType) *ast.StructType {
	clone := *structure
	fields := &ast.FieldList{Opening: structure.Fields.Opening, Closing: structure.Fields.Closing}
	for _, field := range structure.Fields.List {
		if len(field.Names) == 0 {
			fields.List = append(fields.List, field)
			continue
		}
		var names []*ast.Ident
		for _, name := range field.Names {
			if name.IsExported() {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		fieldClone := *field
		fieldClone.Names = names
		fields.List = append(fields.List, &fieldClone)
	}
	clone.Fields = fields
	return &clone
}

func anyExported(names []*ast.Ident) bool {
	for _, name := range names {
		if name.IsExported() {
			return true
		}
	}
	return false
}

func formatDeclaration(t *testing.T, fset *token.FileSet, declaration ast.Decl) string {
	t.Helper()
	var buffer bytes.Buffer
	if err := format.Node(&buffer, fset, declaration); err != nil {
		t.Fatalf("format generated declaration: %v", err)
	}
	return strings.TrimSpace(buffer.String())
}
