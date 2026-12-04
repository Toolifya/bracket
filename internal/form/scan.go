package form

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects form-tagged struct types from pkg. Type checking is only
// performed when at least one form tag exists.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name}
	if !hasFormTags(pkg.Files) {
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

	names := typed.Scope().Names()
	sort.Strings(names)
	for _, name := range names {
		object, ok := typed.Scope().Lookup(name).(*types.TypeName)
		if !ok || object.IsAlias() {
			continue
		}
		named, ok := object.Type().(*types.Named)
		if !ok {
			continue
		}
		if named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != typed.Path() {
			continue
		}
		structType, ok := named.Underlying().(*types.Struct)
		if !ok {
			continue
		}
		typ, ok, err := scanStruct(pkg, named, structType)
		if err != nil {
			return nil, err
		}
		if ok {
			model.Types = append(model.Types, typ)
		}
	}
	return model, nil
}

func scanStruct(pkg *load.Package, named *types.Named, structType *types.Struct) (Type, bool, error) {
	pos := pkg.Fset.Position(named.Obj().Pos())
	typ := Type{Name: named.Obj().Name(), Pos: pos}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		path, tagged := formPath(field, structType.Tag(i))
		if !tagged {
			continue
		}
		fieldPos := pkg.Fset.Position(field.Pos())
		if field.Name() == "_" {
			return Type{}, false, fmt.Errorf("%s: bracket: blank fields cannot be form bound", fieldPos)
		}
		kind, base, bits, pointer, slice, ok := formKind(field.Type(), pkg.ImportPath)
		if !ok {
			return Type{}, false, fmt.Errorf("%s: bracket: field %s has unsupported type %s for form binding",
				fieldPos, field.Name(), displayType(field.Type(), pkg.ImportPath))
		}
		for _, previous := range typ.Fields {
			if previous.Path == path {
				return Type{}, false, fmt.Errorf("%s: bracket: form field %q is declared more than once",
					fieldPos, path)
			}
		}
		typ.Fields = append(typ.Fields, Field{
			GoName:  field.Name(),
			Path:    path,
			Kind:    kind,
			Pointer: pointer,
			Slice:   slice,
			Base:    base,
			Bits:    bits,
			Pos:     fieldPos,
		})
	}

	if len(typ.Fields) == 0 {
		return Type{}, false, nil
	}
	if named.TypeParams().Len() > 0 {
		return Type{}, false, fmt.Errorf("%s: bracket: generic type %s is not supported by form generation",
			pos, typ.Name)
	}
	if hasBindFormMethod(named) {
		return Type{}, false, fmt.Errorf("%s: bracket: type %s already declares a BindForm method", pos, typ.Name)
	}
	return typ, true, nil
}

func hasFormTags(files []*ast.File) bool {
	for _, file := range files {
		found := false
		ast.Inspect(file, func(node ast.Node) bool {
			if found {
				return false
			}
			field, ok := node.(*ast.Field)
			if !ok || field.Tag == nil {
				return true
			}
			tagValue, err := strconv.Unquote(field.Tag.Value)
			if err != nil {
				return true
			}
			_, tagged := reflect.StructTag(tagValue).Lookup("form")
			found = tagged
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

func hasBindFormMethod(named *types.Named) bool {
	for i := 0; i < named.NumMethods(); i++ {
		if named.Method(i).Name() == "BindForm" {
			return true
		}
	}
	return false
}

func formPath(field *types.Var, tag string) (string, bool) {
	raw, tagged := reflect.StructTag(tag).Lookup("form")
	if !tagged {
		return "", false
	}
	name, _, _ := strings.Cut(raw, ",")
	if name == "-" {
		return "", false
	}
	if name == "" {
		return field.Name(), true
	}
	return name, true
}

func formKind(t types.Type, pkgPath string) (kind Kind, base string, bits int, pointer, slice, ok bool) {
	typ := types.Unalias(t)
	if ptr, isPointer := typ.(*types.Pointer); isPointer {
		pointer = true
		typ = types.Unalias(ptr.Elem())
	} else if sl, isSlice := typ.(*types.Slice); isSlice {
		slice = true
		typ = types.Unalias(sl.Elem())
	} else if _, isArray := typ.(*types.Array); isArray {
		return 0, "", 0, false, false, false
	}

	basic, base, ok := basicType(typ, pkgPath)
	if !ok {
		return 0, "", 0, false, false, false
	}
	switch basic.Kind() {
	case types.String:
		return KindString, base, 0, pointer, slice, true
	case types.Bool:
		return KindBool, base, 0, pointer, slice, true
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
		return KindSigned, base, intBits(basic), pointer, slice, true
	case types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64, types.Uintptr:
		return KindUnsigned, base, intBits(basic), pointer, slice, true
	case types.Float32, types.Float64:
		return KindFloat, base, intBits(basic), pointer, slice, true
	}
	return 0, "", 0, false, false, false
}

func basicType(t types.Type, pkgPath string) (*types.Basic, string, bool) {
	switch typ := t.(type) {
	case *types.Basic:
		return typ, typ.Name(), true
	case *types.Named:
		if typ.Obj().Pkg() == nil || typ.Obj().Pkg().Path() != pkgPath {
			return nil, "", false
		}
		basic, ok := typ.Underlying().(*types.Basic)
		if !ok {
			return nil, "", false
		}
		return basic, typ.Obj().Name(), true
	}
	return nil, "", false
}

func intBits(basic *types.Basic) int {
	switch basic.Kind() {
	case types.Int8, types.Uint8:
		return 8
	case types.Int16, types.Uint16:
		return 16
	case types.Int32, types.Uint32:
		return 32
	case types.Int64, types.Uint64:
		return 64
	case types.Float32:
		return 32
	case types.Float64:
		return 64
	default:
		return 0
	}
}

func displayType(t types.Type, localPath string) string {
	return types.TypeString(types.Unalias(t), func(p *types.Package) string {
		if p.Path() == localPath {
			return ""
		}
		return p.Name()
	})
}
