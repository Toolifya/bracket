package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/Toolifya/bracket/internal/codegen"
)

type routeView struct {
	Method     string   `json:"method"`
	Pattern    string   `json:"pattern"`
	Handler    string   `json:"handler"`
	Middleware []string `json:"middleware,omitempty"`
	Name       string   `json:"name,omitempty"`
}

func runRoutes(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("routes", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "print routes as JSON")
	flags.Usage = func() {
		fmt.Fprint(stderr, `usage: bracket routes [-json] [dir]

Lists the //bracket:route declarations in dir (default ".").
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

	pkg, err := codegen.Scan(dir)
	if err != nil {
		fmt.Fprintf(stderr, "bracket: %v\n", err)
		return 1
	}

	routes := make([]routeView, 0, len(pkg.Routes))
	for _, route := range pkg.Routes {
		routes = append(routes, routeView{
			Method:     route.Method,
			Pattern:    route.Pattern,
			Handler:    route.Handler,
			Middleware: append([]string(nil), route.Middleware...),
			Name:       route.Name,
		})
	}
	sort.SliceStable(routes, func(i, j int) bool {
		if routes[i].Pattern != routes[j].Pattern {
			return routes[i].Pattern < routes[j].Pattern
		}
		return routes[i].Method < routes[j].Method
	})

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(routes); err != nil {
			fmt.Fprintf(stderr, "bracket: %v\n", err)
			return 1
		}
		return 0
	}

	if len(routes) == 0 {
		fmt.Fprintln(stdout, "no routes found")
		return 0
	}
	methodWidth := len("METHOD")
	patternWidth := len("PATTERN")
	for _, route := range routes {
		if len(route.Method) > methodWidth {
			methodWidth = len(route.Method)
		}
		if len(route.Pattern) > patternWidth {
			patternWidth = len(route.Pattern)
		}
	}
	fmt.Fprintf(stdout, "%-*s  %-*s  %s\n", methodWidth, "METHOD", patternWidth, "PATTERN", "HANDLER")
	for _, route := range routes {
		handler := route.Handler
		if route.Name != "" {
			handler += "  (name=" + route.Name + ")"
		}
		if len(route.Middleware) > 0 {
			handler += "  middleware=" + strings.Join(route.Middleware, ",")
		}
		fmt.Fprintf(stdout, "%-*s  %-*s  %s\n", methodWidth, route.Method, patternWidth, route.Pattern, handler)
	}
	return 0
}
