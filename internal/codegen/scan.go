package codegen

import (
	"fmt"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

// OutputFile is the generated routes file name inside each package.
const OutputFile = load.RoutesFile

// Package is a scanned Go package and its declared routes.
type Package struct {
	Name   string
	Dir    string
	Routes []Route

	loaded *load.Package
}

// Scan parses the buildable Go files in dir and collects route directives.
func Scan(dir string) (Package, error) {
	loaded, err := load.Load(dir, load.RoutesFile, load.URLsFile, load.ContainerFile, load.ValidateFile, load.BindFile, load.MigrationsFile, load.CommandsFile, load.SchedulesFile, load.PoliciesFile, load.ViewsFile, load.EventsFile, load.ModelsFile)
	if err != nil {
		return Package{}, fmt.Errorf("scan: %w", err)
	}

	scanned := Package{Name: loaded.Name, Dir: loaded.Dir, loaded: loaded}
	seen := make(map[string]Route)
	names := make(map[string]Route)
	urlMethods := make(map[string]Route)

	for index, file := range loaded.Files {
		if loaded.FileNames[index] == OutputFile {
			continue
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				args, ok := annotation.Args(comment.Text, annotation.Route)
				if !ok {
					continue
				}
				pos := loaded.Fset.Position(comment.Slash)
				route, err := parseAnnotation(args, pos)
				if err != nil {
					return Package{}, fmt.Errorf("%s: %w", pos, err)
				}
				key := route.Method + " " + route.signature
				if previous, duplicate := seen[key]; duplicate {
					return Package{}, fmt.Errorf(
						"%s: duplicate route %s %s (already declared at %s)",
						pos, route.Method, route.Pattern, previous.Pos,
					)
				}
				seen[key] = route
				if route.Name != "" {
					if previous, duplicate := names[route.Name]; duplicate {
						return Package{}, fmt.Errorf(
							"%s: duplicate route name %q (already declared at %s)",
							pos, route.Name, previous.Pos,
						)
					}
					if previous, duplicate := urlMethods[route.URLMethod]; duplicate {
						return Package{}, fmt.Errorf(
							"%s: route name %q maps to %s, already used by %q at %s",
							pos, route.Name, route.URLMethod, previous.Name, previous.Pos,
						)
					}
					names[route.Name] = route
					urlMethods[route.URLMethod] = route
				}
				scanned.Routes = append(scanned.Routes, route)
			}
		}
	}

	return scanned, nil
}
