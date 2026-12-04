package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// EventStream writes Server-Sent Events (SSE) to a response.
//
// The zero value is not usable; create one with Context.EventStream. A stream
// is safe for concurrent use, so multiple goroutines can publish events to the
// same client.
type EventStream struct {
	mu     sync.Mutex
	writer *ResponseWriter
}

// EventStream starts an SSE response. It sets the event-stream headers, writes
// the status line and flushes so the client can start reading immediately.
// Call it before writing any other part of the response.
func (c *Context) EventStream() (*EventStream, error) {
	if c == nil || c.Writer == nil || c.Writer.ResponseWriter == nil {
		return nil, ErrNilContext
	}
	if c.Writer.Wrote() {
		return nil, ErrResponseStarted
	}

	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache, no-transform")
	header.Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(StatusOK)
	c.Writer.Flush()
	return &EventStream{writer: c.Writer}, nil
}

// Send writes one event. data is written as-is when it is a string, []byte or
// json.RawMessage; any other value is JSON-encoded. Multiline values become
// multiple data lines. Send flushes after the event.
func (s *EventStream) Send(event string, data any) error {
	return s.SendWithID("", event, data)
}

// SendWithID writes one event with an id. An empty id omits the id field.
func (s *EventStream) SendWithID(id, event string, data any) error {
	if s == nil || s.writer == nil {
		return ErrNilEventStream
	}
	if !validSSEField(event) {
		return fmt.Errorf("%w: event name contains a newline or NUL", ErrInvalidEvent)
	}
	if !validSSEField(id) {
		return fmt.Errorf("%w: id contains a newline or NUL", ErrInvalidEvent)
	}

	text, err := eventData(data)
	if err != nil {
		return err
	}

	var frame bytes.Buffer
	if id != "" {
		fmt.Fprintf(&frame, "id: %s\n", id)
	}
	if event != "" {
		fmt.Fprintf(&frame, "event: %s\n", event)
	}
	for _, line := range eventLines(text) {
		fmt.Fprintf(&frame, "data: %s\n", line)
	}
	frame.WriteByte('\n')

	return s.writeFrame(frame.Bytes())
}

// Comment writes a comment. Comments are ignored by clients and are useful as
// keep-alive messages. Multiline text becomes multiple comment lines.
func (s *EventStream) Comment(text string) error {
	if s == nil || s.writer == nil {
		return ErrNilEventStream
	}

	var frame bytes.Buffer
	for _, line := range eventLines(text) {
		fmt.Fprintf(&frame, ": %s\n", line)
	}
	frame.WriteByte('\n')

	return s.writeFrame(frame.Bytes())
}

// Retry tells the client how long to wait before reconnecting. A negative
// delay is invalid; sub-millisecond values round down to zero.
func (s *EventStream) Retry(delay time.Duration) error {
	if s == nil || s.writer == nil {
		return ErrNilEventStream
	}
	if delay < 0 {
		return fmt.Errorf("%w: retry delay is negative", ErrInvalidEvent)
	}

	return s.writeFrame([]byte(fmt.Sprintf("retry: %d\n\n", delay.Milliseconds())))
}

func (s *EventStream) writeFrame(frame []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.writer.Write(frame); err != nil {
		return err
	}
	s.writer.Flush()
	return nil
}

func eventData(data any) (string, error) {
	switch value := data.(type) {
	case nil:
		return "", nil
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	case json.RawMessage:
		return string(value), nil
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}
}

func eventLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func validSSEField(value string) bool {
	return !strings.ContainsAny(value, "\r\n\x00")
}
