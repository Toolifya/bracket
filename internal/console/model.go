// Package console scans //bracket:command directives and renders the command
// registry consumed by the runtime console package.
package console

import "go/token"

// Command is one registered command function.
type Command struct {
	Name string
	Func string
	Pos  token.Position
}

// Model is the command scan result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Commands    []Command
}

// Empty reports whether the package declared any command directives.
func (m *Model) Empty() bool {
	return m == nil || len(m.Commands) == 0
}
