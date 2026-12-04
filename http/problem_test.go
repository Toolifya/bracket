package http

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type problemValidation struct {
	fields map[string]string
}

func (e *problemValidation) Error() string { return "validation failed" }

func (e *problemValidation) Violations() map[string]string { return e.fields }

func problemResponse(t *testing.T, err error) *httptest.ResponseRecorder {
	t.Helper()
	context := NewContext(httptest.NewRecorder(), httptest.NewRequest(MethodGet, "/", nil))
	ProblemHandler(context, err)
	return context.Writer.ResponseWriter.(*httptest.ResponseRecorder)
}

func decodeProblem(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode problem: %v\n%s", err, recorder.Body.String())
	}
	return body
}

func TestProblemHandlerError(t *testing.T) {
	recorder := problemResponse(t, NotFound(""))
	if recorder.Code != StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != ProblemContentType {
		t.Fatalf("content type = %q", got)
	}
	body := decodeProblem(t, recorder)
	if body["type"] != "about:blank" || body["title"] != "Not Found" || body["status"] != float64(StatusNotFound) {
		t.Fatalf("body = %#v", body)
	}
	if _, exists := body["detail"]; exists {
		t.Fatalf("detail leaked: %#v", body)
	}
}

func TestProblemHandlerDetail(t *testing.T) {
	body := decodeProblem(t, problemResponse(t, BadRequest("name is required")))
	if body["detail"] != "name is required" {
		t.Fatalf("body = %#v", body)
	}
}

func TestProblemHandlerValidation(t *testing.T) {
	err := &problemValidation{fields: map[string]string{"name": "is required"}}
	recorder := problemResponse(t, err)
	if recorder.Code != StatusUnprocessableEntity {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decodeProblem(t, recorder)
	fields, ok := body["errors"].(map[string]any)
	if !ok || fields["name"] != "is required" {
		t.Fatalf("body = %#v", body)
	}
}

func TestProblemHandlerCustom(t *testing.T) {
	problem := NewProblem(StatusConflict, "Conflict", "already exists").
		WithExtension("code", "E1").
		WithError(errors.New("database detail"))
	recorder := problemResponse(t, problem)
	if recorder.Code != StatusConflict {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decodeProblem(t, recorder)
	if body["title"] != "Conflict" || body["detail"] != "already exists" || body["code"] != "E1" {
		t.Fatalf("body = %#v", body)
	}
	if strings.Contains(recorder.Body.String(), "database detail") {
		t.Fatalf("wrapped error leaked: %s", recorder.Body.String())
	}
}

func TestProblemHandlerUnknown(t *testing.T) {
	recorder := problemResponse(t, errors.New("super secret"))
	if recorder.Code != StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decodeProblem(t, recorder)
	if body["title"] != "Internal Server Error" {
		t.Fatalf("body = %#v", body)
	}
	if strings.Contains(recorder.Body.String(), "super secret") {
		t.Fatalf("unknown error leaked: %s", recorder.Body.String())
	}
}

func TestProblemAsError(t *testing.T) {
	converted := AsError(NewProblem(418, "Teapot", "short and stout"))
	if converted.Status != 418 || converted.Message != "Teapot" {
		t.Fatalf("converted = %#v", converted)
	}
	if converted := AsError(NewProblem(200, "ok", "")); converted.Status != StatusInternalServerError {
		t.Fatalf("invalid status = %d", converted.Status)
	}
}

func TestProblemExtensionsAndCopy(t *testing.T) {
	base := NewProblem(StatusBadRequest, "Bad Request", "bad")
	withExtension := base.WithExtension("code", "E1")
	if len(base.Extensions) != 0 || withExtension.Extensions["code"] != "E1" {
		t.Fatalf("base = %#v, extended = %#v", base.Extensions, withExtension.Extensions)
	}
	withError := base.WithError(errors.New("wrapped"))
	if base.Err != nil || !errors.Is(withError, withError.Err) {
		t.Fatalf("base.Err = %v, withError.Err = %v", base.Err, withError.Err)
	}
	data, err := json.Marshal(withExtension)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"code":"E1"`) {
		t.Fatalf("json = %s", data)
	}
}

func TestProblemHandlerNilAndStarted(t *testing.T) {
	ProblemHandler(nil, errors.New("ignored"))

	recorder := httptest.NewRecorder()
	context := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	context.Writer.WriteHeader(StatusNoContent)
	ProblemHandler(context, NotFound(""))
	if recorder.Code != StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestProblemHandlerKernel(t *testing.T) {
	router := NewRouter()
	router.Get("/", func(c *Context) error {
		return NewProblem(StatusForbidden, "Forbidden", "no access")
	})
	kernel := NewKernel(router)
	kernel.SetErrorHandler(ProblemHandler)

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(MethodGet, "/", nil))
	if recorder.Code != StatusForbidden {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := decodeProblem(t, recorder)
	if body["title"] != "Forbidden" || body["detail"] != "no access" {
		t.Fatalf("body = %#v", body)
	}
}
