package validate

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/Toolifya/bracket/internal/load"
)

// Scan collects validated struct types from pkg. Type checking is only
// performed when at least one validate tag exists.
func Scan(pkg *load.Package) (*Model, error) {
	model := &Model{PackageName: pkg.Name}
	if !hasValidateTags(pkg.Files) {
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

	scanner := &scanner{local: typed.Path(), generated: make(map[string]bool)}
	names := typed.Scope().Names()
	sort.Strings(names)

	// Nested detection needs to know which same-package structs will receive a
	// generated Validate method; that method does not exist in the parsed type
	// information yet.
	for _, name := range names {
		object, ok := typed.Scope().Lookup(name).(*types.TypeName)
		if !ok || object.IsAlias() {
			continue
		}
		named, ok := object.Type().(*types.Named)
		if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != typed.Path() {
			continue
		}
		structType, ok := named.Underlying().(*types.Struct)
		if !ok {
			continue
		}
		if hasValidatedField(structType) {
			scanner.generated[name] = true
		}
	}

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
		typ, ok, err := scanner.scanStruct(pkg, named, structType)
		if err != nil {
			return nil, err
		}
		if ok {
			model.Types = append(model.Types, typ)
		}
	}
	return model, nil
}

// scanner carries the per-package context needed to resolve nested types and
// cross-field references.
type scanner struct {
	local     string
	generated map[string]bool
}

// fieldShape is the classification of one field type.
type fieldShape struct {
	kind   FieldKind
	nested NestedKind
	ok     bool
}

func (s *scanner) scanStruct(pkg *load.Package, named *types.Named, structType *types.Struct) (Type, bool, error) {
	pos := pkg.Fset.Position(named.Obj().Pos())
	typ := Type{Name: named.Obj().Name(), Pos: pos}

	// Collect every named field so eqfield/nefield can reference fields that
	// are not themselves validated.
	kinds := make(map[string]FieldKind, structType.NumFields())
	paths := make(map[string]string, structType.NumFields())
	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		if field.Name() == "" || field.Name() == "_" {
			continue
		}
		paths[field.Name()] = fieldPath(field, structType.Tag(i))
		if shape := s.describe(field.Type()); shape.ok {
			kinds[field.Name()] = shape.kind
		} else {
			kinds[field.Name()] = 0
		}
	}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		raw, tagged := reflect.StructTag(structType.Tag(i)).Lookup("validate")
		if !tagged || raw == "" || raw == "-" {
			continue
		}
		fieldPos := pkg.Fset.Position(field.Pos())
		if field.Name() == "_" {
			return Type{}, false, fmt.Errorf("%s: bracket: blank fields cannot be validated", fieldPos)
		}
		shape := s.describe(field.Type())
		if !shape.ok {
			return Type{}, false, fmt.Errorf("%s: bracket: field %s has unsupported type %s for validation",
				fieldPos, field.Name(), displayType(field.Type(), pkg.ImportPath))
		}
		rules, err := parseRules(raw, fieldPos, shape.kind, shape.nested, kinds, paths)
		if err != nil {
			return Type{}, false, err
		}
		typ.Fields = append(typ.Fields, Field{
			GoName: field.Name(),
			Path:   fieldPath(field, structType.Tag(i)),
			Kind:   shape.kind,
			Nested: shape.nested,
			Rules:  rules,
			Pos:    fieldPos,
		})
	}

	if len(typ.Fields) == 0 {
		return Type{}, false, nil
	}
	if named.TypeParams().Len() > 0 {
		return Type{}, false, fmt.Errorf("%s: bracket: generic type %s is not supported by validation generation",
			pos, typ.Name)
	}
	if hasValidateMethod(named) {
		return Type{}, false, fmt.Errorf("%s: bracket: type %s already declares a Validate method", pos, typ.Name)
	}
	return typ, true, nil
}

