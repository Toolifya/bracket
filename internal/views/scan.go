package views

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects //bracket:view directives, checks that every page and layout
// file exists and discovers partials under views/partials.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name, Layout: LayoutFile}

	var (
		candidates []Page
		seen       = make(map[string]Page)
	)

	for _, file := range pkg.Files {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				name, ok := annotation.Args(comment.Text, annotation.View)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				if err := validateName(name); err != nil {
					return nil, fmt.Errorf("%s: %w", pos, err)
				}
				if strings.HasPrefix(name, "partials/") {
					return nil, fmt.Errorf("%s: bracket: view name %q must not use the partials/ prefix", pos, name)
				}
				if previous, duplicate := seen[name]; duplicate {
					return nil, fmt.Errorf("%s: bracket: duplicate view name %q (already declared at %s)",
						pos, name, previous.Pos)
				}
				page := Page{Name: name, Path: path.Join(RootDir, name+".html"), Pos: pos}
				seen[name] = page
				candidates = append(candidates, page)
			}
		}
	}

	if len(candidates) == 0 {
		return model, nil
	}

	if err := pkg.EnsureTypes(); err != nil {
		return nil, err
	}
	typed := pkg.Types()
	if typed == nil {
		return nil, fmt.Errorf("bracket: type information unavailable for %s", pkg.Dir)
	}
	model.PackagePath = pkg.ImportPath
	for _, name := range []string{NewFunc, NewFuncWith, FilesIdent} {
		if object := typed.Scope().Lookup(name); object != nil {
			return nil, fmt.Errorf("%s: bracket: identifier %s is reserved for generated views",
				pkg.Fset.Position(object.Pos()), name)
		}
	}

	for _, page := range candidates {
		if err := requireFile(pkg.Dir, page.Path); err != nil {
			return nil, fmt.Errorf("%s: bracket: view %q: %w", page.Pos, page.Name, err)
		}
		model.Pages = append(model.Pages, page)
	}
	if err := requireFile(pkg.Dir, LayoutFile); err != nil {
		return nil, fmt.Errorf("bracket: layout: %w", err)
	}

	partials, err := scanPartials(pkg.Dir)
	if err != nil {
		return nil, err
	}
	model.Partials = partials

	sort.SliceStable(model.Pages, func(left, right int) bool {
		return model.Pages[left].Name < model.Pages[right].Name
	})
	return model, nil
}

func scanPartials(dir string) ([]Partial, error) {
	root := filepath.Join(dir, filepath.FromSlash(PartialsDir))
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("bracket: partials: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("bracket: partials: %s is not a directory", PartialsDir)
	}

	var partials []Partial
	err = filepath.WalkDir(root, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".html" {
			return nil
		}
		relative, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		name := "partials/" + strings.TrimSuffix(relative, ".html")
		if err := validateName(name); err != nil {
			return fmt.Errorf("bracket: partial %s: %w", name, err)
		}
		partials = append(partials, Partial{
			Name: name,
			Path: path.Join(PartialsDir, relative),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("bracket: partials: %w", err)
	}
	sort.SliceStable(partials, func(left, right int) bool {
		return partials[left].Name < partials[right].Name
	})
	for index := 1; index < len(partials); index++ {
		if partials[index-1].Name == partials[index].Name {
			return nil, fmt.Errorf("bracket: duplicate partial name %q", partials[index].Name)
		}
	}
	return partials, nil
}

func requireFile(dir, name string) error {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory, want a template file", name)
	}
	return nil
}

func validateName(name string) error {
	switch name {
	case "":
		return fmt.Errorf("bracket: view name is empty")
	case "layout", "content":
		return fmt.Errorf("bracket: view name %q is reserved", name)
	}
	if strings.TrimSpace(name) != name {
		return fmt.Errorf("bracket: view name %q has leading or trailing space", name)
	}
	if strings.HasSuffix(name, ".html") {
		return fmt.Errorf("bracket: view name %q must not include the .html suffix", name)
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return fmt.Errorf("bracket: view name %q must not start or end with %q", name, "/")
	}
	for _, segment := range strings.Split(name, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("bracket: view name %q contains an invalid segment", name)
		}
		for index := 0; index < len(segment); index++ {
			character := segment[index]
			switch {
			case character >= 97 && character <= 122:
			case character >= 65 && character <= 90:
			case character >= 48 && character <= 57:
			case character == 95, character == 45, character == 46, character == 58:
			default:
				return fmt.Errorf("bracket: view name %q may only contain letters, digits, '_', '-', '.', ':' and '/'", name)
			}
		}
	}
	return nil
}
