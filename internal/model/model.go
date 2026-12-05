package model

import "go/token"

// Field is one scanned model field and its database column.
type Field struct {
	Name   string
	Column string
}

// Type is one struct annotated with //bracket:model.
type Type struct {
	Name   string
	Fields []Field
	Pos    token.Position
}

// Model is the model scan result for one package.
type Model struct {
	PackageName string
	Types       []Type
}

// OutputFile is the generated file name.
const OutputFile = "models_gen.go"

// Empty reports whether no model was declared.
func (m *Model) Empty() bool {
	return m == nil || len(m.Types) == 0
}
