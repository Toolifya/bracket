package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func runServe(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "", "listen address exported as ADDR and BRACKET_ADDR")
	generate := flags.Bool("generate", false, "run go generate ./... before starting")
	flags.Usage = func() {
		fmt.Fprint(stderr, `usage: bracket serve [-addr host:port] [-generate] [dir]

Runs "go run ." inside dir (default "."). -addr exports ADDR and BRACKET_ADDR
so the scaffolded main picks it up. -generate runs "go generate ./..." first.
`)
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}

	dir := flags.Arg(0)
	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}
	if info, err := os.Stat(absDir); err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "bracket: %s is not a directory\n", absDir)
		return 1
	}

	if *generate {
		generateCommand := exec.Command("go", "generate", "./...")
		generateCommand.Dir = absDir
		generateCommand.Stdout = stdout
		generateCommand.Stderr = stderr
		if err := generateCommand.Run(); err != nil {
			fmt.Fprintf(stderr, "bracket: generate failed: %v\n", err)
			return 1
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	command := newServeCommand(ctx, absDir, *addr)
	command.Stdin = os.Stdin
	command.Stdout = stdout
	command.Stderr = stderr

	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return 0
		}
		if exitError, ok := err.(*exec.ExitError); ok {
			return exitError.ExitCode()
		}
		fmt.Fprintf(stderr, "bracket: serve: %v\n", err)
		return 1
	}
	return 0
}

// newServeCommand builds the "go run ." command used by serve. It is separated
// so tests can inspect the working directory, arguments and environment.
func newServeCommand(ctx context.Context, dir, addr string) *exec.Cmd {
	command := exec.CommandContext(ctx, "go", "run", ".")
	command.Dir = dir
	command.Cancel = func() error {
		if command.Process == nil {
			return nil
		}
		return command.Process.Signal(os.Interrupt)
	}
	command.WaitDelay = 5 * time.Second
	if addr != "" {
		command.Env = append(os.Environ(),
			"ADDR="+addr,
			"BRACKET_ADDR="+addr,
		)
	}
	return command
}
