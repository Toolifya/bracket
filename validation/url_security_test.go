package validation

import "testing"

func TestURLOnlyAcceptsHTTPAndHTTPS(t *testing.T) {
	valid := []string{
		"https://example.com",
		"http://example.com/path?q=1",
		"HTTPS://EXAMPLE.COM",
	}
	for _, value := range valid {
		if !URL(value) {
			t.Errorf("URL(%q) = false, want true", value)
		}
	}
	invalid := []string{
		"javascript://alert(1)",
		"data://x/y",
		"ftp://example.com",
		"//example.com",
		"mailto:a@example.com",
		"https://user:pass@example.com",
		"/relative",
		"",
	}
	for _, value := range invalid {
		if URL(value) {
			t.Errorf("URL(%q) = true, want false", value)
		}
	}
}