// describe classifies a field type, recognising nested structs that already
// have (or will be generated with) a Validate method.
func (s *scanner) describe(t types.Type) fieldShape {
	switch typ := types.Unalias(t).(type) {
	case *types.Pointer:
		if named, ok := types.Unalias(typ.Elem()).(*types.Named); ok {
			if isStruct(named) && s.hasValidateError(named) {
				return fieldShape{kind: KindNested, nested: NestedPointer, ok: true}
			}
		}
		return fieldShape{kind: KindPointer, ok: true}
	case *types.Slice:
		elem := types.Unalias(typ.Elem())
		if pointer, ok := elem.(*types.Pointer); ok {
			if named, ok := types.Unalias(pointer.Elem()).(*types.Named); ok {
				if isStruct(named) && s.hasValidateError(named) {
					return fieldShape{kind: KindNested, nested: NestedSlicePointer, ok: true}
				}
			}
		}
		if named, ok := elem.(*types.Named); ok {
			if isStruct(named) && s.hasValidateError(named) {
				return fieldShape{kind: KindNested, nested: NestedSlice, ok: true}
			}
		}
		return fieldShape{kind: KindSlice, ok: true}
	case *types.Array:
		return fieldShape{kind: KindSlice, ok: true}
	case *types.Map:
		return fieldShape{kind: KindMap, ok: true}
	case *types.Interface:
		return fieldShape{kind: KindInterface, ok: true}
	case *types.Named:
		if isStruct(typ) {
			if s.hasValidateError(typ) {
				return fieldShape{kind: KindNested, nested: NestedValue, ok: true}
			}
			return fieldShape{}
		}
		return s.describe(typ.Underlying())
	case *types.Basic:
		info := typ.Info()
		switch {
		case info&types.IsString != 0:
			return fieldShape{kind: KindString, ok: true}
		case info&types.IsBoolean != 0:
			return fieldShape{kind: KindBool, ok: true}
		case info&types.IsUnsigned != 0:
			return fieldShape{kind: KindUnsigned, ok: true}
		case info&types.IsInteger != 0:
			return fieldShape{kind: KindSigned, ok: true}
		case info&types.IsFloat != 0:
			return fieldShape{kind: KindFloat, ok: true}
		}
	}
	return fieldShape{}
}

func isStruct(named *types.Named) bool {
	_, ok := named.Underlying().(*types.Struct)
	return ok
}

// hasValidateError reports whether *T has a Validate() error method. Types in
// the current package that will receive a generated method are recognised even
// though that method is not yet part of the type information.
func (s *scanner) hasValidateError(named *types.Named) bool {
	if named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == s.local && s.generated[named.Obj().Name()] {
		return true
	}
	selection := types.NewMethodSet(types.NewPointer(named)).Lookup(nil, "Validate")
	if selection == nil {
		return false
	}
	function, ok := selection.Obj().(*types.Func)
	if !ok {
		return false
	}
	signature, ok := function.Type().(*types.Signature)
	if !ok || signature.Variadic() || signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return false
	}
	return types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}

func hasValidatedField(structType *types.Struct) bool {
	for i := 0; i < structType.NumFields(); i++ {
		raw, tagged := reflect.StructTag(structType.Tag(i)).Lookup("validate")
		if tagged && raw != "" && raw != "-" {
			return true
		}
	}
	return false
}

