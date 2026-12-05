// Package annotation parses the //bracket: directives found in Go comments.
package annotation

import "strings"

// Supported directives.
const (
	Route     = "bracket:route"
	Provide   = "bracket:provide"
	Inject    = "bracket:inject"
	Config    = "bracket:config"
	Migration = "bracket:migration"
	Command   = "bracket:command"
	Schedule  = "bracket:schedule"
	Policy    = "bracket:policy"
	View      = "bracket:view"
	Event     = "bracket:event"
	Listener  = "bracket:listener"
	Model     = "bracket:model"
)

// Args matches a single line comment against directive and returns the
// trimmed argument text. The directive must be followed by whitespace.
func Args(text, directive string) (string, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "//") {
		return "", false
	}
	text = strings.TrimSpace(strings.TrimPrefix(text, "//"))
	if !strings.HasPrefix(text, directive) {
		return "", false
	}
	rest := strings.TrimPrefix(text, directive)
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// Has reports whether text contains directive.
func Has(text, directive string) bool {
	_, ok := Args(text, directive)
	return ok
}
