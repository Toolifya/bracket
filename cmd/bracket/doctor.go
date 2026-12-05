package main

import (
	"flag"
	"fmt"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Toolifya/bracket/internal/codegen"
)

func runDoctor(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprint(stderr, `usage: bracket doctor [dir]

Checks the Go toolchain, go.mod, and generated files for a project.
`)
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return 2
	}
	dir := "."
	if flags.NArg() == 1 {
		dir = flags.Arg(0)
	}

	failed := false
	report := func(ok bool, format string, values ...any) {
		status := "ok"
		if !ok {
			status = "fail"
			failed = true
		}
		fmt.Fprintf(stdout, "%-4s  %s\n", status, fmt.Sprintf(format, values...))
	}

	toolchain := runtime.Version()
	if version.IsValid(toolchain) && version.Compare(toolchain, "go1.24") < 0 {
		report(false, "toolchain %s is older than go1.24", toolchain)
	} else {
		report(true, "toolchain %s", toolchain)
	}

	content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		report(false, "go.mod: %v", err)
	} else {
		module, goDirective := parseGoMod(string(content))
		if module == "" {
			report(false, "go.mod does not declare a module path")
		} else {
			report(true, "module %s", module)
		}
		switch {
		case goDirective == "":
			report(false, "go.mod does not declare a go version")
		case version.Compare("go"+goDirective, "go1.24") < 0:
			report(false, "go directive %s is older than 1.24", goDirective)
		default:
			report(true, "go %s", goDirective)
		}
	}

	result, err := codegen.Check(dir)
	switch {
	case err != nil:
		report(false, "generate check: %v", err)
	case result.Stale():
		for _, file := range result.StaleFiles() {
			report(false, "%s is out of date", file)
		}
		fmt.Fprintf(stdout, "run: bracket generate %s\n", dir)
	default:
		report(true, "generated files are up to date")
	}

	if failed {
		return 1
	}
	return 0
}

// parseGoMod extracts the module path and go directive from go.mod. The file
// format is line-oriented for these two directives.
func parseGoMod(content string) (module, goDirective string) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "module "):
			module = strings.TrimSpace(strings.TrimPrefix(line, "module "))
		case strings.HasPrefix(line, "go "):
			goDirective = strings.TrimSpace(strings.TrimPrefix(line, "go "))
		}
	}
	return module, goDirective
}
