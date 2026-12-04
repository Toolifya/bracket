package annotation

import "testing"

func TestArgs(t *testing.T) {
	tests := []struct {
		text      string
		directive string
		want      string
		ok        bool
	}{
		{"//bracket:route GET / -> Home", Route, "GET / -> Home", true},
		{"  // bracket:route GET / -> Home", Route, "GET / -> Home", true},
		{"//bracket:route", Route, "", true},
		{"//bracket:routefoo", Route, "", false},
		{"//bracket:provide", Provide, "", true},
		{"//bracket:view users/show", View, "users/show", true},
		{"/* bracket:route GET / */", Route, "", false},
		{"// other", Route, "", false},
	}

	for _, test := range tests {
		got, ok := Args(test.text, test.directive)
		if ok != test.ok || got != test.want {
			t.Errorf("Args(%q, %q) = %q, %v; want %q, %v", test.text, test.directive, got, ok, test.want, test.ok)
		}
	}
}

func TestHas(t *testing.T) {
	if !Has("//bracket:inject", Inject) {
		t.Error("Has returned false")
	}
	if Has("//bracket:injection", Inject) {
		t.Error("Has matched a prefix")
	}
}
