package console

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

// Scan collects command directives, validates their signatures and returns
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

	for _, reserved := range []string{"Commands", "CommandsWith"} {
		if object := typed.Scope().Lookup(reserved); object != nil {
			return nil, fmt.Errorf("%s: bracket: identifier %s is reserved for the generated command list",
				pkg.Fset.Position(object.Pos()), reserved)
		}
	}

	for _, candidate := range found {
		if err := validateName(candidate.name); err != nil {
			return nil, fmt.Errorf("%s: %w", candidate.pos, err)
		}
		if candidate.diController == "" {
			object, ok := typed.Scope().Lookup(candidate.decl.Name.Name).(*types.Func)
			if !ok {
				return nil, fmt.Errorf("%s: bracket: command function %s could not be resolved",
					candidate.pos, candidate.decl.Name.Name)
			}
			signature, ok := object.Type().(*types.Signature)
			if !ok || !validSignature(signature) {
				return nil, fmt.Errorf("%s: bracket: command function %s must have signature func(context.Context, []string) error",
					candidate.pos, candidate.decl.Name.Name)
			}
			model.Commands = append(model.Commands, Command{
				Name: candidate.name,
				Func: candidate.decl.Name.Name,
				Pos:  candidate.pos,
			})
			continue
		}
		signature, err := containerMethodSignature(typed, candidate)
		if err != nil {
			return nil, err
		}
		if !validMethodSignature(signature) {
			return nil, fmt.Errorf("%s: bracket: container command %s must have signature func(context.Context, []string) error",
				candidate.pos, candidate.decl.Name.Name)
		}
		model.Commands = append(model.Commands, Command{
			Name:         candidate.name,
			DIController: candidate.diController,
			DIMethod:     candidate.diMethod,
			Pos:          candidate.pos,
		})
	}

	sort.SliceStable(model.Commands, func(left, right int) bool {
		return model.Commands[left].Name < model.Commands[right].Name
	})
	for index := 1; index < len(model.Commands); index++ {
		previous := model.Commands[index-1]
		current := model.Commands[index]
		if previous.Name == current.Name {
			return nil, fmt.Errorf("%s: bracket: duplicate command name %q (already declared at %s)",
				current.Pos, current.Name, previous.Pos)
		}
	}
	return model, nil
}

type candidate struct {
	decl         *ast.FuncDecl
	name         string
	diController string
	diMethod     string
	pos          token.Position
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
				args, ok := annotation.Args(comment.Text, annotation.Command)
				if !ok {
					continue
				}
				pos := pkg.Fset.Position(comment.Slash)
				function, ok := documented[group]
				if !ok {
					return nil, fmt.Errorf("%s: bracket: //bracket:command must be in the doc comment of a function", pos)
				}
				if function.Body == nil {
					return nil, fmt.Errorf("%s: bracket: command function %s must have a body",
						pos, function.Name.Name)
				}
				name, controller, method, err := parseDirective(args, pos)
				if err != nil {
					return nil, err
				}
				if err := checkReceiver(function, name, controller, method, pos); err != nil {
					return nil, err
				}
				if previous, duplicate := seen[function]; duplicate {
					return nil, fmt.Errorf("%s: bracket: function %s already has a command directive at %s",
						pos, function.Name.Name, previous)
				}
				seen[function] = pos
				found = append(found, candidate{
					decl:         function,
					name:         name,
					diController: controller,
					diMethod:     method,
					pos:          pos,
				})
			}
		}
	}
	return found, nil
}

// parseDirective splits "name [-> @Controller.Method]" into its parts.
func parseDirective(args string, pos token.Position) (string, string, string, error) {
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return "", "", "", fmt.Errorf("%s: bracket: command name is empty", pos)
	}
	name := fields[0]
	rest := fields[1:]
	if len(rest) > 0 && rest[0] == "->" {
		rest = rest[1:]
	}
	switch {
	case len(rest) == 0:
		return name, "", "", nil
	case len(rest) == 1 && strings.HasPrefix(rest[0], "@"):
		controller, method, ok := strings.Cut(strings.TrimPrefix(rest[0], "@"), ".")
		if !ok || !validIdentifier(controller) || !validIdentifier(method) {
			return "", "", "", fmt.Errorf("%s: bracket: container command %q must look like @Controller.Method",
				pos, rest[0])
		}
		return name, controller, method, nil
	default:
		return "", "", "", fmt.Errorf("%s: bracket: expected \"name [-> @Controller.Method]\", got %q", pos, args)
	}
}

