// Package scheduler scans //bracket:schedule directives and renders the task
// registry consumed by the runtime scheduler package.
package scheduler

import "go/token"

// Task is one registered scheduled function.
type Task struct {
	Name string
	Cron string
	Func string
	Pos  token.Position
}

// Model is the schedule scan result for one package.
type Model struct {
	PackageName string
	PackagePath string
	Tasks       []Task
}

// Empty reports whether the package declared any schedule directives.
func (m *Model) Empty() bool {
	return m == nil || len(m.Tasks) == 0
}
