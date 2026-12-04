package codegen

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"

	"github.com/Toolifya/bracket/internal/routepattern"
)

// Route is a single //bracket:route declaration.
type Route struct {
	Method       string
	Pattern      string
	Handler      string
	DIController string
	DIMethod     string
	Middleware   []string
	Name         string
	URLMethod    string
	Pos          token.Position

	signature string
}

func parseAnnotation(args string, pos token.Position) (Route, error) {
	fields := strings.Fields(args)
	if len(fields) < 3 {
		return Route{}, fmt.Errorf("expected \"METHOD /path -> handler [middleware...]\", got %q", args)
	}

	method := strings.ToUpper(fields[0])
	if !validMethod(method) {
		return Route{}, fmt.Errorf("invalid HTTP method %q", fields[0])
	}

	pattern, err := routepattern.Parse(fields[1])
	if err != nil {
		return Route{}, err
	}

	index := 2
	if fields[index] == "->" {
		index++
	}
	if index >= len(fields) {
		return Route{}, fmt.Errorf("missing handler expression")
	}

	handler := fields[index]
	diController := ""
	diMethod := ""
	if strings.HasPrefix(handler, "@") {
		spec := strings.TrimPrefix(handler, "@")
		controller, method, ok := strings.Cut(spec, ".")
		if !ok || !validIdentifier(controller) || !validIdentifier(method) {
			return Route{}, fmt.Errorf("container handler %q must look like @Controller.Method", handler)
		}
		diController = controller
		diMethod = method
	} else if _, err := parser.ParseExpr(handler); err != nil {
		return Route{}, fmt.Errorf("handler %q is not a Go expression", handler)
	}

	remaining := fields[index+1:]
	middleware := make([]string, 0, len(remaining))
	var (
		name      string
		urlMethod string
	)
	for _, expression := range remaining {
		if strings.HasPrefix(expression, "name=") {
			if name != "" {
				return Route{}, fmt.Errorf("route name declared more than once")
			}
			name = strings.TrimPrefix(expression, "name=")
			if err := validateRouteName(name); err != nil {
				return Route{}, err
			}
			method, err := routeMethodName(name)
			if err != nil {
				return Route{}, err
			}
			urlMethod = method
			continue
		}
		if _, err := parser.ParseExpr(expression); err != nil {
			return Route{}, fmt.Errorf("middleware %q is not a Go expression", expression)
		}
		middleware = append(middleware, expression)
	}

	return Route{
		Method:       method,
		Pattern:      pattern.Path,
		Handler:      handler,
		DIController: diController,
		DIMethod:     diMethod,
		Middleware:   middleware,
		Name:         name,
		URLMethod:    urlMethod,
		Pos:          pos,
		signature:    pattern.Signature,
	}, nil
}

func validIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for index, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9' && index > 0:
		default:
			return false
		}
	}
	return true
}

func validateRouteName(name string) error {
	if name == "" {
		return fmt.Errorf("route name must not be empty")
	}
	if len(name) > 128 {
		return fmt.Errorf("route name %q is too long", name)
	}
	for index, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '.', r == '-', r == '_':
		default:
			return fmt.Errorf("route name %q may only contain letters, digits, '.', '-' and '_'", name)
		}
		if index == 0 && !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return fmt.Errorf("route name %q must start with a letter", name)
		}
	}
	return nil
}

func routeMethodName(name string) (string, error) {
	var b strings.Builder
	upper := true
	for _, r := range name {
		switch {
		case r == '.' || r == '-' || r == '_':
			upper = true
		case r >= 'a' && r <= 'z':
			if upper {
				r -= 'a' - 'A'
			}
			b.WriteRune(r)
			upper = false
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
			upper = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			upper = false
		}
	}
	method := b.String()
	if method == "" {
		return "", fmt.Errorf("route name %q does not produce a method name", name)
	}
	if method[0] >= '0' && method[0] <= '9' {
		method = "Route" + method
	}
	return method, nil
}

func validMethod(method string) bool {
	if method == "" {
		return false
	}
	for i := 0; i < len(method); i++ {
		c := method[i]
		switch {
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}
