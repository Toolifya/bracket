package validation

import (
	"errors"
	"testing"
)

func TestErrors(t *testing.T) {
	var errs Errors
	if !errs.Empty() {
		t.Fatal("zero Errors should be empty")
	}
	if errs.Error() != "" || errs.Violations() != nil {
		t.Fatal("zero Errors should have no output")
	}

	errs.Add("name", "is required")
	errs.Add("email", "must be a valid email address")
	errs.Add("name", "must be at least 2 characters")

	if errs.Empty() {
		t.Fatal("Errors should not be empty")
	}
	if got, want := errs.Error(), "name: is required; email: must be a valid email address; name: must be at least 2 characters"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	violations := errs.Violations()
	if violations["name"] != "is required; must be at least 2 characters" {
		t.Errorf("name violation = %q", violations["name"])
	}
	if violations["email"] != "must be a valid email address" {
		t.Errorf("email violation = %q", violations["email"])
	}
}

func TestRules(t *testing.T) {
	if Length("merhaba") != 7 {
		t.Errorf("Length(merhaba) = %d", Length("merhaba"))
	}
	if Length("çğü") != 3 {
		t.Errorf("Length(çğü) = %d", Length("çğü"))
	}

	for _, value := range []string{"ada@example.com", "a.b+tag@example.co"} {
		if !Email(value) {
			t.Errorf("Email(%q) = false", value)
		}
	}
	for _, value := range []string{"", "ada", "ada@", "Ada <ada@example.com>", " ada@example.com"} {
		if Email(value) {
			t.Errorf("Email(%q) = true", value)
		}
	}
}

func TestURL(t *testing.T) {
	for _, value := range []string{
		"https://example.com",
		"http://example.com/path?q=1",
		"https://sub.example.com:8443/x",
	} {
		if !URL(value) {
			t.Errorf("URL(%q) = false", value)
		}
	}
	for _, value := range []string{
		"",
		"example.com",
		"/relative",
		"ftp:",
		"mailto:ada@example.com",
		"http://",
	} {
		if URL(value) {
			t.Errorf("URL(%q) = true", value)
		}
	}
}

func TestUUID(t *testing.T) {
	for _, value := range []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"550E8400-E29B-41D4-A716-446655440000",
	} {
		if !UUID(value) {
			t.Errorf("UUID(%q) = false", value)
		}
	}
	for _, value := range []string{
		"",
		"550e8400e29b41d4a716446655440000",
		"550e8400-e29b-41d4-a716-44665544000g",
		"550e8400-e29b-41d4-a716-44665544000",
		"z50e8400-e29b-41d4-a716-446655440000",
	} {
		if UUID(value) {
			t.Errorf("UUID(%q) = true", value)
		}
	}
}

func TestCollect(t *testing.T) {
	var errs Errors
	errs.Add("existing", "kept")

	Collect(&errs, "address", Errors{
		{Field: "city", Message: "is required"},
		{Field: "", Message: "bad"},
	})
	Collect(&errs, "", nil)
	Collect(&errs, "root", errors.New("boom"))
	Collect(&errs, "", Errors{{Field: "x", Message: "y"}})

	want := "existing: kept; address.city: is required; address: bad; root: boom; x: y"
	if got := errs.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if errs.Violations()["address.city"] != "is required" {
		t.Errorf("address.city = %q", errs.Violations()["address.city"])
	}
}
