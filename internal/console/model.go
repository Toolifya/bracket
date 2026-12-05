// Package console scans //bracket:command directives and renders the command
// registry consumed by the runtime console package.
package console

import "go/token"

// Command is one registered command. A plain command names a package-level
// function; a container command names an @Controller.Method resolved through
// the generated container.
type Command struct {
	Name string
	// Func is the package-level function name for a plain command.
	Func string
	// DIController and DIMethod describe a container command written as
	// @Controller.Method; both are empty for a plain command.
	DIController string
	DIMethod     string
	Pos          token.Position
}

// IsContainer reports whether the command resolves its handler through the
// generated container.
func (c Command) IsContainer() bool {
	return c.DIController != ""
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

// HasContainer reports whether any command is resolved through the container.
func (m *Model) HasContainer() bool {
	if m == nil {
		return false
	}
	for _, command := range m.Commands {
		if command.IsContainer() {
			return true
		}
	}
	return false
}
