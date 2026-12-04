package http

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestContext(method, target, body string) (*Context, *httptest.ResponseRecorder) {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	return NewContext(recorder, request), recorder
}

func TestContextJSON(t *testing.T) {
	ctx, recorder := newTestContext("GET", "/", "")
	if err := ctx.JSON(StatusCreated, map[string]string{"ok": "yes"}); err != nil {
		t.Fatalf("JSON error: %v", err)
	}
	if recorder.Code != StatusCreated {
		t.Errorf("status = %d, want %d", recorder.Code, StatusCreated)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("content type = %q", got)
	}
	if strings.TrimSpace(recorder.Body.String()) != `{"ok":"yes"}` {
		t.Errorf("body = %q", recorder.Body.String())
	}
	if ctx.Writer.Status() != StatusCreated || !ctx.Writer.Wrote() {
		t.Errorf("writer status = %d, wrote = %v", ctx.Writer.Status(), ctx.Writer.Wrote())
	}
}

func TestContextJSONMarshalError(t *testing.T) {
	ctx, _ := newTestContext("GET", "/", "")
	if err := ctx.JSON(StatusOK, make(chan int)); err == nil {
		t.Fatal("expected marshal error")
	}
	if ctx.Writer.Wrote() {
		t.Fatal("writer should not be written on marshal error")
	}
}

func TestContextStringHTMLNoContentRedirect(t *testing.T) {
	ctx, recorder := newTestContext("GET", "/", "")
	if err := ctx.String(StatusOK, "hello %s", "go"); err != nil {
		t.Fatal(err)
	}
	if recorder.Body.String() != "hello go" {
		t.Errorf("body = %q", recorder.Body.String())
	}

	ctx, recorder = newTestContext("GET", "/", "")
	if err := ctx.HTML(StatusOK, "<h1>hi</h1>"); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("content type = %q", got)
	}
	if recorder.Body.String() != "<h1>hi</h1>" {
		t.Errorf("body = %q", recorder.Body.String())
	}

	ctx, recorder = newTestContext("GET", "/", "")
	if err := ctx.NoContent(StatusNoContent); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != StatusNoContent || recorder.Body.Len() != 0 {
		t.Errorf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}

	ctx, recorder = newTestContext("GET", "/", "")
	if err := ctx.Redirect(StatusFound, "/login"); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != StatusFound {
		t.Errorf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Location"); got != "/login" {
		t.Errorf("location = %q", got)
	}
}

func TestContextDecodeJSON(t *testing.T) {
	ctx, _ := newTestContext("POST", "/", `{"name":"ada"}`)
	var input struct {
		Name string `json:"name"`
	}
	if err := ctx.DecodeJSON(&input); err != nil {
		t.Fatalf("DecodeJSON error: %v", err)
	}
	if input.Name != "ada" {
		t.Errorf("name = %q", input.Name)
	}

	ctx, _ = newTestContext("POST", "/", `{"name":"ada"} {"name":"grace"}`)
	if err := ctx.DecodeJSON(&input); err == nil {
		t.Fatal("expected error for multiple JSON values")
	}

	ctx, _ = newTestContext("POST", "/", `{`)
	if err := ctx.DecodeJSON(&input); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestResponseWriter(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := NewResponseWriter(recorder)
	if writer.Status() != StatusOK || writer.Wrote() {
		t.Fatalf("initial status = %d, wrote = %v", writer.Status(), writer.Wrote())
	}
	if _, err := writer.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	writer.WriteHeader(StatusNotFound)
	writer.WriteHeader(StatusInternalServerError)
	if writer.Status() != StatusOK {
		t.Errorf("status = %d, want 200 after first implicit header", writer.Status())
	}
	if writer.Bytes() != 3 {
		t.Errorf("bytes = %d, want 3", writer.Bytes())
	}
	if recorder.Code != StatusOK {
		t.Errorf("recorder status = %d", recorder.Code)
	}
}

func TestErrorAsError(t *testing.T) {
	base := BadRequest("bad input")
	if got := AsError(base); got.Status != StatusBadRequest || got.Message != "bad input" {
		t.Fatalf("AsError = %+v", got)
	}

	cause := errors.New("database exploded")
	wrapped := Internal("").With(cause)
	if !errors.Is(wrapped, cause) {
		t.Fatal("wrapped error should preserve cause")
	}

	ctx, recorder := newTestContext("GET", "/", "")
	DefaultErrorHandler(ctx, wrapped)
	if strings.Contains(recorder.Body.String(), "database exploded") {
		t.Fatal("default body must not leak internal error details")
	}
	var body struct {
		Error struct {
			Status  int    `json:"status"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON error body: %v", err)
	}
	if body.Error.Status != StatusInternalServerError {
		t.Errorf("status = %d", body.Error.Status)
	}
	if body.Error.Message != "Internal Server Error" {
		t.Errorf("message = %q", body.Error.Message)
	}

	unknown := AsError(cause)
	if unknown.Status != StatusInternalServerError {
		t.Errorf("status = %d", unknown.Status)
	}
	if unknown.Message != "Internal Server Error" {
		t.Errorf("message = %q", unknown.Message)
	}
}
