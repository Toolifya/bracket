package event

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

const maxNameLength = 255

// Scan collects event and listener directives, validates their types and
// signatures, and returns them ordered deterministically.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name}

	events, err := eventDirectives(pkg)
	if err != nil {
		return nil, err
	}
	listeners, err := listenerDirectives(pkg)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 && len(listeners) == 0 {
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

	for _, name := range []string{"Events", "NewEvents"} {
		if object := typed.Scope().Lookup(name); object != nil {
			return nil, fmt.Errorf("%s: bracket: identifier %s is reserved for generated events",
				pkg.Fset.Position(object.Pos()), name)
		}
	}

	references := make(map[string]eventReference, len(events))
	typesByName := make(map[string]Event, len(events))
	for _, candidate := range events {
		if err := validateName(candidate.name); err != nil {
			return nil, fmt.Errorf("%s: %w", candidate.pos, err)
		}
		named, err := eventType(typed, candidate)
		if err != nil {
			return nil, err
		}
		if err := validateGeneratedIdentifier(candidate.pos, "event type", candidate.typeName); err != nil {
			return nil, err
		}
		if previous, duplicate := typesByName[candidate.typeName]; duplicate {
			return nil, fmt.Errorf("%s: bracket: event type %s already represents %q (declared at %s)",
				candidate.pos, candidate.typeName, previous.Name, previous.Pos)
		}
		if previous, duplicate := references[candidate.name]; duplicate {
			return nil, fmt.Errorf("%s: bracket: duplicate event name %q (already declared at %s)",
				candidate.pos, candidate.name, previous.event.Pos)
		}
		declared := Event{Name: candidate.name, Type: candidate.typeName, Pos: candidate.pos}
		model.Events = append(model.Events, declared)
		typesByName[candidate.typeName] = declared
		references[candidate.name] = eventReference{event: declared, named: named}
	}

	sort.SliceStable(model.Events, func(left, right int) bool {
		return model.Events[left].Name < model.Events[right].Name
	})

	seenFunctions := make(map[*ast.FuncDecl]token.Position, len(listeners))
	for _, candidate := range listeners {
		if previous, duplicate := seenFunctions[candidate.decl]; duplicate {
			return nil, fmt.Errorf("%s: bracket: function %s already has a listener directive at %s",
				candidate.pos, candidate.decl.Name.Name, previous)
		}
		seenFunctions[candidate.decl] = candidate.pos
		if err := validateGeneratedIdentifier(candidate.pos, "listener function", candidate.decl.Name.Name); err != nil {
			return nil, err
		}

		reference, ok := references[candidate.event]
		if !ok {
			return nil, fmt.Errorf("%s: bracket: listener event %q is not declared",
				candidate.pos, candidate.event)
		}
		object, ok := typed.Scope().Lookup(candidate.decl.Name.Name).(*types.Func)
		if !ok {
			return nil, fmt.Errorf("%s: bracket: listener function %s could not be resolved",
				candidate.pos, candidate.decl.Name.Name)
		}
		signature, ok := object.Type().(*types.Signature)
		if !ok || !validListenerSignature(signature, reference.named) {
			return nil, fmt.Errorf("%s: bracket: listener function %s must have signature func(context.Context, *%s) error",
				candidate.pos, candidate.decl.Name.Name, reference.event.Type)
		}
		model.Listeners = append(model.Listeners, Listener{
			Event: candidate.event,
			Func:  candidate.decl.Name.Name,
			Pos:   candidate.pos,
		})
	}

	sort.SliceStable(model.Listeners, func(left, right int) bool {
		if model.Listeners[left].Event == model.Listeners[right].Event {
			return model.Listeners[left].Func < model.Listeners[right].Func
		}
		return model.Listeners[left].Event < model.Listeners[right].Event
	})
	return model, nil
}

type eventReference struct {
	event Event
	named *types.Named
}

type eventCandidate struct {
	name     string
	typeName string
	pos      token.Position
}

