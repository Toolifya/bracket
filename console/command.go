package console

import "context"

// Handler is the executable body of a command. Args contains only the
// arguments after the command name.
type Handler func(ctx context.Context, args []string) error

// Command is a named, executable unit registered at generation time.
type Command interface {
	// Name is the unique command name used on the command line.
	Name() string
	// Run executes the command with arguments following its name.
	Run(ctx context.Context, args []string) error
}

type command struct {
	name    string
	handler Handler
}

// New adapts a plain function to a Command. Names are validated by bracket
// generate; generated registries therefore never contain an empty name.
func New(name string, handler Handler) Command {
	return command{name: name, handler: handler}
}

func (c command) Name() string { return c.name }

func (c command) Run(ctx context.Context, args []string) error {
	return c.handler(ctx, args)
}
