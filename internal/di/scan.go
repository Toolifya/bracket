package di

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"

	"github.com/Toolifya/bracket/internal/annotation"
	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects DI and config annotations from pkg. Type checking is only
// performed when at least one annotation exists.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{
		PackageName: pkg.Name,
		byKey:       make(map[string]*Node),
	}
	if !hasDIDirectives(pkg.Files) {
		return model, nil
	}
	if err := pkg.EnsureTypes(); err != nil {
		return nil, err
	}
	model.PackagePath = pkg.ImportPath
	typed := pkg.Types()
	if typed == nil {
		return nil, fmt.Errorf("bracket: type information unavailable for %s", pkg.Dir)
	}
	model.Names = typed.Scope().Names()

	for index, file := range pkg.Files {
		if load.Generated(pkg.FileNames[index]) {
			continue
		}
		for _, declaration := range file.Decls {
			switch decl := declaration.(type) {
			case *ast.FuncDecl:
				if err := scanFunc(pkg, model, decl); err != nil {
					return nil, err
				}
			case *ast.GenDecl:
				if err := scanGen(pkg, model, decl); err != nil {
					return nil, err
				}
			}
		}
	}

	if len(model.Nodes) == 0 {
		return model, nil
	}
	if err := checkReservedNames(pkg, model); err != nil {
		return nil, err
	}
	if _, exists := model.byKey[loggerKey]; !exists {
		logger := &Node{Kind: KindLogger, Key: loggerKey, Field: "Logger"}
		model.Nodes = append([]*Node{logger}, model.Nodes...)
		model.byKey[loggerKey] = logger
	}
	assignFields(model)
	if err := resolveModel(model); err != nil {
		return nil, err
	}
	return model, nil
}

func scanFunc(pkg *load.Package, model *Model, decl *ast.FuncDecl) error {
	directive, args, ok, err := diDirective(decl.Doc)
	pos := pkg.Fset.Position(decl.Pos())
	if err != nil {
		return fmt.Errorf("%s: bracket: %w", pos, err)
	}
	if !ok {
		return nil
	}
	if args != "" {
		return fmt.Errorf("%s: bracket: %s takes no arguments", pos, directive)
	}
	if directive != annotation.Provide {
		return fmt.Errorf("%s: bracket: %s must annotate a type", pos, directive)
	}
	if decl.Recv != nil {
		return fmt.Errorf("%s: bracket: provide does not support methods; use a function", pos)
	}

	object := pkg.Types().Scope().Lookup(decl.Name.Name)
	function, ok := object.(*types.Func)
	if !ok {
		return fmt.Errorf("%s: bracket: provide target %s has invalid type information", pos, decl.Name.Name)
	}
	signature, ok := function.Type().(*types.Signature)
	if !ok {
		return fmt.Errorf("%s: bracket: provide target %s is not a function", pos, decl.Name.Name)
	}
	if signature.Recv() != nil {
		return fmt.Errorf("%s: bracket: provide does not support methods", pos)
	}
	if signature.TypeParams().Len() > 0 {
		return fmt.Errorf("%s: bracket: provide function %s must not be generic", pos, decl.Name.Name)
	}
	if signature.Variadic() {
		return fmt.Errorf("%s: bracket: provide function %s must not be variadic", pos, decl.Name.Name)
	}

	results := signature.Results()
	if results.Len() == 0 || results.Len() > 2 {
		return fmt.Errorf("%s: bracket: provide function %s must return T or (T, error)", pos, decl.Name.Name)
	}
	provided := results.At(0).Type()
	if isErrorType(provided) {
		return fmt.Errorf("%s: bracket: provide function %s cannot provide error", pos, decl.Name.Name)
	}
	if isInvalidType(provided) {
		return fmt.Errorf("%s: bracket: provide function %s has an invalid result type", pos, decl.Name.Name)
	}
	hasError := results.Len() == 2
	if hasError && !isErrorType(results.At(1).Type()) {
		return fmt.Errorf("%s: bracket: provide function %s second result must be error", pos, decl.Name.Name)
	}

	node := &Node{
		Kind:     KindProvider,
		Key:      typeKey(provided),
		Type:     provided,
		Func:     function.Name(),
		Pos:      pos,
		HasError: hasError,
	}
	for i := 0; i < signature.Params().Len(); i++ {
		param := signature.Params().At(i).Type()
		if isInvalidType(param) {
			return fmt.Errorf("%s: bracket: provide function %s has an invalid parameter type", pos, decl.Name.Name)
		}
		node.DepKeys = append(node.DepKeys, typeKey(param))
		node.DepTypes = append(node.DepTypes, param)
	}
	return model.add(node)
}

