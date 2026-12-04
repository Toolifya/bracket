// Package load parses a Go package and, on demand, resolves its type
// information. It is used by the code generator only.
package load

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
)

// Package is a parsed buildable Go package.
type Package struct {
	Name       string
	Dir        string
	ImportPath string
	Fset       *token.FileSet
	Files      []*ast.File
	FileNames  []string
	TypeErrors []error

	types   *types.Package
	exports map[string]string
}

// Load parses the active Go files in dir. Files whose base name is listed in
// exclude are skipped so stale generated output cannot break regeneration.
func Load(dir string, exclude ...string) (*Package, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	buildPkg, err := build.Default.ImportDir(abs, 0)
	if err != nil {
		return nil, &PackageError{Dir: abs, Message: err.Error()}
	}

	skip := make(map[string]bool, len(exclude))
	for _, name := range exclude {
		skip[name] = true
	}

	files := append([]string(nil), buildPkg.GoFiles...)
	files = append(files, buildPkg.CgoFiles...)
	sort.Strings(files)

	fset := token.NewFileSet()
	pkg := &Package{
		Name: buildPkg.Name,
		Dir:  abs,
		Fset: fset,
	}
	for _, name := range files {
		if skip[name] {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(abs, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		pkg.Files = append(pkg.Files, file)
		pkg.FileNames = append(pkg.FileNames, name)
	}
	if len(pkg.Files) == 0 {
		return nil, &PackageError{Dir: abs, Message: "no buildable Go files after exclusions"}
	}
	return pkg, nil
}

// PackageError describes a package discovery failure.
type PackageError struct {
	Dir     string
	Message string
}

func (e *PackageError) Error() string {
	return "load " + e.Dir + ": " + e.Message
}
