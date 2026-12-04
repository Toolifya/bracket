package di

import (
	"go/types"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const loggerKey = "*log/slog.Logger"

func typeKey(t types.Type) string {
	return types.TypeString(types.Unalias(t), func(p *types.Package) string {
		return p.Path()
	})
}

func displayType(t types.Type, localPath string) string {
	return types.TypeString(types.Unalias(t), func(p *types.Package) string {
		if p.Path() == localPath {
			return ""
		}
		return p.Name()
	})
}

func isErrorType(t types.Type) bool {
	object := types.Universe.Lookup("error")
	return object != nil && types.Identical(t, object.Type())
}

func isInvalidType(t types.Type) bool {
	if t == nil {
		return true
	}
	basic, ok := types.Unalias(t).(*types.Basic)
	return ok && basic.Kind() == types.Invalid
}

func fieldBaseName(t types.Type) string {
	if t == nil {
		return "Value"
	}
	typ := types.Unalias(t)
	for {
		pointer, ok := typ.(*types.Pointer)
		if !ok {
			break
		}
		typ = types.Unalias(pointer.Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok {
		return "Value"
	}
	name := named.Obj().Name()
	if name == "" {
		return "Value"
	}
	r, size := utf8.DecodeRuneInString(name)
	switch {
	case r == '_':
		name = "X" + name
	case unicode.IsLower(r):
		name = string(unicode.ToUpper(r)) + name[size:]
	}
	return name
}

func uniqueName(base string, used map[string]bool) string {
	name := base
	for suffix := 2; used[name]; suffix++ {
		name = base + strconv.Itoa(suffix)
	}
	used[name] = true
	return name
}

func assignFields(model *Model) {
	used := make(map[string]bool, len(model.Nodes))
	for _, node := range model.Nodes {
		base := node.Field
		if base == "" {
			base = fieldBaseName(node.Type)
		}
		node.Field = uniqueName(base, used)
	}
}
