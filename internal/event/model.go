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

// Listener is one registered typed listener. A plain listener names a
// package-level function; a container listener names an @Controller.Method
// resolved through the generated container.
type Listener struct {
	Event string
	// Func is the package-level function name for a plain listener.
	Func string
	// DIController and DIMethod describe a container listener written as
	// @Controller.Method; both are empty for a plain listener.
	DIController string
	DIMethod     string
	Pos          token.Position
}

// IsContainer reports whether the listener resolves its function through the
// generated container.
func (l Listener) IsContainer() bool {
	return l.DIController != ""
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

// HasContainerListeners reports whether any listener is resolved through the
// container.
func (m *Model) HasContainerListeners() bool {
	if m == nil {
		return false
	}
	for _, listener := range m.Listeners {
		if listener.IsContainer() {
			return true
		}
	}
	return false
}
