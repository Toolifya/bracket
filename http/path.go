package http

import (
	"net/url"
	"strings"

	"github.com/Toolifya/bracket/internal/routepattern"
)

// PathFor builds a path from a route pattern and positional parameter values.
// Values are consumed in pattern order. A catch-all value may contain slashes;
// each segment is escaped separately. Invalid patterns or a parameter count
// mismatch panic because they are programming errors.
func PathFor(pattern string, params ...string) string {
	parsed, err := routepattern.Parse(pattern)
	if err != nil {
		panic("http: " + err.Error())
	}
	var b strings.Builder
	index := 0
	for _, segment := range parsed.Segments {
		b.WriteByte('/')
		switch segment.Kind {
		case routepattern.Static:
			b.WriteString(segment.Value)
		case routepattern.Param:
			if index >= len(params) {
				panic("http: PathFor: not enough parameters for " + pattern)
			}
			b.WriteString(url.PathEscape(params[index]))
			index++
		case routepattern.CatchAll:
			if index >= len(params) {
				panic("http: PathFor: not enough parameters for " + pattern)
			}
			b.WriteString(escapeCatchAll(params[index]))
			index++
		}
	}
	if index != len(params) {
		panic("http: PathFor: too many parameters for " + pattern)
	}
	if b.Len() == 0 {
		return "/"
	}
	return b.String()
}

func escapeCatchAll(value string) string {
	value = strings.Trim(value, "/")
	if value == "" {
		return ""
	}
	parts := strings.Split(value, "/")
	for index, part := range parts {
		parts[index] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
