package http

import (
	"net/http/httptest"
	"testing"
)

func TestContextTextDoesNotFormat(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	if err := ctx.Text(StatusOK, "100% user input"); err != nil {
		t.Fatalf("Text: %v", err)
	}
	if body := recorder.Body.String(); body != "100% user input" {
		t.Fatalf("body = %q", body)
	}
}
