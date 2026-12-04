package main

import (
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestExampleEventStream(t *testing.T) {
	recorder := serve(http.MethodGet, "/stream", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type = %q", got)
	}
	if !recorder.Flushed {
		t.Fatal("event stream was not flushed")
	}

	want := "event: progress\ndata: {\"percent\":25}\n\n" +
		"event: progress\ndata: {\"percent\":50}\n\n" +
		"event: progress\ndata: {\"percent\":100}\n\n" +
		": done\n\n"
	if got := recorder.Body.String(); got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}