func scanGen(pkg *load.Package, model *Model, decl *ast.GenDecl) error {
	pos := pkg.Fset.Position(decl.Pos())
	if decl.Tok != token.TYPE {
		directive, _, ok, err := diDirective(decl.Doc)
		if err != nil {
			return fmt.Errorf("%s: bracket: %w", pos, err)
		}
		if ok {
			return fmt.Errorf("%s: bracket: %s must annotate a function or type", pos, directive)
		}
		return nil
	}

	if len(decl.Specs) > 1 {
		if _, _, ok, _ := diDirective(decl.Doc); ok {
			return fmt.Errorf("%s: bracket: type annotations must be placed on a single type", pos)
		}
	}

	for _, specification := range decl.Specs {
		typeSpec, ok := specification.(*ast.TypeSpec)
		if !ok {
			continue
		}
		doc := typeSpec.Doc
		if doc == nil && len(decl.Specs) == 1 {
			doc = decl.Doc
		}
		directive, args, ok, err := diDirective(doc)
		typePos := pkg.Fset.Position(typeSpec.Pos())
		if err != nil {
			return fmt.Errorf("%s: bracket: %w", typePos, err)
		}
		if !ok {
			continue
		}
		if args != "" {
			return fmt.Errorf("%s: bracket: %s takes no arguments", typePos, directive)
		}
		if directive == annotation.Provide {
			return fmt.Errorf("%s: bracket: provide must annotate a function", typePos)
		}

		object := pkg.Types().Scope().Lookup(typeSpec.Name.Name)
		typeName, ok := object.(*types.TypeName)
		if !ok {
			return fmt.Errorf("%s: bracket: %s target %s has invalid type information", typePos, directive, typeSpec.Name.Name)
		}
		named, ok := types.Unalias(typeName.Type()).(*types.Named)
		if !ok {
			return fmt.Errorf("%s: bracket: %s target %s must be a named struct", typePos, directive, typeSpec.Name.Name)
		}
		if _, ok := named.Underlying().(*types.Struct); !ok {
			return fmt.Errorf("%s: bracket: %s target %s must be a struct", typePos, directive, typeSpec.Name.Name)
		}

		switch directive {
		case annotation.Config:
			if model.Config != nil {
				return fmt.Errorf("%s: bracket: only one config type is allowed per package", typePos)
			}
			config, err := scanConfig(pkg.Fset, named, model.PackagePath, typePos)
			if err != nil {
				return err
			}
			provided := types.NewPointer(named)
			node := &Node{
				Kind:   KindConfig,
				Key:    typeKey(provided),
				Type:   provided,
				Pos:    typePos,
				Config: config,
			}
			model.Config = config
			if err := model.add(node); err != nil {
				return err
			}
		case annotation.Inject:
			if err := addInject(model, pkg.Fset, named, typePos); err != nil {
				return err
			}
		}
	}
	return nil
}

