package validation

import (
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Length counts Unicode code points, so generated "min", "max" and "len"
// rules behave predictably for non-ASCII input.
func Length(value string) int {
	return utf8.RuneCountInString(value)
}

// Email reports whether value is a bare email address. Display names such as
// "Ada <ada@example.com>" are rejected because they are not valid input.
func Email(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

// URL reports whether value is an absolute HTTP or HTTPS URL with a host.
// Relative paths, userinfo and other schemes (javascript, data, mailto, ftp)
// are rejected.
func URL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		return true
	default:
		return false
	}
}

// UUID reports whether value is a canonical 8-4-4-4-12 hexadecimal UUID.
// Both upper and lower case hex digits are accepted.
func UUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !isHexDigit(c) {
				return false
			}
		}
	}
	return true
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
