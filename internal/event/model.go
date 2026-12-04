// Package event scans //bracket:event and //bracket:listener directives and
// renders the typed event dispatcher consumed by the application.
package event

import "go/token"

// Event is one declared event payload type.
type Event struct {
	Name string
	Type string
	Pos  token.Position
}

// Listener is one registered typed listener function.
type Listener struct {
	Event string
	Func  string
	Pos   token.Position
}

// Model is the event scan result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Events      []Event
	Listeners   []Listener
}

// Empty reports whether the package declared any event directives.
func (m *Model) Empty() bool {
	return m == nil || (len(m.Events) == 0 && len(m.Listeners) == 0)
}
