package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Toolifya/bracket"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithInput(args, os.Stdin, stdout, stderr)
}

func runWithInput(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "doctor":
		return runDoctor(args[1:], stdout, stderr)
	case "generate":
		return runGenerate(args[1:], stdout, stderr)
	case "new":
		return runNew(args[1:], stdin, stdout, stderr)
	case "routes":
		return runRoutes(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "bracket %s\n", bracket.Version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "bracket: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `bracket - compile-time framework for Go

usage:
  bracket doctor [dir]              check toolchain, go.mod and generated files
  bracket generate [-check] [dir] generate routes, container, validation, migrations, commands, schedules, policies and views
  bracket new [dir]                  create a project (interactive without dir)
  bracket new -template api <dir>    create a project non-interactively
  bracket routes [-json] [dir]      list declared //bracket:route entries
  bracket serve [-addr host:port] [-generate] [dir]
                                    run "go run ." in a project
  bracket version                   print the framework version
  bracket help                      show this help

annotations:
  //bracket:route METHOD /path -> handler [middleware...]
  //bracket:provide                          (on a constructor function)
  //bracket:inject                           (on a struct)
  //bracket:config                           (on a struct with env tags)
  //bracket:migration NAME (on a migration function)
  //bracket:command NAME             (plain command function)
  //bracket:command NAME -> @C.Method (container command via DI)
  //bracket:schedule NAME CRON       (plain task function)
  //bracket:schedule NAME CRON -> @C.M (container task via DI)
  //bracket:policy NAME              (plain policy function)
  //bracket:policy NAME -> @C.Method  (container policy via DI)
  //bracket:view NAME (renders views/NAME.html inside views/layout.html)
  //bracket:model                            (on a struct; emits Scan<Name>)
  validate:"required,min=2,email"            (on request struct fields)

example:
  //bracket:route GET /users/{id} -> users.Show
  //bracket:route POST /users -> users.Create requireJSON
  //bracket:route GET /todos -> @TodoController.Index   (container-resolved)

  //bracket:provide
  func NewUserRepository(logger *slog.Logger) *UserRepository
`)
}
