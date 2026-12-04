package validate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanAndRenderNested(t *testing.T) {
	source := `package demo

type Address struct {
	City string ` + "`json:\"city\" validate:\"required,min=2\"`" + `
	Zip  string ` + "`json:\"zip\" validate:\"required,len=5\"`" + `
}

type Profile struct {
	Nickname string ` + "`json:\"nickname\" validate:\"required\"`" + `
}

type Contact struct {
	Kind  string ` + "`json:\"kind\" validate:\"required\"`" + `
	Value string ` + "`json:\"value\" validate:\"required\"`" + `
}

type CreateUser struct {
	ID       string     ` + "`json:\"id\" validate:\"required,uuid\"`" + `
	Website  string     ` + "`json:\"website\" validate:\"url\"`" + `
	Age      int        ` + "`json:\"age\" validate:\"gte=18,lte=120\"`" + `
	Score    float64    ` + "`json:\"score\" validate:\"gt=0\"`" + `
	Password string     ` + "`json:\"password\" validate:\"required,min=8\"`" + `
	Confirm  string     ` + "`json:\"confirm\" validate:\"required,eqfield=Password\"`" + `
	Address  Address    ` + "`json:\"address\" validate:\"nested\"`" + `
	Profile  *Profile   ` + "`json:\"profile\" validate:\"nested\"`" + `
	Contacts []Contact  ` + "`json:\"contacts\" validate:\"nested\"`" + `
	Friends  []*Profile ` + "`json:\"friends\" validate:\"nested\"`" + `
}
`
	dir := writeModule(t, map[string]string{"input.go": source})

	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if len(model.Types) != 4 {
		t.Fatalf("types = %d, want 4", len(model.Types))
	}
	var user *Type
	for i := range model.Types {
		if model.Types[i].Name == "CreateUser" {
			user = &model.Types[i]
		}
	}
	if user == nil || len(user.Fields) != 10 {
		t.Fatalf("CreateUser = %+v", user)
	}

	rendered, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(rendered)
	for _, want := range []string{
		"func (value *CreateUser) Validate() error",
		`validation.Collect(&errs, "address", err)`,
		"value.Address.Validate()",
		"if value.Profile != nil {",
		`validation.Collect(&errs, "profile", err)`,
		"for i := range value.Contacts {",
		"value.Contacts[i].Validate()",
		`validation.Collect(&errs, "contacts"+"["+strconv.Itoa(i)+"]", err)`,
		"for i := range value.Friends {",
		"if value.Friends[i] == nil {",
		`validation.Collect(&errs, "friends"+"["+strconv.Itoa(i)+"]", err)`,
		"!validation.UUID(value.ID)",
		"!validation.URL(value.Website)",
		"value.Age < 18",
		"value.Age > 120",
		"value.Score <= 0",
		"value.Confirm != value.Password",
		`errs.Add("confirm", "must match password")`,
		"\"strconv\"",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, OutputFile), rendered, 0o644); err != nil {
		t.Fatal(err)
	}
	testSource := `package demo

import (
	"errors"
	"testing"

	"github.com/Toolifya/bracket/validation"
)

func errsOf(t *testing.T, err error) validation.Errors {
	t.Helper()
	if err == nil {
		return nil
	}
	var errs validation.Errors
	if !errors.As(err, &errs) {
		t.Fatalf("error type = %T", err)
	}
	return errs
}

func validUser() CreateUser {
	return CreateUser{
		ID:       "550e8400-e29b-41d4-a716-446655440000",
		Website:  "https://example.com",
		Age:      30,
		Score:    4.5,
		Password: "supersecret",
		Confirm:  "supersecret",
		Address:  Address{City: "Ankara", Zip: "06000"},
		Profile:  &Profile{Nickname: "ada"},
		Contacts: []Contact{{Kind: "email", Value: "ada@example.com"}},
		Friends:  []*Profile{{Nickname: "bob"}, nil},
	}
}

func TestValid(t *testing.T) {
	user := validUser()
	if err := user.Validate(); err != nil {
		t.Fatalf("valid failed: %v", err)
	}
}

func TestNestedPaths(t *testing.T) {
	user := validUser()
	user.Address = Address{}
	user.Contacts = []Contact{{}}
	errs := errsOf(t, user.Validate())
	v := errs.Violations()
	for field, want := range map[string]string{
		"address.city":      "is required",
		"address.zip":       "is required",
		"contacts[0].kind":  "is required",
		"contacts[0].value": "is required",
	} {
		if v[field] != want {
			t.Errorf("%s = %q, want %q (all: %v)", field, v[field], want, v)
		}
	}
}

func TestExtendedRules(t *testing.T) {
	user := validUser()
	user.ID = "not-a-uuid"
	user.Website = "ftp:"
	user.Age = 10
	user.Score = -1
	user.Confirm = "different"
	errs := errsOf(t, user.Validate())
	v := errs.Violations()
	for field, want := range map[string]string{
		"id":      "must be a valid UUID",
		"website": "must be a valid URL",
		"age":     "must be greater than or equal to 18",
		"score":   "must be greater than 0",
		"confirm": "must match password",
	} {
		if v[field] != want {
			t.Errorf("%s = %q, want %q (all: %v)", field, v[field], want, v)
		}
	}
}
`
	if err := os.WriteFile(filepath.Join(dir, "validate_test.go"), []byte(testSource), 0o644); err != nil {
		t.Fatal(err)
	}

	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("generated nested validation failed: %v\n%s", err, output)
	}
}

