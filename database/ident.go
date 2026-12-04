package database

import (
	"errors"
	"strings"
)

// ErrInvalidIdentifier is returned when a table or column name is not a plain
// SQL identifier. Builders refuse anything else so that values can never be
// silently pasted into SQL.
var ErrInvalidIdentifier = errors.New("database: identifier must start with a letter or underscore and contain only letters, digits, underscores and dots")

// validIdentifier accepts dotted names such as "users.id" so a column can be
// qualified without trusting the caller with raw SQL fragments.
func validIdentifier(name string) bool {
	if name == "" {
		return false
	}
	segmentLength := 0
	segmentStart := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_':
			segmentLength++
			segmentStart = false
		case c >= '0' && c <= '9':
			if segmentStart {
				return false
			}
			segmentLength++
		case c == '.':
			if segmentLength == 0 {
				return false
			}
			segmentLength = 0
			segmentStart = true
		default:
			return false
		}
	}
	return segmentLength > 0
}

// validIdentifierList reports the first invalid name in names.
func validIdentifierList(names []string) (string, bool) {
	for _, name := range names {
		if !validIdentifier(name) {
			return name, false
		}
	}
	return "", true
}

// checkIdentifiers returns ErrInvalidIdentifier wrapped with context when any
// name is unacceptable.
func checkIdentifiers(kind string, names ...string) error {
	if name, ok := validIdentifierList(names); !ok {
		return wrapIdentifierError(kind, name)
	}
	return nil
}

func wrapIdentifierError(kind, name string) error {
	return errors.Join(ErrInvalidIdentifier, errors.New(kind+" "+quoteName(name)+" is not a valid identifier"))
}

func quoteName(name string) string {
	return "\"" + strings.TrimSpace(name) + "\""
}

// validSelectName accepts * and table.* in addition to plain identifiers.
func validSelectName(name string) bool {
	if name == "*" {
		return true
	}
	if strings.HasSuffix(name, ".*") {
		return validIdentifier(strings.TrimSuffix(name, ".*"))
	}
	return validIdentifier(name)
}

// checkColumnNames validates a select column list.
func checkColumnNames(kind string, names []string) error {
	for _, name := range names {
		if !validSelectName(name) {
			return wrapIdentifierError(kind, name)
		}
	}
	return nil
}
