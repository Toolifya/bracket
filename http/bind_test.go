package http

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/validation"
)

type bindInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (b *bindInput) Validate() error {
	var errs validation.Errors
	if b.Name == "" {
		errs.Add("name", "is required")
	} else if validation.Length(b.Name) < 2 {
		errs.Add("name", "must be at least 2 characters")
	}
	if !validation.Email(b.Email) {
		errs.Add("email", "must be a valid email address")
	}
	if errs.Empty() {
		return nil
	}
	return errs
}

func TestContextBindJSON(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", `{"name":"ada","email":"ada@example.com"}`)
	var input bindInput
	if err := ctx.BindJSON(&input); err != nil {
		t.Fatalf("BindJSON error: %v", err)
	}
	if input.Name != "ada" || input.Email != "ada@example.com" {
		t.Fatalf("input = %+v", input)
	}

	ctx, _ = newTestContext(MethodPost, "/", `{`)
	if err := ctx.BindJSON(&input); err == nil {
		t.Fatal("expected malformed JSON error")
	} else if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, want %d", got.Status, StatusBadRequest)
	}

	ctx, _ = newTestContext(MethodPost, "/", `{}`)
	var invalid bindInput
	err := ctx.BindJSON(&invalid)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if got := AsError(err); got.Status != StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", got.Status, StatusUnprocessableEntity)
	}
}

func TestKernelValidationErrorBody(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Post("/users", func(c *Context) error {
		var input bindInput
		if err := c.BindJSON(&input); err != nil {
			return err
		}
		return c.JSON(StatusCreated, input)
	})

	recorder := perform(kernel, MethodPost, "/users", `{"name":"a","email":"nope"}`)
	if recorder.Code != StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{
		`"status":422`,
		`"message":"validation failed"`,
		`"fields"`,
		`"name":"must be at least 2 characters"`,
		`"email":"must be a valid email address"`,
	} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}

	recorder = perform(kernel, MethodPost, "/users", `{"name":"ada","email":"ada@example.com"}`)
	if recorder.Code != StatusCreated {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestKernelBindJSONMalformedBody(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Post("/users", func(c *Context) error {
		var input bindInput
		return c.BindJSON(&input)
	})

	recorder := perform(kernel, MethodPost, "/users", `{`)
	if recorder.Code != StatusBadRequest {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "valid JSON") {
		t.Errorf("body = %q", recorder.Body.String())
	}
}

func TestDecodeJSONBodyLimit(t *testing.T) {
	body := `{"name":"ada","email":"ada@example.com"}`
	ctx, _ := newTestContext(MethodPost, "/", body)
	var input bindInput
	if err := ctx.DecodeJSONLimit(&input, int64(len(body))); err != nil {
		t.Fatalf("exact limit: %v", err)
	}

	ctx, _ = newTestContext(MethodPost, "/", body)
	if err := ctx.DecodeJSONLimit(&input, int64(len(body)-1)); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("over limit error = %v, want ErrBodyTooLarge", err)
	}

	ctx, _ = newTestContext(MethodPost, "/", body)
	ctx.Request.ContentLength = 1
	if err := ctx.DecodeJSONLimit(&input, int64(len(body)-1)); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("lying Content-Length error = %v, want ErrBodyTooLarge", err)
	}
	if got := AsError(ErrBodyTooLarge); got.Status != StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got.Status, StatusRequestEntityTooLarge)
	}

	ctx, _ = newTestContext(MethodPost, "/", body)
	ctx.Request.ContentLength = DefaultMaxJSONBodyBytes + 1
	err := ctx.BindJSON(&input)
	if !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("BindJSON error = %v, want ErrBodyTooLarge", err)
	}
	if got := AsError(err); got.Status != StatusRequestEntityTooLarge {
		t.Fatalf("BindJSON status = %d, want %d", got.Status, StatusRequestEntityTooLarge)
	}
}

func TestKernelBodyTooLarge(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Post("/users", func(c *Context) error {
		var input bindInput
		return c.DecodeJSONLimit(&input, 10)
	})

	recorder := perform(kernel, MethodPost, "/users", "01234567890")
	if recorder.Code != StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "0123456789") {
		t.Fatalf("body leaked request data: %q", recorder.Body.String())
	}
}

func TestDecodeJSONWithoutRequest(t *testing.T) {
	var ctx *Context
	if err := ctx.DecodeJSON(&bindInput{}); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context error = %v", err)
	}
	ctx = &Context{}
	if err := ctx.DecodeJSON(&bindInput{}); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("nil request error = %v", err)
	}
	ctx = &Context{Request: httptest.NewRequest(MethodPost, "/", nil)}
	ctx.Request.Body = nil
	if err := ctx.DecodeJSON(&bindInput{}); !errors.Is(err, ErrNilBody) {
		t.Fatalf("nil body error = %v", err)
	}

	var noContext *Context
	if err := noContext.BindJSON(&bindInput{}); !errors.Is(err, ErrNilContext) {
		t.Fatalf("BindJSON nil context error = %v", err)
	}
	if err := ctx.BindJSON(&bindInput{}); !errors.Is(err, ErrNilBody) {
		t.Fatalf("BindJSON nil body error = %v", err)
	}
}

func TestValidationErrorWithoutKernel(t *testing.T) {
	view := httptest.NewRecorder()
	ctx := NewContext(view, httptest.NewRequest(MethodGet, "/", nil))
	DefaultErrorHandler(ctx, validation.Errors{{Field: "name", Message: "is required"}})
	if view.Code != StatusUnprocessableEntity {
		t.Fatalf("status = %d", view.Code)
	}
	if !strings.Contains(view.Body.String(), `"fields":{"name":"is required"}`) {
		t.Errorf("body = %q", view.Body.String())
	}
}