func addInject(model *Model, fset *token.FileSet, named *types.Named, pos token.Position) error {
	structType := named.Underlying().(*types.Struct)
	provided := types.NewPointer(named)
	node := &Node{
		Kind:  KindInject,
		Key:   typeKey(provided),
		Type:  provided,
		Pos:   pos,
		Named: named,
	}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		if field.Name() == "_" {
			return fmt.Errorf("%s: bracket: inject type %s contains a blank field", pos, named.Obj().Name())
		}
		if reflect.StructTag(structType.Tag(i)).Get("inject") == "-" {
			continue
		}
		if isInvalidType(field.Type()) {
			fieldPos := fset.Position(field.Pos())
			return fmt.Errorf("%s: bracket: inject field %s has an invalid type", fieldPos, field.Name())
		}
		key := typeKey(field.Type())
		node.Fields = append(node.Fields, InjectField{Name: field.Name(), DepKey: key})
		if !contains(node.DepKeys, key) {
			node.DepKeys = append(node.DepKeys, key)
			node.DepTypes = append(node.DepTypes, field.Type())
		}
	}
	return model.add(node)
}

func (m *Model) add(node *Node) error {
	if existing, duplicate := m.byKey[node.Key]; duplicate {
		return fmt.Errorf("bracket: duplicate provider for %s at %s (already provided at %s)",
			displayType(node.Type, m.PackagePath), node.Pos, existing.Pos)
	}
	m.byKey[node.Key] = node
	m.Nodes = append(m.Nodes, node)
	return nil
}

func checkReservedNames(pkg *load.Package, model *Model) error {
	reserved := map[string]bool{
		"Container":    true,
		"NewContainer": true,
	}
	if model.Config != nil {
		reserved["bracketLoadConfig"] = true
	}

	for index, file := range pkg.Files {
		if load.Generated(pkg.FileNames[index]) {
			continue
		}
		for _, declaration := range file.Decls {
			switch decl := declaration.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil {
					if err := reservedConflict(pkg, reserved, decl.Name.Name, decl.Pos()); err != nil {
						return err
					}
				}
			case *ast.GenDecl:
				for _, specification := range decl.Specs {
					switch spec := specification.(type) {
					case *ast.TypeSpec:
						if err := reservedConflict(pkg, reserved, spec.Name.Name, spec.Pos()); err != nil {
							return err
						}
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							if err := reservedConflict(pkg, reserved, name.Name, name.Pos()); err != nil {
								return err
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func reservedConflict(pkg *load.Package, reserved map[string]bool, name string, pos token.Pos) error {
	if !reserved[name] {
		return nil
	}
	return fmt.Errorf("%s: bracket: %s is reserved for generated container code", pkg.Fset.Position(pos), name)
}

func hasDIDirectives(files []*ast.File) bool {
	for _, file := range files {
		for _, declaration := range file.Decls {
			switch decl := declaration.(type) {
			case *ast.FuncDecl:
				if hasDIDirective(decl.Doc) {
					return true
				}
			case *ast.GenDecl:
				if hasDIDirective(decl.Doc) {
					return true
				}
				for _, specification := range decl.Specs {
					if typeSpec, ok := specification.(*ast.TypeSpec); ok && hasDIDirective(typeSpec.Doc) {
						return true
					}
				}
			}
		}
	}
	return false
}

func hasDIDirective(doc *ast.CommentGroup) bool {
	_, _, ok, _ := diDirective(doc)
	return ok
}

func diDirective(doc *ast.CommentGroup) (string, string, bool, error) {
	if doc == nil {
		return "", "", false, nil
	}
	var (
		found     string
		arguments string
	)
	for _, comment := range doc.List {
		for _, directive := range []string{annotation.Provide, annotation.Inject, annotation.Config} {
			args, ok := annotation.Args(comment.Text, directive)
			if !ok {
				continue
			}
			if found != "" && found != directive {
				return found, arguments, true, fmt.Errorf("a declaration cannot combine %s and %s", found, directive)
			}
			if found == directive {
				return found, arguments, true, fmt.Errorf("%s is declared more than once", directive)
			}
			found, arguments = directive, args
		}
	}
	return found, arguments, found != "", nil
}

func contains(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}
