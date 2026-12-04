// Package di implements compile-time dependency injection and typed
// environment configuration for Bracket. It produces plain Go source; no
// reflection or container lookup happens at runtime.
package di

import (
	"go/token"
	"go/types"
)

// Kind describes where a container value comes from.
type Kind uint8

const (
	// KindLogger is the built-in *slog.Logger value.
	KindLogger Kind = iota + 1
	// KindConfig is a generated environment loader.
	KindConfig
	// KindProvider is a user constructor annotated with //bracket:provide.
	KindProvider
	// KindInject is a struct annotated with //bracket:inject.
	KindInject
)

// InjectField is one struct field filled by the container.
type InjectField struct {
	Name   string
	DepKey string
	Dep    *Node
}

// Node is one value stored in the generated container.
type Node struct {
	Kind     Kind
	Key      string
	Type     types.Type // nil for the built-in logger
	Field    string
	Func     string
	Pos      token.Position
	HasError bool
	DepKeys  []string
	DepTypes []types.Type
	Deps     []*Node
	Fields   []InjectField
	Config   *Config
	Named    *types.Named // struct type for KindInject
}

// ConfigKind is a supported config field type.
type ConfigKind uint8

const (
	ConfigString ConfigKind = iota + 1
	ConfigBool
	ConfigInt
	ConfigInt64
	ConfigUint64
	ConfigFloat64
	ConfigDuration
)

// ConfigField is one environment-backed struct field.
type ConfigField struct {
	Name       string
	Env        string
	Kind       ConfigKind
	Required   bool
	HasDefault bool
	Default    string // rendered Go literal
	Pos        token.Position
}

// Config describes a //bracket:config struct and its loader.
type Config struct {
	TypeName string
	Pos      token.Position
	Fields   []ConfigField
}

// Model is the complete DI result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Names       []string
	Nodes       []*Node
	Order       []*Node
	Config      *Config

	byKey map[string]*Node
}

// Empty reports whether the package declared no DI or config annotations.
func (m *Model) Empty() bool {
	return m == nil || len(m.Nodes) == 0
}

// Lookup returns the node providing key.
func (m *Model) Lookup(key string) (*Node, bool) {
	node, ok := m.byKey[key]
	return node, ok
}

// LookupTypeName returns the node whose underlying named type has the given
// unqualified name. Pointer types are unwrapped. It is used to connect route
// handlers written as @Controller.Method to container fields.
func (m *Model) LookupTypeName(name string) (*Node, bool) {
	if m == nil || name == "" {
		return nil, false
	}
	for _, node := range m.Nodes {
		if node.Named != nil && node.Named.Obj().Name() == name {
			return node, true
		}
		if named := namedFromType(node.Type); named != nil && named.Obj().Name() == name {
			return node, true
		}
	}
	return nil, false
}

func namedFromType(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	switch typed := types.Unalias(t).(type) {
	case *types.Named:
		return typed
	case *types.Pointer:
		return namedFromType(typed.Elem())
	default:
		return nil
	}
}
