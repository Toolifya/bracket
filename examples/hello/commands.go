package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/Toolifya/bracket"
)

// GreetCommand handles "greet [name]". Command functions are ordinary Go
// functions; bracket generate only records their names in commands_gen.go.
//
//bracket:command greet
func GreetCommand(ctx context.Context, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name := strings.Join(args, " ")
	if name == "" {
		name = "dünya"
	}
	fmt.Printf("merhaba, %s\n", name)
	return nil
}

// VersionCommand prints the framework version.
//
//bracket:command version
func VersionCommand(ctx context.Context, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fmt.Printf("bracket %s\n", bracket.Version)
	return nil
}

// Env prints the configured environment. It is a container command, so
// bracket generate resolves it through the injected App type and emits
// CommandsWith(container) instead of Commands.
//
//bracket:command env -> @App.Env
func (a *App) Env(ctx context.Context, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fmt.Printf("environment: %s\n", a.Config.Env)
	return nil
}
