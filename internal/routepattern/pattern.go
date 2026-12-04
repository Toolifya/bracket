// Package routepattern parses the route patterns shared by the HTTP router
// and the compile-time route generator.
package routepattern

import (
	"fmt"
	"strings"
	"unicode"
)

// Kind describes how a single path segment is matched.
type Kind uint8

const (
	// Static matches the segment literally.
	Static Kind = iota + 1
	// Param matches exactly one segment and captures it.
	Param
	// CatchAll matches the remaining segments and captures them.
	CatchAll
)

// Segment is one parsed part of a route pattern.
type Segment struct {
	Kind  Kind
	Value string // literal value for Static, parameter name otherwise
}

// Pattern is a parsed, canonical route pattern.
type Pattern struct {
	Raw       string
	Path      string // canonical path (no trailing slash except for "/")
	Signature string // structural form, e.g. "/users/{}" (parameter names ignored)
	Segments  []Segment
}

// Parse validates raw and returns its canonical form.
//
// Syntax:
//
//	/users/{id}       one captured segment
//	/files/{path...}  captured remainder; must be the last segment
func Parse(raw string) (Pattern, error) {
	if raw == "" {
		return Pattern{}, fmt.Errorf("route pattern must not be empty")
	}
	if !strings.HasPrefix(raw, "/") {
		return Pattern{}, fmt.Errorf("route pattern %q must start with /", raw)
	}
	if strings.ContainsAny(raw, "?#") {
		return Pattern{}, fmt.Errorf("route pattern %q must not contain a query or fragment", raw)
	}

	path := raw
	for len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	if path == "/" {
		return Pattern{Raw: raw, Path: "/", Signature: "/"}, nil
	}

	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	segments := make([]Segment, 0, len(parts))
	seen := make(map[string]bool, len(parts))

	for i, part := range parts {
		if part == "" {
			return Pattern{}, fmt.Errorf("route pattern %q has an empty segment", raw)
		}
		if !strings.HasPrefix(part, "{") {
			if strings.ContainsAny(part, "{}") {
				return Pattern{}, fmt.Errorf("route pattern %q contains a malformed segment %q", raw, part)
			}
			if part == "." || part == ".." {
				return Pattern{}, fmt.Errorf("route pattern %q must not contain %q segments", raw, part)
			}
			segments = append(segments, Segment{Kind: Static, Value: part})
			continue
		}
		if !strings.HasSuffix(part, "}") {
			return Pattern{}, fmt.Errorf("route pattern %q contains a malformed segment %q", raw, part)
		}

		inner := part[1 : len(part)-1]
		kind := Param
		name := inner
		if strings.HasSuffix(inner, "...") {
			kind = CatchAll
			name = strings.TrimSuffix(inner, "...")
		}
		if err := validateName(name); err != nil {
			return Pattern{}, fmt.Errorf("route pattern %q: %w", raw, err)
		}
		if seen[name] {
			return Pattern{}, fmt.Errorf("route pattern %q repeats parameter %q", raw, name)
		}
		if kind == CatchAll && i != len(parts)-1 {
			return Pattern{}, fmt.Errorf("route pattern %q: catch-all parameter %q must be last", raw, name)
		}
		seen[name] = true
		segments = append(segments, Segment{Kind: kind, Value: name})
	}

	return Pattern{
		Raw:       raw,
		Path:      canonicalPath(segments),
		Signature: signaturePath(segments),
		Segments:  segments,
	}, nil
}

func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("parameter name must not be empty")
	}
	for _, r := range name {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		return fmt.Errorf("parameter name %q may only contain letters, digits and underscores", name)
	}
	return nil
}

func signaturePath(segments []Segment) string {
	var b strings.Builder
	for _, seg := range segments {
		b.WriteByte('/')
		switch seg.Kind {
		case Static:
			b.WriteString(seg.Value)
		case Param:
			b.WriteString("{}")
		case CatchAll:
			b.WriteString("{...}")
		}
	}
	if b.Len() == 0 {
		return "/"
	}
	return b.String()
}

func canonicalPath(segments []Segment) string {
	var b strings.Builder
	for _, seg := range segments {
		b.WriteByte('/')
		switch seg.Kind {
		case Static:
			b.WriteString(seg.Value)
		case Param:
			b.WriteByte('{')
			b.WriteString(seg.Value)
			b.WriteByte('}')
		case CatchAll:
			b.WriteByte('{')
			b.WriteString(seg.Value)
			b.WriteString("...}")
		}
	}
	if b.Len() == 0 {
		return "/"
	}
	return b.String()
}