func TestNestedSliceLengthRules(t *testing.T) {
	source := `package demo

type Item struct {
	Name string ` + "`json:\"name\" validate:\"required\"`" + `
}

type Cart struct {
	Items []Item ` + "`json:\"items\" validate:\"min=1,max=3,nested\"`" + `
}
`
	dir := writeModule(t, map[string]string{"input.go": source})

	model, err := scanPackage(t, dir)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	rendered, err := Render(model)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	text := string(rendered)
	for _, want := range []string{
		"len(value.Items) < 1",
		`errs.Add("items", "must contain at least 1 item")`,
		"len(value.Items) > 3",
		"for i := range value.Items {",
		`validation.Collect(&errs, "items"+"["+strconv.Itoa(i)+"]", err)`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated source does not contain %q:\n%s", want, text)
		}
	}
}

func TestValidationNestedErrors(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
	}{
		{
			name: "nested on scalar",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"nested\"`" + `
}
`,
			wantErr: "is not supported for string fields",
		},
		{
			name: "nested type without Validate",
			source: `package demo

type Child struct {
	Name string
}

type Input struct {
	Child Child ` + "`validate:\"nested\"`" + `
}
`,
			wantErr: "unsupported type",
		},
		{
			name: "eqfield unknown field",
			source: `package demo

type Input struct {
	A string ` + "`validate:\"eqfield=Missing\"`" + `
}
`,
			wantErr: "references unknown field",
		},
		{
			name: "eqfield incompatible types",
			source: `package demo

type Input struct {
	A string ` + "`validate:\"eqfield=B\"`" + `
	B int    ` + "`validate:\"min=1\"`" + `
}
`,
			wantErr: "cannot compare",
		},
		{
			name: "comparison on string",
			source: `package demo

type Input struct {
	Name string ` + "`validate:\"gt=1\"`" + `
}
`,
			wantErr: "is not supported for string fields",
		},
		{
			name: "url on integer",
			source: `package demo

type Input struct {
	Age int ` + "`validate:\"url\"`" + `
}
`,
			wantErr: "is not supported for signed integer fields",
		},
		{
			name: "negative gt on unsigned",
			source: `package demo

type Input struct {
	Count uint ` + "`validate:\"gt=-1\"`" + `
}
`,
			wantErr: "cannot be negative",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeModule(t, map[string]string{"input.go": test.source})
			_, err := scanPackage(t, dir)
			if err == nil {
				t.Fatal("Scan succeeded, want error")
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, test.wantErr)
			}
		})
	}
}