// checkReceiver ties a directive to the function it annotates: plain commands
// must be package-level functions, container commands must be methods on the
// named controller.
func checkReceiver(function *ast.FuncDecl, name, controller, method string, pos token.Position) error {
	if controller == "" {
		if function.Recv != nil {
			return fmt.Errorf("%s: bracket: command %s must be a package-level function, not a method; use @%s.%s for a container command",
				pos, function.Name.Name, receiverTypeName(function.Recv), function.Name.Name)
		}
		return nil
	}
	if function.Recv == nil {
		return fmt.Errorf("%s: bracket: container command %s must be a method on %s, not a package-level function",
			pos, function.Name.Name, controller)
	}
	if got := receiverTypeName(function.Recv); got != controller {
		return fmt.Errorf("%s: bracket: container command %s is a method on %s, not %s",
			pos, function.Name.Name, got, controller)
	}
	if function.Name.Name != method {
		return fmt.Errorf("%s: bracket: container command %s.%s does not match the method %s",
			pos, controller, method, function.Name.Name)
	}
	return nil
}

func receiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	switch typ := recv.List[0].Type.(type) {
	case *ast.Ident:
		return typ.Name
	case *ast.StarExpr:
		if ident, ok := typ.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.IndexExpr:
		if ident, ok := typ.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.IndexListExpr:
		if ident, ok := typ.X.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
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
			return fmt.Errorf("bracket: command name %q may only contain letters, digits, '_', '-', '.' and ':'", name)
		}
	}
	return nil
}

func validIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for index, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9' && index > 0:
		default:
			return false
		}
	}
	return true
}

// containerMethodSignature resolves a container command to the signature of
// its method on the named controller type.
func containerMethodSignature(pkg *types.Package, candidate candidate) (*types.Signature, error) {
	typeName, ok := pkg.Scope().Lookup(candidate.diController).(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: container command %s could not resolve type %s",
			candidate.pos, candidate.decl.Name.Name, candidate.diController)
	}
	named, ok := types.Unalias(typeName.Type()).(*types.Named)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: container command %s: %s is not a named type",
			candidate.pos, candidate.decl.Name.Name, candidate.diController)
	}
	object, _, _ := types.LookupFieldOrMethod(named, true, pkg, candidate.diMethod)
	function, ok := object.(*types.Func)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: container command %s: %s has no method %s",
			candidate.pos, candidate.decl.Name.Name, candidate.diController, candidate.diMethod)
	}
	signature, ok := function.Type().(*types.Signature)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: container command %s could not be resolved",
			candidate.pos, candidate.decl.Name.Name)
	}
	return signature, nil
}

// validSignature reports whether signature is a plain command function:
// func(context.Context, []string) error.
func validSignature(signature *types.Signature) bool {
	if signature == nil || signature.Recv() != nil {
		return false
	}
	return validCommandSignature(signature)
}

// validMethodSignature reports whether signature is a container command method:
// func(Recv) (context.Context, []string) error.
func validMethodSignature(signature *types.Signature) bool {
	if signature == nil || signature.Recv() == nil {
		return false
	}
	return validCommandSignature(signature)
}

func validCommandSignature(signature *types.Signature) bool {
	if signature.TypeParams().Len() > 0 || signature.Variadic() {
		return false
	}
	if signature.Params().Len() != 2 || signature.Results().Len() != 1 {
		return false
	}
	if !isNamedType(signature.Params().At(0).Type(), "context", "Context", false) {
		return false
	}
	slice, ok := types.Unalias(signature.Params().At(1).Type()).(*types.Slice)
	if !ok {
		return false
	}
	element, ok := types.Unalias(slice.Elem()).(*types.Basic)
	if !ok || element.Kind() != types.String {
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
