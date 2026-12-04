// Package policy scans //bracket:policy directives and renders the
// authorization policy registry consumed by the auth runtime package.
package policy

import "go/token"

// Policy is one registered authorization check.
type Policy struct {
	Name string
	Func string
	Pos  token.Position
}

// Model is the policy scan result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Policies    []Policy
}

// Empty reports whether the package declared any policy directives.
func (m *Model) Empty() bool {
	return m == nil || len(m.Policies) == 0
}