func eventDirectives(pkg *load.Package) ([]eventCandidate, error) {
	var found []eventCandidate

	for _, file := range pkg.Files {
		documented := make(map[*ast.CommentGroup][]*ast.TypeSpec)
		for _, declaration := range file.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok || general.Tok != token.TYPE {
				continue
			}
			specs := make([]*ast.TypeSpec, 0, len(general.Specs))
			for _, specification := range general.Specs {
				if spec, ok := specification.(*ast.TypeSpec); ok {
					specs = append(specs, spec)
				}
			}
			if general.Doc != nil {
				documented[general.Doc] = append(documented[general.Doc], specs...)
			}
			for _, spec := range specs {
				if spec.Doc != nil {
					documented[spec.Doc] = append(documented[spec.Doc], spec)
				}
			}
		}

		seen := make(map[*ast.TypeSpec]token.Position)
		for _, group := range file.Comments {
			for _, comment := range group.List {
				args, ok := annotation.Args(comment.Text, annotation.Event)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				specs, ok := documented[group]
				if !ok {
					return nil, fmt.Errorf("%s: bracket: //bracket:event must be in the doc comment of a type", pos)
				}
				if len(specs) != 1 {
					return nil, fmt.Errorf("%s: bracket: //bracket:event must document exactly one type", pos)
				}
				spec := specs[0]
				if previous, duplicate := seen[spec]; duplicate {
					return nil, fmt.Errorf("%s: bracket: type %s already has an event directive at %s",
						pos, spec.Name.Name, previous)
				}
				name, err := singleValue(args, "event name")
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pos, err)
				}
				seen[spec] = pos
				found = append(found, eventCandidate{name: name, typeName: spec.Name.Name, pos: pos})
			}
		}
	}
	return found, nil
}

type listenerCandidate struct {
	decl  *ast.FuncDecl
	event string
	pos   token.Position
}

func listenerDirectives(pkg *load.Package) ([]listenerCandidate, error) {
	var found []listenerCandidate

	for _, file := range pkg.Files {
		documented := make(map[*ast.CommentGroup]*ast.FuncDecl)
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Doc == nil {
				continue
			}
			documented[function.Doc] = function
		}

		seen := make(map[*ast.FuncDecl]token.Position)
		for _, group := range file.Comments {
			for _, comment := range group.List {
				args, ok := annotation.Args(comment.Text, annotation.Listener)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				function, ok := documented[group]
				if !ok {
					return nil, fmt.Errorf("%s: bracket: //bracket:listener must be in the doc comment of a function", pos)
				}
				if function.Recv != nil {
					return nil, fmt.Errorf("%s: bracket: listener %s must be a package-level function, not a method",
						pos, function.Name.Name)
				}
				if function.Body == nil {
					return nil, fmt.Errorf("%s: bracket: listener function %s must have a body",
						pos, function.Name.Name)
				}
				if previous, duplicate := seen[function]; duplicate {
					return nil, fmt.Errorf("%s: bracket: function %s already has a listener directive at %s",
						pos, function.Name.Name, previous)
				}
				event, err := singleValue(args, "listener event name")
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pos, err)
				}
				seen[function] = pos
				found = append(found, listenerCandidate{decl: function, event: event, pos: pos})
			}
		}
	}
	return found, nil
}

func singleValue(args, label string) (string, error) {
	fields := strings.Fields(args)
	switch len(fields) {
	case 0:
		return "", fmt.Errorf("bracket: %s is empty", label)
	case 1:
		return fields[0], nil
	default:
		return "", fmt.Errorf("bracket: %s expects a single value", label)
	}
}

func eventType(typed *types.Package, candidate eventCandidate) (*types.Named, error) {
	object, ok := typed.Scope().Lookup(candidate.typeName).(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: event type %s could not be resolved",
			candidate.pos, candidate.typeName)
	}
	if object.IsAlias() {
		return nil, fmt.Errorf("%s: bracket: event type %s must be a defined struct type, not an alias",
			candidate.pos, candidate.typeName)
	}
	named, ok := object.Type().(*types.Named)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: event type %s must be a named struct type",
			candidate.pos, candidate.typeName)
	}
	if named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
		return nil, fmt.Errorf("%s: bracket: event type %s must not be generic",
			candidate.pos, candidate.typeName)
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return nil, fmt.Errorf("%s: bracket: event type %s must be a struct",
			candidate.pos, candidate.typeName)
	}
	return named, nil
}

func validListenerSignature(signature *types.Signature, event *types.Named) bool {
	if signature == nil || signature.Recv() != nil || signature.TypeParams().Len() > 0 || signature.Variadic() {
		return false
	}
	if signature.Params().Len() != 2 || signature.Results().Len() != 1 {
		return false
	}
	if !isNamedType(signature.Params().At(0).Type(), "context", "Context") {
		return false
	}
	if !types.Identical(types.Unalias(signature.Params().At(1).Type()), types.NewPointer(event)) {
		return false
	}
	return types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}

func isNamedType(typ types.Type, path, name string) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}

func validateGeneratedIdentifier(pos token.Position, kind, name string) error {
	switch name {
	case "context", "fmt", "event":
		return fmt.Errorf("%s: bracket: %s name %q collides with an import used by events_gen.go",
			pos, kind, name)
	default:
		return nil
	}
}

func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("bracket: event name is empty")
	}
	if len(name) > maxNameLength {
		return fmt.Errorf("bracket: event name %q exceeds %d bytes", name, maxNameLength)
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '_', character == '-', character == '.', character == ':':
		default:
			return fmt.Errorf("bracket: event name %q may only contain letters, digits, '_', '-', '.' and ':'", name)
		}
	}
	return nil
}
