package scheduler

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewValidatesTasks(t *testing.T) {
	ok := func(context.Context) error { return nil }
	tests := []struct {
		name    string
		tasks   []Task
		wantErr string
	}{
		{
			name:    "empty name",
			tasks:   []Task{{Cron: "* * * * *", Run: ok}},
			wantErr: "name is empty",
		},
		{
			name:    "invalid name",
			tasks:   []Task{{Name: "bad name", Cron: "* * * * *", Run: ok}},
			wantErr: "may only contain",
		},
		{
			name:    "nil handler",
			tasks:   []Task{{Name: "cleanup", Cron: "* * * * *"}},
			wantErr: "no handler",
		},
		{
			name:    "invalid cron",
			tasks:   []Task{{Name: "cleanup", Cron: "0 0 * *", Run: ok}},
			wantErr: "invalid cron expression",
		},
		{
			name: "duplicate",
			tasks: []Task{
				{Name: "cleanup", Cron: "* * * * *", Run: ok},
				{Name: "cleanup", Cron: "* * * * *", Run: ok},
			},
			wantErr: "duplicate task name",
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := New(testCase.tasks...); err == nil {
				t.Fatal("New succeeded, want error")
			} else if !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, testCase.wantErr)
			}
		})
	}
}

func TestDueAndRunOnce(t *testing.T) {
	var ran []string
	boom := errors.New("boom")
	scheduler, err := New(
		Task{Name: "first", Cron: "* * * * *", Run: func(context.Context) error {
			ran = append(ran, "first")
			return nil
		}},
		Task{Name: "second", Cron: "* * * * *", Run: func(context.Context) error {
			ran = append(ran, "second")
			return boom
		}},
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	due := scheduler.Due(now)
	if len(due) != 2 || due[0].Name != "first" || due[1].Name != "second" {
		t.Fatalf("Due = %#v", due)
	}

	failures := scheduler.RunOnce(context.Background(), now)
	if len(failures) != 1 || !errors.Is(failures[0], boom) {
		t.Fatalf("failures = %#v", failures)
	}
	if len(ran) != 2 || ran[0] != "first" || ran[1] != "second" {
		t.Fatalf("ran = %#v", ran)
	}
}

func TestRunOnceRecoversPanic(t *testing.T) {
	ran := false
	scheduler, err := New(
		Task{Name: "panic", Cron: "* * * * *", Run: func(context.Context) error {
			panic("boom")
		}},
		Task{Name: "after", Cron: "* * * * *", Run: func(context.Context) error {
			ran = true
			return nil
		}},
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	failures := scheduler.RunOnce(context.Background(), time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))
	if len(failures) != 1 {
		t.Fatalf("failures = %#v", failures)
	}
	if !strings.Contains(failures[0].Error(), "scheduler: task panic panicked: boom") {
		t.Fatalf("error = %q", failures[0])
	}
	if !ran {
		t.Fatal("task after panic did not run")
	}
}

func TestRunOnceCancelledContext(t *testing.T) {
	scheduler, err := New(Task{Name: "cleanup", Cron: "* * * * *", Run: func(context.Context) error { return nil }})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	failures := scheduler.RunOnce(ctx, time.Now())
	if len(failures) != 1 || !errors.Is(failures[0], context.Canceled) {
		t.Fatalf("failures = %#v", failures)
	}
}

func TestRunOnceStopsWhenContextCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ran := false
	scheduler, err := New(
		Task{Name: "first", Cron: "* * * * *", Run: func(context.Context) error {
			cancel()
			return nil
		}},
		Task{Name: "second", Cron: "* * * * *", Run: func(context.Context) error {
			ran = true
			return nil
		}},
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	failures := scheduler.RunOnce(ctx, time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))
	if len(failures) != 1 || !errors.Is(failures[0], context.Canceled) {
		t.Fatalf("failures = %#v", failures)
	}
	if ran {
		t.Fatal("second task ran after cancellation")
	}
}

func TestNilScheduler(t *testing.T) {
	var scheduler *Scheduler
	if due := scheduler.Due(time.Now()); due != nil {
		t.Fatalf("Due = %#v", due)
	}
	if failures := scheduler.RunOnce(context.Background(), time.Now()); len(failures) != 1 || !errors.Is(failures[0], ErrNilScheduler) {
		t.Fatalf("RunOnce = %#v", failures)
	}
	if err := scheduler.Run(context.Background()); !errors.Is(err, ErrNilScheduler) {
		t.Fatalf("Run = %v", err)
	}
	if scheduler.WithErrorHandler(func(Task, error) {}) != nil {
		t.Fatal("WithErrorHandler on nil did not return nil")
	}
}

func TestRunStopsOnContextCancellation(t *testing.T) {
	scheduler, err := New(Task{Name: "cleanup", Cron: "* * * * *", Run: func(context.Context) error { return nil }})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := scheduler.Run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run = %v, want deadline exceeded", err)
	}
}

func TestErrorHandler(t *testing.T) {
	boom := errors.New("boom")
	scheduler, err := New(Task{Name: "cleanup", Cron: "* * * * *", Run: func(context.Context) error { return nil }})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var gotTask Task
	var gotErr error
	scheduler.WithErrorHandler(func(task Task, err error) {
		gotTask = task
		gotErr = err
	})
	scheduler.report(scheduler.entries[0].task, boom)
	if gotTask.Name != "cleanup" || !errors.Is(gotErr, boom) {
		t.Fatalf("report task = %#v, err = %v", gotTask, gotErr)
	}
}
