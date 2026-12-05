// Package policy scans //bracket:policy directives and renders the
// authorization policy registry consumed by the auth runtime package.
package policy

import "go/token"

// Policy is one registered authorization check. A plain policy names a
// package-level function; a container policy names an @Controller.Method
// resolved through the generated container.
type Policy struct {
	Name string
	// Func is the package-level function name for a plain policy.
	Func string
	// DIController and DIMethod describe a container policy written as
	// @Controller.Method; both are empty for a plain policy.
	DIController string
	DIMethod     string
	Pos          token.Position
}

// IsContainer reports whether the policy resolves its function through the
// generated container.
func (p Policy) IsContainer() bool {
	return p.DIController != ""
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

// HasContainer reports whether any policy is resolved through the container.
func (m *Model) HasContainer() bool {
	if m == nil {
		return false
	}
	for _, policy := range m.Policies {
		if policy.IsContainer() {
			return true
		}
	}
	return false
}
