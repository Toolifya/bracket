package http

import (
	"errors"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type formBindInput struct {
	Name        string
	Tags        []string
	Seen        url.Values
	ValidateErr error
}

func (f *formBindInput) BindForm(form url.Values) error {
	f.Seen = form
	f.Name = form.Get("name")
	f.Tags = form["tags"]
	return nil
}

func (f *formBindInput) Validate() error { return f.ValidateErr }

func TestContextBindForm(t *testing.T) {
	ctx, _ := newTestContext(MethodGet, "/?name=ada&tags=go&tags=web", "")
	var input formBindInput
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm error: %v", err)
	}
	if input.Name != "ada" {
		t.Fatalf("name = %q", input.Name)
	}
	if len(input.Tags) != 2 || input.Tags[0] != "go" || input.Tags[1] != "web" {
		t.Fatalf("tags = %v", input.Tags)
	}

	ctx, _ = newTestContext(MethodPost, "/?name=query&tags=query", "name=body&tags=body")
	ctx.Request.Header.Set("Content-Type", formContentType)
	input = formBindInput{}
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm error: %v", err)
	}
	if input.Name != "body" {
		t.Fatalf("body name = %q, want precedence", input.Name)
	}
	if got := input.Seen["tags"]; len(got) != 2 || got[0] != "body" || got[1] != "query" {
		t.Fatalf("merged tags = %v", got)
	}
}

func TestContextBindFormContentType(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "name=ada")
	ctx.Request.Header.Set("Content-Type", "application/json")
	var input formBindInput
	err := ctx.BindForm(&input)
	if !errors.Is(err, ErrUnsupportedFormContentType) {
		t.Fatalf("error = %v, want ErrUnsupportedFormContentType", err)
	}
	if got := AsError(err); got.Status != StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want %d", got.Status, StatusUnsupportedMediaType)
	}

	ctx, _ = newTestContext(MethodPost, "/", "name=ada")
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
	input = formBindInput{}
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("charset form error: %v", err)
	}
	if input.Name != "ada" {
		t.Fatalf("name = %q", input.Name)
	}
}

func TestContextBindFormLimit(t *testing.T) {
	body := "name=ada"
	ctx, _ := newTestContext(MethodPost, "/", body)
	ctx.Request.Header.Set("Content-Type", formContentType)
	var input formBindInput
	if err := ctx.BindFormLimit(&input, int64(len(body))); err != nil {
		t.Fatalf("exact limit: %v", err)
	}

	ctx, _ = newTestContext(MethodPost, "/", body)
	ctx.Request.Header.Set("Content-Type", formContentType)
	input = formBindInput{}
	if err := ctx.BindFormLimit(&input, int64(len(body)-1)); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("over limit error = %v, want ErrBodyTooLarge", err)
	}
	if got := AsError(ErrBodyTooLarge); got.Status != StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got.Status, StatusRequestEntityTooLarge)
	}

	ctx, _ = newTestContext(MethodPost, "/", body)
	ctx.Request.Header.Set("Content-Type", formContentType)
	ctx.Request.ContentLength = int64(len(body)) + 1
	if err := ctx.BindFormLimit(&input, int64(len(body))); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("lying Content-Length error = %v", err)
	}
}

func TestContextBindFormMalformed(t *testing.T) {
	ctx, _ := newTestContext(MethodGet, "/?name=%zz", "")
	var input formBindInput
	err := ctx.BindForm(&input)
	if err == nil {
		t.Fatal("expected malformed query error")
	}
	if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, want %d", got.Status, StatusBadRequest)
	}

	ctx, _ = newTestContext(MethodPost, "/", "name=%zz")
	ctx.Request.Header.Set("Content-Type", formContentType)
	err = ctx.BindForm(&input)
	if err == nil {
		t.Fatal("expected malformed body error")
	}
	if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, want %d", got.Status, StatusBadRequest)
	}
}

func TestContextBindFormValidationAndBinder(t *testing.T) {
	ctx, _ := newTestContext(MethodGet, "/?name=ada", "")
	sentinel := errors.New("invalid form")
	input := formBindInput{ValidateErr: sentinel}
	if err := ctx.BindForm(&input); !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want sentinel", err)
	}

	var unbound any = &bindInput{}
	ctx, _ = newTestContext(MethodGet, "/", "")
	if err := ctx.BindForm(unbound); !errors.Is(err, ErrNoFormBinder) {
		t.Fatalf("error = %v, want ErrNoFormBinder", err)
	}
	if got := AsError(ErrNoFormBinder); got.Status != StatusInternalServerError {
		t.Fatalf("status = %d", got.Status)
	}
}

func TestContextBindFormReusesParsedPostForm(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/?name=query", "name=body")
	ctx.Request.Header.Set("Content-Type", formContentType)
	if err := ctx.Request.ParseForm(); err != nil {
		t.Fatal(err)
	}
	ctx.Request.Body = nil
	var input formBindInput
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm error: %v", err)
	}
	if input.Name != "body" {
		t.Fatalf("name = %q, want body", input.Name)
	}
}

func TestContextBindFormNilBodyQueryOnly(t *testing.T) {
	ctx := NewContext(httptest.NewRecorder(), httptest.NewRequest(MethodGet, "/?name=ada", nil))
	var input formBindInput
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm error: %v", err)
	}
	if input.Name != "ada" {
		t.Fatalf("name = %q", input.Name)
	}
	if !strings.EqualFold(input.Name, "ADA") {
		t.Fatalf("name = %q", input.Name)
	}
}
