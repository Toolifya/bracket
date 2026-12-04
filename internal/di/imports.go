package di

import (
	"fmt"
	"go/types"
	"path"
	"sort"
	"strconv"
)

type importEntry struct {
	path  string
	name  string
	alias string
}

type importSet struct {
	currentPath string
	entries     map[string]importEntry
	used        map[string]bool
}

func newImportSet(currentPath string, reserved []string) *importSet {
	set := &importSet{
		currentPath: currentPath,
		entries:     make(map[string]importEntry),
		used:        make(map[string]bool),
	}
	for _, name := range predeclaredNames {
		set.used[name] = true
	}
	for _, name := range generatedNames {
		set.used[name] = true
	}
	for _, name := range reserved {
		set.used[name] = true
	}
	return set
}

// Names used by generated code that must not be shadowed by imports.
var predeclaredNames = []string{
	"any", "append", "bool", "byte", "cap", "clear", "close", "comparable",
	"complex", "complex64", "complex128", "copy", "delete", "error", "false",
	"float32", "float64", "imag", "int", "int8", "int16", "int32", "int64",
	"iota", "len", "make", "max", "min", "new", "nil", "panic", "print",
	"println", "real", "recover", "rune", "string", "true", "uint", "uint8",
	"uint16", "uint32", "uint64", "uintptr",
}

var generatedNames = []string{
	"Container", "NewContainer", "bracketLoadConfig",
}

func (s *importSet) qualifier(pkg *types.Package) string {
	if pkg == nil || pkg.Path() == s.currentPath {
		return ""
	}
	return s.add(pkg.Path(), pkg.Name())
}

func (s *importSet) add(importPath, name string) string {
	if entry, exists := s.entries[importPath]; exists {
		return entry.alias
	}
	if name == "" {
		name = path.Base(importPath)
	}
	alias := name
	for suffix := 2; s.used[alias]; suffix++ {
		alias = name + strconv.Itoa(suffix)
	}
	s.used[alias] = true
	s.entries[importPath] = importEntry{path: importPath, name: name, alias: alias}
	return alias
}

func (s *importSet) render() []string {
	paths := make([]string, 0, len(s.entries))
	for importPath := range s.entries {
		paths = append(paths, importPath)
	}
	sort.Strings(paths)

	lines := make([]string, 0, len(paths))
	for _, importPath := range paths {
		entry := s.entries[importPath]
		if entry.alias == entry.name {
			lines = append(lines, strconv.Quote(importPath))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %s", entry.alias, strconv.Quote(importPath)))
	}
	return lines
}
