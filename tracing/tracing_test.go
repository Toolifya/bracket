package tracing

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

const validTraceparent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

func TestParse(t *testing.T) {
	span, ok := Parse(validTraceparent)
	if !ok {
		t.Fatal("valid traceparent was rejected")
	}
	if span.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || span.SpanID != "00f067aa0ba902b7" || !span.Sampled {
		t.Fatalf("span = %+v", span)
	}
	if got := span.Header(); got != validTraceparent {
		t.Errorf("Header() = %q", got)
	}

	unsampled, ok := Parse("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00")
	if !ok || unsampled.Sampled {
		t.Errorf("flags 00 = %+v, %v", unsampled, ok)
	}

	upper, ok := Parse("00-4BF92F3577B34DA6A3CE929D0E0E4736-00F067AA0BA902B7-01")
	if !ok || upper.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Errorf("uppercase = %+v, %v", upper, ok)
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	cases := []string{
		"",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7",
		"01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"00-4bf92f3577b34da6a3ce929d0e0e473-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b-01",
		"00-zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-zz",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra",
	}
	for _, value := range cases {
		if _, ok := Parse(value); ok {
			t.Errorf("Parse(%q) = true", value)
		}
	}
}

func TestNewAndNewSpan(t *testing.T) {
	first, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if !first.IsValid() || first.Header() == "" {
		t.Fatalf("first = %+v", first)
	}

	second, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if first.TraceID == second.TraceID {
		t.Fatal("New reused a trace id")
	}

	child, err := NewSpan(first)
	if err != nil {
		t.Fatalf("NewSpan: %v", err)
	}
	if child.TraceID != first.TraceID || child.SpanID == first.SpanID || child.Sampled != first.Sampled {
		t.Fatalf("child = %+v, parent = %+v", child, first)
	}

	if _, err := NewSpan(SpanContext{}); err == nil {
		t.Fatal("NewSpan accepted an invalid parent")
	}
}

func TestContext(t *testing.T) {
	span, err := New()
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithContext(context.Background(), span)
	got, ok := FromContext(ctx)
	if !ok || got != span {
		t.Fatalf("FromContext = %+v, %v", got, ok)
	}
	if _, ok := FromContext(context.Background()); ok {
		t.Fatal("empty context returned a span")
	}
	ctx = WithContext(nil, span)
	if _, ok := FromContext(ctx); !ok {
		t.Fatal("WithContext(nil) lost the span")
	}
}

func traceRouter(t *testing.T, seen *SpanContext) *http.Router {
	t.Helper()
	router := http.NewRouter()
	router.Get("/trace", func(c *http.Context) error {
		span, ok := FromContext(c.Request.Context())
		if !ok {
			return http.Internal("missing span")
		}
		*seen = span
		return c.String(http.StatusOK, "ok")
	})
	return router
}

func TestMiddlewareStartsTrace(t *testing.T) {
	var seen SpanContext
	kernel := http.NewKernel(traceRouter(t, &seen))
	kernel.Use(Middleware())

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/trace", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !seen.IsValid() {
		t.Fatalf("span = %+v", seen)
	}
	if got := recorder.Header().Get(DefaultResponseHeader); got != seen.TraceID {
		t.Errorf("trace header = %q, want %q", got, seen.TraceID)
	}
}

func TestMiddlewareContinuesTrace(t *testing.T) {
	parent, ok := Parse(validTraceparent)
	if !ok {
		t.Fatal("fixture rejected")
	}
	parent.Sampled = false

	var seen SpanContext
	kernel := http.NewKernel(traceRouter(t, &seen))
	kernel.Use(Middleware())

	request := httptest.NewRequest(http.MethodGet, "/trace", nil)
	request.Header.Set(TraceparentHeader, parent.Header())
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if seen.TraceID != parent.TraceID {
		t.Errorf("trace id = %q, want %q", seen.TraceID, parent.TraceID)
	}
	if seen.SpanID == parent.SpanID {
		t.Error("middleware reused the parent span id")
	}
	if seen.Sampled {
		t.Error("sampling decision was not inherited")
	}
}

func TestMiddlewareInvalidHeaderStartsNewTrace(t *testing.T) {
	var seen SpanContext
	kernel := http.NewKernel(traceRouter(t, &seen))
	kernel.Use(Middleware())

	request := httptest.NewRequest(http.MethodGet, "/trace", nil)
	request.Header.Set(TraceparentHeader, "garbage")
	kernel.ServeHTTP(httptest.NewRecorder(), request)

	if !seen.IsValid() {
		t.Fatalf("span = %+v", seen)
	}
	if seen.TraceID == "garbage" {
		t.Error("invalid header was adopted")
	}
}

func TestMiddlewareDisablesResponseHeader(t *testing.T) {
	empty := ""
	var seen SpanContext
	kernel := http.NewKernel(traceRouter(t, &seen))
	kernel.Use(MiddlewareWith(Config{ResponseHeader: &empty}))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/trace", nil))
	if got := recorder.Header().Get(DefaultResponseHeader); got != "" {
		t.Errorf("trace header = %q, want empty", got)
	}
}

func TestMiddlewareNilContext(t *testing.T) {
	err := Middleware()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestHeaderInvalidSpan(t *testing.T) {
	if got := (SpanContext{}).Header(); got != "" {
		t.Errorf("Header() = %q, want empty", got)
	}
	if strings.TrimSpace((SpanContext{TraceID: "x"}).Header()) != "" {
		t.Error("invalid span formatted")
	}
}
