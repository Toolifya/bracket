package http

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestContextBindQuery(t *testing.T) {
	ctx, _ := newTestContext(MethodGet, "/search?name=ada&tags=go&tags=web", "")
	var input formBindInput
	if err := ctx.BindQuery(&input); err != nil {
		t.Fatalf("BindQuery: %v", err)
	}
	if input.Name != "ada" {
		t.Fatalf("name = %q", input.Name)
	}
	if len(input.Tags) != 2 || input.Tags[0] != "go" || input.Tags[1] != "web" {
		t.Fatalf("tags = %v", input.Tags)
	}
	if len(input.Seen) != 2 {
		t.Fatalf("seen = %v", input.Seen)
	}
}

func TestContextBindQueryIgnoresBody(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/search?name=query", "name=body")
	ctx.Request.Header.Set("Content-Type", formContentType)
	var input formBindInput
	if err := ctx.BindQuery(&input); err != nil {
		t.Fatalf("BindQuery: %v", err)
	}
	if input.Name != "query" {
		t.Fatalf("name = %q, want query value", input.Name)
	}
}

func TestContextBindQueryValidation(t *testing.T) {
	sentinel := errors.New("invalid query")
	ctx, _ := newTestContext(MethodGet, "/search?name=ada", "")
	input := formBindInput{ValidateErr: sentinel}
	if err := ctx.BindQuery(&input); !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want sentinel", err)
	}
}

func TestContextBindQueryErrors(t *testing.T) {
	var nilContext *Context
	if err := nilContext.BindQuery(&formBindInput{}); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context = %v", err)
	}

	missing := NewContext(httptest.NewRecorder(), nil)
	if err := missing.BindQuery(&formBindInput{}); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("nil request = %v", err)
	}

	ctx, _ := newTestContext(MethodGet, "/", "")
	if err := ctx.BindQuery(&bindInput{}); !errors.Is(err, ErrNoFormBinder) {
		t.Fatalf("missing binder = %v", err)
	}
}
