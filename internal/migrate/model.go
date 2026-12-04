// Package migrate scans //bracket:migration directives and renders the ordered
// migration registry. No filesystem scan happens at runtime.
package migrate

import "go/token"

// Migration is one registered migration function.
type Migration struct {
	Name string
	Func string
	Pos  token.Position
}

// Model is the migration result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Migrations  []Migration
}

// Empty reports whether the package declared any migration directives.
func (m *Model) Empty() bool {
	return m == nil || len(m.Migrations) == 0
}
