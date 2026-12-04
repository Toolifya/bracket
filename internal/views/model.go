// Package views scans //bracket:view directives and renders the embedded
// template registry consumed by the view runtime package.
package views

import "go/token"

// Page is one registered view page.
type Page struct {
	Name string
	Path string
	Pos  token.Position
}

// Partial is one template file shared by layouts and pages.
type Partial struct {
	Name string
	Path string
}

// Model is the view scan result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Layout      string
	Partials    []Partial
	Pages       []Page
}

// Empty reports whether the package declared any view directives.
func (m *Model) Empty() bool {
	return m == nil || len(m.Pages) == 0
}
