package middleware

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFTraceRequiresToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	request := httptest.NewRequest(stdhttp.MethodTrace, "/change", nil)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != stdhttp.StatusForbidden {
		t.Fatalf("TRACE status = %d, want %d", recorder.Code, stdhttp.StatusForbidden)
	}
}