func hasValidateTags(files []*ast.File) bool {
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
			_, tagged := reflect.StructTag(tagValue).Lookup("validate")
			found = tagged
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

func hasValidateMethod(named *types.Named) bool {
	for i := 0; i < named.NumMethods(); i++ {
		if named.Method(i).Name() == "Validate" {
			return true
		}
	}
	return false
}

func fieldPath(field *types.Var, tag string) string {
	for _, key := range []string{"json", "form"} {
		if raw, ok := reflect.StructTag(tag).Lookup(key); ok {
			name, _, _ := strings.Cut(raw, ",")
			if name != "" && name != "-" {
				return name
			}
		}
	}
	return field.Name()
}

func parseRules(raw string, pos token.Position, kind FieldKind, nested NestedKind, kinds map[string]FieldKind, paths map[string]string) ([]Rule, error) {
	parts := strings.Split(raw, ",")
	rules := make([]Rule, 0, len(parts))
	seen := make(map[RuleKind]bool, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("%s: bracket: validate has an empty rule", pos)
		}
		name, argument, hasArgument := strings.Cut(part, "=")
		name = strings.TrimSpace(name)
		argument = strings.TrimSpace(argument)

		var rule Rule
		switch name {
		case "required":
			if hasArgument {
				return nil, noValueRule(pos, name)
			}
			rule = Rule{Kind: RuleRequired}
		case "email", "url", "uuid", "nested":
			if hasArgument {
				return nil, noValueRule(pos, name)
			}
			rule = Rule{Kind: ruleKind(name)}
		case "min", "max", "len", "gt", "gte", "lt", "lte":
			if !hasArgument {
				return nil, integerRule(pos, name)
			}
			value, err := strconv.Atoi(argument)
			if err != nil {
				return nil, integerRule(pos, name)
			}
			rule = Rule{Kind: ruleKind(name), Value: value}
		case "eqfield", "nefield":
			if !hasArgument {
				return nil, fmt.Errorf("%s: bracket: validate rule %q needs a field name", pos, name)
			}
			otherKind, ok := kinds[argument]
			if !ok {
				return nil, fmt.Errorf("%s: bracket: validate rule %q references unknown field %q", pos, name, argument)
			}
			if otherKind == 0 {
				return nil, fmt.Errorf("%s: bracket: validate rule %q references field %q with unsupported type", pos, name, argument)
			}
			if !sameComparison(kind, otherKind) {
				return nil, fmt.Errorf("%s: bracket: validate rule %q cannot compare %s with %s",
					pos, name, kindName(kind), kindName(otherKind))
			}
			rule = Rule{Kind: ruleKind(name), OtherGo: argument, OtherPath: paths[argument]}
		default:
			return nil, fmt.Errorf("%s: bracket: unknown validate rule %q", pos, name)
		}
		rule.Pos = pos

		if seen[rule.Kind] {
			return nil, fmt.Errorf("%s: bracket: validate rule %q is declared more than once", pos, name)
		}
		seen[rule.Kind] = true
		if !ruleApplies(rule.Kind, kind, nested) {
			return nil, fmt.Errorf("%s: bracket: validate rule %q is not supported for %s fields",
				pos, name, kindName(kind))
		}
		if err := checkRuleValue(rule, kind); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func noValueRule(pos token.Position, name string) error {
	return fmt.Errorf("%s: bracket: validate rule %q does not take a value", pos, name)
}

func integerRule(pos token.Position, name string) error {
	return fmt.Errorf("%s: bracket: validate rule %q needs an integer value", pos, name)
}

func ruleKind(name string) RuleKind {
	switch name {
	case "required":
		return RuleRequired
	case "min":
		return RuleMin
	case "max":
		return RuleMax
	case "len":
		return RuleLen
	case "email":
		return RuleEmail
	case "url":
		return RuleURL
	case "uuid":
		return RuleUUID
	case "gt":
		return RuleGT
	case "gte":
		return RuleGTE
	case "lt":
		return RuleLT
	case "lte":
		return RuleLTE
	case "eqfield":
		return RuleEqField
	case "nefield":
		return RuleNeField
	case "nested":
		return RuleNested
	default:
		return 0
	}
}

func ruleApplies(rule RuleKind, kind FieldKind, nested NestedKind) bool {
	switch rule {
	case RuleRequired:
		return kind != KindNested
	case RuleMin, RuleMax:
		switch kind {
		case KindString, KindSigned, KindUnsigned, KindFloat, KindSlice, KindMap:
			return true
		case KindNested:
			return nested == NestedSlice || nested == NestedSlicePointer
		}
	case RuleLen:
		switch kind {
		case KindString, KindSlice, KindMap:
			return true
		case KindNested:
			return nested == NestedSlice || nested == NestedSlicePointer
		}
	case RuleEmail, RuleURL, RuleUUID:
		return kind == KindString
	case RuleGT, RuleGTE, RuleLT, RuleLTE:
		switch kind {
		case KindSigned, KindUnsigned, KindFloat:
			return true
		}
	case RuleEqField, RuleNeField:
		switch kind {
		case KindString, KindBool, KindSigned, KindUnsigned, KindFloat:
			return true
		}
	case RuleNested:
		return kind == KindNested
	}
	return false
}

// sameComparison reports whether two fields can be compared with eqfield or
// nefield. Both must be in the same comparable family.
func sameComparison(a, b FieldKind) bool {
	group := comparisonGroup(a)
	return group != 0 && group == comparisonGroup(b)
}

func comparisonGroup(kind FieldKind) int {
	switch kind {
	case KindString:
		return 1
	case KindBool:
		return 2
	case KindSigned, KindUnsigned, KindFloat:
		return 3
	default:
		return 0
	}
}

func checkRuleValue(rule Rule, kind FieldKind) error {
	switch rule.Kind {
	case RuleMin, RuleMax, RuleLen:
		if rule.Value >= 0 {
			return nil
		}
		switch kind {
		case KindSigned, KindFloat:
			if rule.Kind == RuleLen {
				return negativeRule(rule)
			}
			return nil
		}
		return negativeRule(rule)
	case RuleGT, RuleGTE, RuleLT, RuleLTE:
		if rule.Value >= 0 {
			return nil
		}
		switch kind {
		case KindSigned, KindFloat:
			return nil
		}
		return negativeRule(rule)
	}
	return nil
}

func negativeRule(rule Rule) error {
	return fmt.Errorf("%s: bracket: validate rule %q cannot be negative", rule.Pos, ruleName(rule.Kind))
}

func ruleName(kind RuleKind) string {
	switch kind {
	case RuleRequired:
		return "required"
	case RuleMin:
		return "min"
	case RuleMax:
		return "max"
	case RuleLen:
		return "len"
	case RuleEmail:
		return "email"
	case RuleURL:
		return "url"
	case RuleUUID:
		return "uuid"
	case RuleGT:
		return "gt"
	case RuleGTE:
		return "gte"
	case RuleLT:
		return "lt"
	case RuleLTE:
		return "lte"
	case RuleEqField:
		return "eqfield"
	case RuleNeField:
		return "nefield"
	case RuleNested:
		return "nested"
	default:
		return ""
	}
}

func kindName(kind FieldKind) string {
	switch kind {
	case KindString:
		return "string"
	case KindBool:
		return "bool"
	case KindSigned:
		return "signed integer"
	case KindUnsigned:
		return "unsigned integer"
	case KindFloat:
		return "float"
	case KindPointer:
		return "pointer"
	case KindSlice:
		return "slice"
	case KindMap:
		return "map"
	case KindInterface:
		return "interface"
	case KindNested:
		return "nested"
	default:
		return "unknown"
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
