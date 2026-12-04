package scheduler

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
	runtimescheduler "github.com/Toolifya/bracket/scheduler"
)

// Scan collects schedule directives, validates their signatures and cron
// expressions, and returns them ordered by name.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name}
	found, err := directives(pkg)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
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

	if object := typed.Scope().Lookup("Schedules"); object != nil {
		return nil, fmt.Errorf("%s: bracket: identifier Schedules is reserved for the generated task list",
			pkg.Fset.Position(object.Pos()))
	}

	for _, candidate := range found {
		if err := validateName(candidate.name); err != nil {
			return nil, fmt.Errorf("%s: %w", candidate.pos, err)
		}
		schedule, err := runtimescheduler.Parse(candidate.cron)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", candidate.pos, err)
		}
		object, ok := typed.Scope().Lookup(candidate.decl.Name.Name).(*types.Func)
		if !ok {
			return nil, fmt.Errorf("%s: bracket: scheduled function %s could not be resolved",
				candidate.pos, candidate.decl.Name.Name)
		}
		signature, ok := object.Type().(*types.Signature)
		if !ok || !validSignature(signature) {
			return nil, fmt.Errorf("%s: bracket: scheduled function %s must have signature func(context.Context) error",
				candidate.pos, candidate.decl.Name.Name)
		}
		model.Tasks = append(model.Tasks, Task{
			Name: candidate.name,
			Cron: schedule.String(),
			Func: candidate.decl.Name.Name,
			Pos:  candidate.pos,
		})
	}

	sort.SliceStable(model.Tasks, func(left, right int) bool {
		return model.Tasks[left].Name < model.Tasks[right].Name
	})
	for index := 1; index < len(model.Tasks); index++ {
		previous := model.Tasks[index-1]
		current := model.Tasks[index]
		if previous.Name == current.Name {
			return nil, fmt.Errorf("%s: bracket: duplicate scheduled task name %q (already declared at %s)",
				current.Pos, current.Name, previous.Pos)
		}
	}
	return model, nil
}

type candidate struct {
	decl *ast.FuncDecl
	name string
	cron string
	pos  token.Position
}

func directives(pkg *load.Package) ([]candidate, error) {
	var found []candidate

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
				args, ok := annotation.Args(comment.Text, annotation.Schedule)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				function, ok := documented[group]
				if !ok {
					return nil, fmt.Errorf("%s: bracket: //bracket:schedule must be in the doc comment of a function", pos)
				}
				if function.Recv != nil {
					return nil, fmt.Errorf("%s: bracket: scheduled task %s must be a package-level function, not a method",
						pos, function.Name.Name)
				}
				if function.Body == nil {
					return nil, fmt.Errorf("%s: bracket: scheduled function %s must have a body",
						pos, function.Name.Name)
				}
				if previous, duplicate := seen[function]; duplicate {
					return nil, fmt.Errorf("%s: bracket: function %s already has a schedule directive at %s",
						pos, function.Name.Name, previous)
				}
				name, cron, err := splitArgs(args)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", pos, err)
				}
				seen[function] = pos
				found = append(found, candidate{decl: function, name: name, cron: cron, pos: pos})
			}
		}
	}
	return found, nil
}

func splitArgs(args string) (string, string, error) {
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return "", "", errors.New("bracket: schedule name is empty")
	}
	if len(fields) == 1 {
		return "", "", errors.New("bracket: schedule directive needs NAME followed by a cron expression")
	}
	return fields[0], strings.Join(fields[1:], " "), nil
}

func validateName(name string) error {
	for index := 0; index < len(name); index++ {
		character := name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '_', character == '-', character == '.', character == ':':
		default:
			return fmt.Errorf("bracket: scheduled task name %q may only contain letters, digits, '_', '-', '.' and ':'", name)
		}
	}
	return nil
}

func validSignature(signature *types.Signature) bool {
	if signature == nil || signature.Recv() != nil || signature.TypeParams().Len() > 0 || signature.Variadic() {
		return false
	}
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 {
		return false
	}
	if !isNamedType(signature.Params().At(0).Type(), "context", "Context", false) {
		return false
	}
	return types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}

func isNamedType(typ types.Type, path, name string, pointer bool) bool {
	typ = types.Unalias(typ)
	_, isPointer := typ.(*types.Pointer)
	if isPointer != pointer {
		return false
	}
	if pointer {
		typ = types.Unalias(typ.(*types.Pointer).Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}
