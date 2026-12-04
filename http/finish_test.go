package http

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContextOnFinish(t *testing.T) {
	kernel := NewKernel(NewRouter())
	var order []string
	kernel.Router().Get("/", func(c *Context) error {
		c.OnFinish(func() error { order = append(order, "first"); return nil })
		c.OnFinish(func() error { order = append(order, "second"); return nil })
		return c.String(StatusOK, "ok")
	})

	kernel.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(MethodGet, "/", nil))
	if strings.Join(order, ",") != "second,first" {
		t.Fatalf("finalizer order = %v", order)
	}
}

func TestContextOnFinishAfterPanic(t *testing.T) {
	kernel := newTestKernel()
	finished := false
	kernel.Router().Get("/panic", func(c *Context) error {
		c.OnFinish(func() error { finished = true; return nil })
		panic("boom")
	})

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(MethodGet, "/panic", nil))
	if recorder.Code != StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !finished {
		t.Fatal("finalizer did not run after a panic")
	}
}

func TestContextOnFinishNil(t *testing.T) {
	var ctx *Context
	ctx.OnFinish(nil)
	ctx.OnFinish(func() error { return nil })
}
