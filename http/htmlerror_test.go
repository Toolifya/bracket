package http

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func htmlErrorResponse(t *testing.T, err error) *httptest.ResponseRecorder {
	t.Helper()
	context := NewContext(httptest.NewRecorder(), httptest.NewRequest(MethodGet, "/", nil))
	HTMLErrorHandler(context, err)
	return context.Writer.ResponseWriter.(*httptest.ResponseRecorder)
}

func TestHTMLErrorHandler(t *testing.T) {
	recorder := htmlErrorResponse(t, NotFound(""))
	if recorder.Code != StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content type = %q", got)
	}
	if !strings.Contains(recorder.Body.String(), "<h1>Not Found</h1>") {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestHTMLErrorHandlerDetailAndValidation(t *testing.T) {
	body := htmlErrorResponse(t, BadRequest("name is required")).Body.String()
	if !strings.Contains(body, "name is required") {
		t.Fatalf("body = %q", body)
	}

	err := &problemValidation{fields: map[string]string{"name": "<script>"}}
	body = htmlErrorResponse(t, err).Body.String()
	if !strings.Contains(body, "<li><strong>name</strong>") {
		t.Fatalf("body = %q", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") || strings.Contains(body, "<script>") {
		t.Fatalf("validation value was not escaped: %q", body)
	}
}

func TestHTMLErrorHandlerHidesInternal(t *testing.T) {
	recorder := htmlErrorResponse(t, errors.New("super secret"))
	if recorder.Code != StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "super secret") {
		t.Fatalf("internal error leaked: %q", recorder.Body.String())
	}
}

func TestHTMLErrorHandlerNilAndStarted(t *testing.T) {
	HTMLErrorHandler(nil, errors.New("ignored"))

	recorder := httptest.NewRecorder()
	context := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	context.Writer.WriteHeader(StatusNoContent)
	HTMLErrorHandler(context, NotFound(""))
	if recorder.Code != StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}
