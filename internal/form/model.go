// Package form scans form struct tags and renders compile-time BindForm
// methods. No reflection or tag parsing happens at runtime.
package form

import "go/token"

// Kind classifies a scalar form field.
type Kind uint8

const (
	KindString Kind = iota + 1
	KindBool
	KindSigned
	KindUnsigned
	KindFloat
)

// Field is a form-bound struct field. Base is the Go type expression of the
// scalar value inside an optional pointer or slice, for example "int" or
// "Age". Bits is 8, 16, 32 or 64; 0 means the platform int size.
type Field struct {
	GoName  string
	Path    string
	Kind    Kind
	Pointer bool
	Slice   bool
	Base    string
	Bits    int
	Pos     token.Position
}

// Type is a struct with at least one form field.
type Type struct {
	Name   string
	Pos    token.Position
	Fields []Field
}

// Model is the form binding result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Types       []Type
}

// Empty reports whether the package declared any form tags.
func (m *Model) Empty() bool {
	return m == nil || len(m.Types) == 0
}
