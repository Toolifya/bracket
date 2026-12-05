package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/Toolifya/bracket/internal/codegen"
)

func runGenerate(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	check := flags.Bool("check", false, "fail if generated files are out of date")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: bracket generate [-check] [dir]")
		fmt.Fprintln(flags.Output(), "dir defaults to the current directory")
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

	var (
		result codegen.Result
		err    error
	)
	if *check {
		result, err = codegen.Check(dir)
	} else {
		result, err = codegen.Generate(dir)
	}
	if err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	if *check {
		return reportCheck(result, stdout, stderr)
	}
	return reportGenerate(result, stdout)
}

func reportCheck(result codegen.Result, stdout, stderr io.Writer) int {
	if result.Stale() {
		if result.Changed {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.Path)
		}
		if result.URLsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.URLsPath)
		}
		if result.ContainerChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.ContainerPath)
		}
		if result.MigrationsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.MigrationsPath)
		}
		if result.ValidationChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.ValidationPath)
		}
		if result.BindingsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.BindingsPath)
		}
		if result.CommandsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.CommandsPath)
		}
		if result.SchedulesChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.SchedulesPath)
		}
		if result.PoliciesChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.PoliciesPath)
		}
		if result.ViewsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.ViewsPath)
		}
		if result.EventsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.EventsPath)
		}
		if result.ModelsChanged {
			fmt.Fprintf(stderr, "bracket: %s is out of date; run bracket generate\n", result.ModelsPath)
		}
		return 1
	}

	fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.Path, routeCount(result.Routes))
	if result.URLs > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.URLsPath, routeURLCount(result.URLs))
	}
	if result.Components > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.ContainerPath, componentCount(result))
	}
	if result.Validated > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.ValidationPath, typeCount(result.Validated))
	}
	if result.Bindings > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.BindingsPath, bindingCount(result.Bindings))
	}
	if result.Migrations > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.MigrationsPath, migrationCount(result.Migrations))
	}
	if result.Commands > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.CommandsPath, commandCount(result.Commands))
	}
	if result.Schedules > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.SchedulesPath, scheduleCount(result.Schedules))
	}
	if result.Policies > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.PoliciesPath, policyCount(result.Policies))
	}
	if result.Views > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.ViewsPath, viewCount(result.Views))
	}
	if result.Events > 0 {
		fmt.Fprintf(stdout, "up to date: %s (%s)\n", result.EventsPath, eventCount(result.Events))
	}
	return 0
}

func reportGenerate(result codegen.Result, stdout io.Writer) int {
	status := "unchanged"
	if result.Changed {
		status = "generated"
	}
	fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.Path, routeCount(result.Routes))

	switch {
	case result.URLs > 0:
		status = "unchanged"
		if result.URLsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.URLsPath, routeURLCount(result.URLs))
	case result.URLsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.URLsPath)
	}

	switch {
	case result.Components > 0:
		status = "unchanged"
		if result.ContainerChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.ContainerPath, componentCount(result))
	case result.ContainerChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.ContainerPath)
	}

	switch {
	case result.Validated > 0:
		status = "unchanged"
		if result.ValidationChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.ValidationPath, typeCount(result.Validated))
	case result.ValidationChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.ValidationPath)
	}

	switch {
	case result.Bindings > 0:
		status = "unchanged"
		if result.BindingsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.BindingsPath, bindingCount(result.Bindings))
	case result.BindingsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.BindingsPath)
	}

	switch {
	case result.Models > 0:
		status = "unchanged"
		if result.ModelsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.ModelsPath, modelCount(result.Models))
	case result.ModelsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.ModelsPath)
	}

	switch {
	case result.Migrations > 0:
		status = "unchanged"
		if result.MigrationsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.MigrationsPath, migrationCount(result.Migrations))
	case result.MigrationsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.MigrationsPath)
	}

	switch {
	case result.Commands > 0:
		status = "unchanged"
		if result.CommandsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.CommandsPath, commandCount(result.Commands))
	case result.CommandsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.CommandsPath)
	}

	switch {
	case result.Schedules > 0:
		status = "unchanged"
		if result.SchedulesChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.SchedulesPath, scheduleCount(result.Schedules))
	case result.SchedulesChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.SchedulesPath)
	}

	switch {
	case result.Policies > 0:
		status = "unchanged"
		if result.PoliciesChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.PoliciesPath, policyCount(result.Policies))
	case result.PoliciesChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.PoliciesPath)
	}

	switch {
	case result.Views > 0:
		status = "unchanged"
		if result.ViewsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.ViewsPath, viewCount(result.Views))
	case result.ViewsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.ViewsPath)
	}

	switch {
	case result.Events > 0:
		status = "unchanged"
		if result.EventsChanged {
			status = "generated"
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", status, result.EventsPath, eventCount(result.Events))
	case result.EventsChanged:
		fmt.Fprintf(stdout, "removed %s\n", result.EventsPath)
	}
	return 0
}

func routeCount(count int) string {
	if count == 1 {
		return "1 route"
	}
	return fmt.Sprintf("%d routes", count)
}

func routeURLCount(count int) string {
	if count == 1 {
		return "1 route URL"
	}
	return fmt.Sprintf("%d route URLs", count)
}

func componentCount(result codegen.Result) string {
	count := fmt.Sprintf("%d", result.Components)
	if result.Components == 1 {
		count += " component"
	} else {
		count += " components"
	}
	if result.Config {
		count += ", config"
	}
	return count
}

func typeCount(count int) string {
	if count == 1 {
		return "1 validated type"
	}
	return fmt.Sprintf("%d validated types", count)
}

func bindingCount(count int) string {
	if count == 1 {
		return "1 form type"
	}
	return fmt.Sprintf("%d form types", count)
}

func modelCount(count int) string {
	if count == 1 {
		return "1 model"
	}
	return fmt.Sprintf("%d models", count)
}

func migrationCount(count int) string {
	if count == 1 {
		return "1 migration"
	}
	return fmt.Sprintf("%d migrations", count)
}

func commandCount(count int) string {
	if count == 1 {
		return "1 command"
	}
	return fmt.Sprintf("%d commands", count)
}

func scheduleCount(count int) string {
	if count == 1 {
		return "1 scheduled task"
	}
	return fmt.Sprintf("%d scheduled tasks", count)
}

func policyCount(count int) string {
	if count == 1 {
		return "1 policy"
	}
	return fmt.Sprintf("%d policies", count)
}

func viewCount(count int) string {
	if count == 1 {
		return "1 view"
	}
	return fmt.Sprintf("%d views", count)
}

func eventCount(count int) string {
	if count == 1 {
		return "1 event"
	}
	return fmt.Sprintf("%d events", count)
}
