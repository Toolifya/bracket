// Package validate scans validate struct tags and renders compile-time
// Validate methods. No reflection or tag parsing happens at runtime.
package validate

import "go/token"

// FieldKind classifies a struct field for rule generation.
type FieldKind uint8

const (
	KindString FieldKind = iota + 1
	KindBool
	KindSigned
	KindUnsigned
	KindFloat
	KindPointer
	KindSlice
	KindMap
	KindInterface
	KindNested
)

// RuleKind is one supported validation rule.
type RuleKind uint8

const (
	RuleRequired RuleKind = iota + 1
	RuleMin
	RuleMax
	RuleLen
	RuleEmail
	RuleURL
	RuleUUID
	RuleGT
	RuleGTE
	RuleLT
	RuleLTE
	RuleEqField
	RuleNeField
	RuleNested
)

// NestedKind describes how a nested struct field is reached.
type NestedKind uint8

const (
	NestedNone NestedKind = iota
	NestedValue
	NestedPointer
	NestedSlice
	NestedSlicePointer
)

// Rule is one parsed rule with its optional numeric or field argument.
type Rule struct {
	Kind      RuleKind
	Value     int
	OtherGo   string // referenced Go field name for eqfield/nefield
	OtherPath string // referenced display path, used in messages
	Pos       token.Position
}

// Field is a validated struct field.
type Field struct {
	GoName string
	Path   string
	Kind   FieldKind
	Nested NestedKind
	Rules  []Rule
	Pos    token.Position
}

// Type is a struct with at least one validated field.
type Type struct {
	Name   string
	Pos    token.Position
	Fields []Field
}

// Model is the validation result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Types       []Type
}

// Empty reports whether the package declared any validation tags.
func (m *Model) Empty() bool {
	return m == nil || len(m.Types) == 0
}
