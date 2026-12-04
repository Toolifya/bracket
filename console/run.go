package console

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrNoCommand is returned when no command name is supplied.
var ErrNoCommand = errors.New("console: command is required")

// UnknownCommandError reports a command name that is not registered.
type UnknownCommandError struct {
	// Name is the requested command name.
	Name string
	// Available lists the registered names in sorted order.
	Available []string
}

func (e *UnknownCommandError) Error() string {
	if len(e.Available) == 0 {
		return fmt.Sprintf("console: unknown command %q", e.Name)
	}
	return fmt.Sprintf("console: unknown command %q (available: %s)", e.Name, strings.Join(e.Available, ", "))
}

// Lookup finds a command by name. The first matching command wins.
func Lookup(commands []Command, name string) (Command, bool) {
	for _, command := range commands {
		if command != nil && command.Name() == name {
			return command, true
		}
	}
	return nil, false
}

// Names returns the registered command names in sorted order.
func Names(commands []Command) []string {
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		if command != nil {
			names = append(names, command.Name())
		}
	}
	sort.Strings(names)
	return names
}

// Run dispatches the first element of args to the matching command and passes
// the remaining arguments to it.
func Run(ctx context.Context, commands []Command, args []string) error {
	if len(args) == 0 {
		return ErrNoCommand
	}
	command, ok := Lookup(commands, args[0])
	if !ok {
		return &UnknownCommandError{Name: args[0], Available: Names(commands)}
	}
	return command.Run(ctx, args[1:])
}
