package policy

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects policy directives, validates their signatures and returns
// them ordered by name.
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

	for _, name := range []string{"Policies", "CheckPolicy"} {
		if object := typed.Scope().Lookup(name); object != nil {
			return nil, fmt.Errorf("%s: bracket: identifier %s is reserved for generated policies",
				pkg.Fset.Position(object.Pos()), name)
		}
	}

	for _, candidate := range found {
		if err := validateName(candidate.name); err != nil {
			return nil, fmt.Errorf("%s: %w", candidate.pos, err)
		}
		object, ok := typed.Scope().Lookup(candidate.decl.Name.Name).(*types.Func)
		if !ok {
			return nil, fmt.Errorf("%s: bracket: policy function %s could not be resolved",
				candidate.pos, candidate.decl.Name.Name)
		}
		signature, ok := object.Type().(*types.Signature)
		if !ok || !validSignature(signature) {
			return nil, fmt.Errorf("%s: bracket: policy function %s must have signature func(context.Context, *auth.User) error",
				candidate.pos, candidate.decl.Name.Name)
		}
		model.Policies = append(model.Policies, Policy{
			Name: candidate.name,
			Func: candidate.decl.Name.Name,
			Pos:  candidate.pos,
		})
	}

	sort.SliceStable(model.Policies, func(left, right int) bool {
		return model.Policies[left].Name < model.Policies[right].Name
	})
	for index := 1; index < len(model.Policies); index++ {
		previous := model.Policies[index-1]
		current := model.Policies[index]
		if previous.Name == current.Name {
			return nil, fmt.Errorf("%s: bracket: duplicate policy name %q (already declared at %s)",
				current.Pos, current.Name, previous.Pos)
		}
	}
	return model, nil
}

type candidate struct {
	decl *ast.FuncDecl
	name string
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
				name, ok := annotation.Args(comment.Text, annotation.Policy)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				function, ok := documented[group]
				if !ok {
					return nil, fmt.Errorf("%s: bracket: //bracket:policy must be in the doc comment of a function", pos)
				}
				if function.Recv != nil {
					return nil, fmt.Errorf("%s: bracket: policy %s must be a package-level function, not a method",
						pos, function.Name.Name)
				}
				if function.Body == nil {
					return nil, fmt.Errorf("%s: bracket: policy function %s must have a body",
						pos, function.Name.Name)
				}
				if previous, duplicate := seen[function]; duplicate {
					return nil, fmt.Errorf("%s: bracket: function %s already has a policy directive at %s",
						pos, function.Name.Name, previous)
				}
				if name == "" {
					return nil, fmt.Errorf("%s: bracket: policy name is empty", pos)
				}
				seen[function] = pos
				found = append(found, candidate{decl: function, name: name, pos: pos})
			}
		}
	}
	return found, nil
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
			return fmt.Errorf("bracket: policy name %q may only contain letters, digits, '_', '-', '.' and ':'", name)
		}
	}
	return nil
}

func validSignature(signature *types.Signature) bool {
	if signature == nil || signature.Recv() != nil || signature.TypeParams().Len() > 0 || signature.Variadic() {
		return false
	}
	if signature.Params().Len() != 2 || signature.Results().Len() != 1 {
		return false
	}
	if !isNamedType(signature.Params().At(0).Type(), "context", "Context", false) {
		return false
	}
	if !isNamedType(signature.Params().At(1).Type(), "github.com/Toolifya/bracket/auth", "User", true) {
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
