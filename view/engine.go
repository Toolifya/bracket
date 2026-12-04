package view

import (
	"fmt"
	"html/template"
	"io/fs"
	"sort"
	"strings"
)

const (
	layoutName  = "layout"
	contentName = "content"
)

// File maps a template name to a path inside an fs.FS.
type File struct {
	Name string
	Path string
}

// Spec describes the templates compiled by New. Layout is optional; when set
// it is parsed as the "layout" template and pages are rendered as its
// "content" template.
type Spec struct {
	Layout   string
	Partials []File
	Pages    []File
}

// Option configures an Engine.
type Option func(*config)

type config struct {
	funcs template.FuncMap
}

// WithFuncs registers functions before templates are parsed. The map is copied;
// callers may mutate theirs afterwards.
func WithFuncs(funcs template.FuncMap) Option {
	return func(cfg *config) {
		if len(funcs) == 0 {
			return
		}
		if cfg.funcs == nil {
			cfg.funcs = make(template.FuncMap, len(funcs))
		}
		for name, function := range funcs {
			cfg.funcs[name] = function
		}
	}
}

// Engine holds pages compiled with their layout and partials. It is safe for
// concurrent use after New returns.
type Engine struct {
	pages map[string]*compiledPage
	names []string
}

type compiledPage struct {
	template *template.Template
	target   string
}

// New compiles every file in spec against fsys. Page and partial paths are
// explicit, so New never walks a directory.
func New(fsys fs.FS, spec Spec, options ...Option) (*Engine, error) {
	if fsys == nil {
		return nil, ErrNilFS
	}
	if len(spec.Pages) == 0 {
		return nil, fmt.Errorf("%w: no pages", ErrInvalidSpec)
	}

	cfg := &config{}
	for _, option := range options {
		if option != nil {
			option(cfg)
		}
	}

	if spec.Layout != "" {
		if err := validPath(spec.Layout); err != nil {
			return nil, fmt.Errorf("%w: layout: %v", ErrInvalidSpec, err)
		}
	}

	seen := make(map[string]bool, len(spec.Pages)+len(spec.Partials))
	for _, page := range spec.Pages {
		if err := validName(page.Name); err != nil {
			return nil, fmt.Errorf("%w: page %q: %v", ErrInvalidSpec, page.Name, err)
		}
		if seen[page.Name] {
			return nil, fmt.Errorf("%w: duplicate template name %q", ErrInvalidSpec, page.Name)
		}
		if err := validPath(page.Path); err != nil {
			return nil, fmt.Errorf("%w: page %q: %v", ErrInvalidSpec, page.Name, err)
		}
		seen[page.Name] = true
	}
	for _, partial := range spec.Partials {
		if err := validName(partial.Name); err != nil {
			return nil, fmt.Errorf("%w: partial %q: %v", ErrInvalidSpec, partial.Name, err)
		}
		if seen[partial.Name] {
			return nil, fmt.Errorf("%w: duplicate template name %q", ErrInvalidSpec, partial.Name)
		}
		if err := validPath(partial.Path); err != nil {
			return nil, fmt.Errorf("%w: partial %q: %v", ErrInvalidSpec, partial.Name, err)
		}
		seen[partial.Name] = true
	}

	base := template.New(layoutName)
	if err := applyFuncs(base, cfg.funcs); err != nil {
		return nil, err
	}

	if spec.Layout != "" {
		source, err := readTemplate(fsys, spec.Layout)
		if err != nil {
			return nil, err
		}
		if _, err := base.Parse(string(source)); err != nil {
			return nil, &TemplateError{Path: spec.Layout, Err: err}
		}
	}

	for _, partial := range spec.Partials {
		source, err := readTemplate(fsys, partial.Path)
		if err != nil {
			return nil, err
		}
		if _, err := base.New(partial.Name).Parse(string(source)); err != nil {
			return nil, &TemplateError{Path: partial.Path, Err: err}
		}
	}

	engine := &Engine{
		pages: make(map[string]*compiledPage, len(spec.Pages)),
		names: make([]string, 0, len(spec.Pages)),
	}
	for _, page := range spec.Pages {
		source, err := readTemplate(fsys, page.Path)
		if err != nil {
			return nil, err
		}
		compiled, err := base.Clone()
		if err != nil {
			return nil, &TemplateError{Path: page.Path, Err: err}
		}
		target := layoutName
		parseName := contentName
		if spec.Layout == "" {
			target = page.Name
			parseName = page.Name
		}
		if _, err := compiled.New(parseName).Parse(string(source)); err != nil {
			return nil, &TemplateError{Path: page.Path, Err: err}
		}
		engine.pages[page.Name] = &compiledPage{template: compiled, target: target}
		engine.names = append(engine.names, page.Name)
	}
	sort.Strings(engine.names)
	return engine, nil
}

func applyFuncs(t *template.Template, funcs template.FuncMap) (err error) {
	if len(funcs) == 0 {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: template functions: %v", ErrInvalidSpec, recovered)
		}
	}()
	t.Funcs(funcs)
	return nil
}

func readTemplate(fsys fs.FS, path string) ([]byte, error) {
	source, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, &TemplateError{Path: path, Err: err}
	}
	return source, nil
}

func validPath(path string) error {
	if path == "" {
		return fmt.Errorf("path is empty")
	}
	if !fs.ValidPath(path) {
		return fmt.Errorf("path %q is not a clean fs path", path)
	}
	return nil
}

func validName(name string) error {
	switch name {
	case "":
		return fmt.Errorf("name is empty")
	case layoutName, contentName:
		return fmt.Errorf("name %q is reserved", name)
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return fmt.Errorf("name %q must not start or end with '/'", name)
	}
	if strings.HasSuffix(name, ".html") {
		return fmt.Errorf("name %q must not include the .html suffix", name)
	}
	for _, segment := range strings.Split(name, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("name %q contains an invalid segment", name)
		}
		for index := 0; index < len(segment); index++ {
			character := segment[index]
			switch {
			case character >= 'a' && character <= 'z':
			case character >= 'A' && character <= 'Z':
			case character >= '0' && character <= '9':
			case character == '_', character == '-', character == '.', character == ':':
			default:
				return fmt.Errorf("name %q may only contain letters, digits, '_', '-', '.', ':' and '/'", name)
			}
		}
	}
	return nil
}
