package load

import (
	"fmt"
	"go/build"
	"go/importer"
	"go/types"
	"io"
	"os"
)

// EnsureTypes resolves and caches the package's type information. Type errors
// are recorded in TypeErrors; a non-nil return means loading failed entirely.
func (p *Package) EnsureTypes() error {
	if p.types != nil {
		return nil
	}

	listed, err := list(p.Dir, true)
	if err != nil {
		return err
	}
	exports := make(map[string]string, len(listed))
	for _, pkg := range listed {
		if pkg.Export != "" {
			exports[pkg.ImportPath] = pkg.Export
		}
	}
	if target := targetPackage(listed); target != nil && p.ImportPath == "" {
		p.ImportPath = target.ImportPath
	}

	importer := importer.ForCompiler(p.Fset, "gc", func(path string) (io.ReadCloser, error) {
		export, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("no export data for %q", path)
		}
		return os.Open(export)
	})

	var typeErrors []error
	config := types.Config{
		Importer: importer,
		Error:    func(err error) { typeErrors = append(typeErrors, err) },
		Sizes:    types.SizesFor("gc", build.Default.GOARCH),
	}
	pkg, checkErr := config.Check(p.ImportPath, p.Fset, p.Files, nil)
	p.types = pkg
	p.TypeErrors = typeErrors
	if pkg == nil {
		if checkErr != nil {
			return checkErr
		}
		return fmt.Errorf("type check %s failed", p.ImportPath)
	}
	return nil
}

// Types returns the cached type package, or nil before EnsureTypes is called.
func (p *Package) Types() *types.Package {
	return p.types
}
