package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestContextEventStream(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatalf("EventStream: %v", err)
	}
	if recorder.Code != StatusOK {
		t.Errorf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Errorf("content type = %q", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-cache, no-transform" {
		t.Errorf("cache control = %q", got)
	}
	if got := recorder.Header().Get("X-Accel-Buffering"); got != "no" {
		t.Errorf("proxy buffering = %q", got)
	}
	if !recorder.Flushed {
		t.Error("headers were not flushed")
	}

	if err := stream.Send("progress", map[string]int{"percent": 50}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	want := "event: progress\ndata: {\"percent\":50}\n\n"
	if got := recorder.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if got := ctx.Writer.Bytes(); got != len(want) {
		t.Errorf("bytes = %d, want %d", got, len(want))
	}
}

func TestEventStreamSendFormats(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatal(err)
	}

	if err := stream.Send("", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := stream.Send("", []byte("a\r\nb\rc")); err != nil {
		t.Fatal(err)
	}
	if err := stream.SendWithID("7", "update", struct {
		N int `json:"n"`
	}{N: 1}); err != nil {
		t.Fatal(err)
	}
	if err := stream.Send("", nil); err != nil {
		t.Fatal(err)
	}
	if err := stream.Send("raw", json.RawMessage(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}

	want := "data: hello\n\n" +
		"data: a\ndata: b\ndata: c\n\n" +
		"id: 7\nevent: update\ndata: {\"n\":1}\n\n" +
		"data: \n\n" +
		"event: raw\ndata: {\"ok\":true}\n\n"
	if got := recorder.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestEventStreamCommentAndRetry(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Comment("keep-alive"); err != nil {
		t.Fatal(err)
	}
	if err := stream.Comment("first\nsecond"); err != nil {
		t.Fatal(err)
	}
	if err := stream.Retry(3 * time.Second); err != nil {
		t.Fatal(err)
	}

	want := ": keep-alive\n\n: first\n: second\n\nretry: 3000\n\n"
	if got := recorder.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestEventStreamRejectsInvalidFields(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatal(err)
	}
	before := recorder.Body.String()

	cases := []struct {
		name string
		call func() error
	}{
		{"event newline", func() error { return stream.Send("bad\nevent", "x") }},
		{"event nul", func() error { return stream.Send("bad\x00event", "x") }},
		{"id newline", func() error { return stream.SendWithID("bad\rid", "event", "x") }},
		{"id nul", func() error { return stream.SendWithID("bad\x00id", "event", "x") }},
		{"negative retry", func() error { return stream.Retry(-time.Second) }},
	}
	for _, tc := range cases {
		if err := tc.call(); !errors.Is(err, ErrInvalidEvent) {
			t.Errorf("%s error = %v, want ErrInvalidEvent", tc.name, err)
		}
	}
	if got := recorder.Body.String(); got != before {
		t.Errorf("invalid events wrote body %q", got)
	}
}

func TestEventStreamMarshalErrorWritesNothing(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatal(err)
	}
	before := recorder.Body.String()
	if err := stream.Send("bad", make(chan int)); err == nil {
		t.Fatal("expected marshal error")
	}
	if got := recorder.Body.String(); got != before {
		t.Errorf("marshal error wrote body %q", got)
	}
}

func TestEventStreamResponseStarted(t *testing.T) {
	ctx, _ := newTestContext(MethodGet, "/events", "")
	if err := ctx.String(StatusOK, "already written"); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.EventStream(); !errors.Is(err, ErrResponseStarted) {
		t.Errorf("EventStream = %v, want ErrResponseStarted", err)
	}
}

func TestEventStreamNilReceiver(t *testing.T) {
	var ctx *Context
	if _, err := ctx.EventStream(); !errors.Is(err, ErrNilContext) {
		t.Errorf("EventStream = %v, want ErrNilContext", err)
	}
	ctx = &Context{}
	if _, err := ctx.EventStream(); !errors.Is(err, ErrNilContext) {
		t.Errorf("EventStream without writer = %v, want ErrNilContext", err)
	}

	var stream *EventStream
	if err := stream.Send("event", "data"); !errors.Is(err, ErrNilEventStream) {
		t.Errorf("Send = %v, want ErrNilEventStream", err)
	}
	if err := stream.Comment("comment"); !errors.Is(err, ErrNilEventStream) {
		t.Errorf("Comment = %v, want ErrNilEventStream", err)
	}
	if err := stream.Retry(time.Second); !errors.Is(err, ErrNilEventStream) {
		t.Errorf("Retry = %v, want ErrNilEventStream", err)
	}
}

func TestEventStreamConcurrentSend(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/events", "")
	stream, err := ctx.EventStream()
	if err != nil {
		t.Fatal(err)
	}

	const count = 64
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if err := stream.Send("number", fmt.Sprintf("%d", n)); err != nil {
				t.Errorf("Send(%d): %v", n, err)
			}
		}(i)
	}
	wg.Wait()

	body := recorder.Body.String()
	if got := strings.Count(body, "event: number\n"); got != count {
		t.Errorf("events = %d, want %d", got, count)
	}
	if got := strings.Count(body, "data: "); got != count {
		t.Errorf("data lines = %d, want %d", got, count)
	}
	for _, frame := range strings.Split(strings.TrimSuffix(body, "\n\n"), "\n\n") {
		if !strings.HasPrefix(frame, "event: number\ndata: ") {
			t.Fatalf("interleaved frame: %q", frame)
		}
	}
}
