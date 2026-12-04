package queue

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Toolifya/bracket/scheduler"
)

func TestNewCronValidation(t *testing.T) {
	if _, err := NewCron("", "* * * * *", nil); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("empty name = %v", err)
	}
	if _, err := NewCron("bad name", "* * * * *", nil); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("invalid name = %v", err)
	}
	if _, err := NewCron("cleanup", "not a cron", nil); err == nil {
		t.Fatal("invalid expression was accepted")
	}
}

func TestCronPushIfDue(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)

	payload := []byte("payload")
	cron, err := NewCron("cleanup", "*/5 * * * *", payload)
	if err != nil {
		t.Fatal(err)
	}
	payload[0] = 'X' // NewCron must copy the payload

	due := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	pushed, err := cron.PushIfDue(ctx, queue, due)
	if err != nil || !pushed {
		t.Fatalf("due = %v, %v", pushed, err)
	}
	if size, _ := queue.Size(ctx); size != 1 {
		t.Fatalf("size = %d", size)
	}
	job, err := queue.Reserve(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(job.Payload) != "payload" {
		t.Fatalf("payload = %q", job.Payload)
	}

	notDue := time.Date(2024, 1, 1, 0, 1, 0, 0, time.UTC)
	pushed, err = cron.PushIfDue(ctx, queue, notDue)
	if err != nil || pushed {
		t.Fatalf("not due = %v, %v", pushed, err)
	}
}

func TestCronTask(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	cron, err := NewCron("heartbeat", "0 * * * *", []byte("tick"))
	if err != nil {
		t.Fatal(err)
	}

	scheduled, err := scheduler.New(cron.Task(queue))
	if err != nil {
		t.Fatalf("scheduler.New: %v", err)
	}
	failures := scheduled.RunOnce(ctx, time.Date(2024, 1, 1, 3, 0, 0, 0, time.UTC))
	if len(failures) != 0 {
		t.Fatalf("failures = %v", failures)
	}
	if size, _ := queue.Size(ctx); size != 1 {
		t.Fatalf("size = %d", size)
	}
}

func TestCronValidation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cron, err := NewCron("cleanup", "* * * * *", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cron.PushIfDue(ctx, nil, time.Now()); !errors.Is(err, ErrNilQueue) {
		t.Fatalf("nil queue = %v", err)
	}
	queue, _ := newTestFile(t)
	if _, err := cron.PushIfDue(ctx, queue, time.Now()); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled = %v", err)
	}
	var missing *Cron
	if _, err := missing.PushIfDue(context.Background(), queue, time.Now()); !errors.Is(err, ErrNilQueue) {
		t.Fatalf("nil cron = %v", err)
	}
	task := missing.Task(nil)
	if err := task.Run(context.Background()); !errors.Is(err, ErrNilQueue) {
		t.Fatalf("nil task = %v", err)
	}
}
