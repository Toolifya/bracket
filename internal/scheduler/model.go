// Package scheduler scans //bracket:schedule directives and renders the task
// registry consumed by the runtime scheduler package.
package scheduler

import "go/token"

// Task is one registered scheduled task. A plain task names a package-level
// function; a container task names an @Controller.Method resolved through the
// generated container.
type Task struct {
	Name string
	Cron string
	// Func is the package-level function name for a plain task.
	Func string
	// DIController and DIMethod describe a container task written as
	// @Controller.Method; both are empty for a plain task.
	DIController string
	DIMethod     string
	Pos          token.Position
}

// IsContainer reports whether the task resolves its function through the
// generated container.
func (t Task) IsContainer() bool {
	return t.DIController != ""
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

// HasContainer reports whether any task is resolved through the container.
func (m *Model) HasContainer() bool {
	if m == nil {
		return false
	}
	for _, task := range m.Tasks {
		if task.IsContainer() {
			return true
		}
	}
	return false
}
