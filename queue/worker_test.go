package queue

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerDrainsJobs(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	for index := 0; index < 3; index++ {
		if _, err := queue.Push(ctx, "task.run", []byte{byte(index)}, 0); err != nil {
			t.Fatal(err)
		}
	}
	var payloads [][]byte
	worker := &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"task.run": func(ctx context.Context, payload []byte) error {
				payloads = append(payloads, payload)
				return nil
			},
		},
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if len(payloads) != 3 {
		t.Fatalf("handled %d jobs", len(payloads))
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
}

func TestWorkerRetriesThenSucceeds(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	if _, err := queue.Push(ctx, "mail.send", []byte("hello"), 0); err != nil {
		t.Fatal(err)
	}
	var (
		calls    int
		failures []int
	)
	worker := &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"mail.send": func(ctx context.Context, payload []byte) error {
				calls++
				if calls == 1 {
					return errors.New("temporary")
				}
				return nil
			},
		},
		OnError: func(ctx context.Context, job *Job, err error) {
			failures = append(failures, job.Attempts)
		},
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	if len(failures) != 1 || failures[0] != 1 {
		t.Fatalf("failures = %v", failures)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
}

func TestWorkerStopsAfterMaxAttempts(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	if _, err := queue.Push(ctx, "mail.send", nil, 0); err != nil {
		t.Fatal(err)
	}
	var attempts []int
	worker := &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"mail.send": func(context.Context, []byte) error { return errors.New("permanent") },
		},
		MaxAttempts: 2,
		OnError: func(ctx context.Context, job *Job, err error) {
			attempts = append(attempts, job.Attempts)
		},
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if len(attempts) != 2 || attempts[0] != 1 || attempts[1] != 2 {
		t.Fatalf("attempts = %v", attempts)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
}

func TestWorkerUnknownAndPanic(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	if _, err := queue.Push(ctx, "missing", nil, 0); err != nil {
		t.Fatal(err)
	}
	var reported error
	worker := &Worker{
		Queue:    queue,
		Handlers: map[string]Handler{},
		OnError: func(ctx context.Context, job *Job, err error) {
			reported = err
		},
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work unknown: %v", err)
	}
	var unknown *UnknownJobError
	if !errors.As(reported, &unknown) || unknown.Name != "missing" {
		t.Fatalf("reported = %v", reported)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}

	if _, err := queue.Push(ctx, "panic", nil, 0); err != nil {
		t.Fatal(err)
	}
	worker = &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"panic": func(context.Context, []byte) error { panic("boom") },
		},
		MaxAttempts: 1,
		OnError:     func(ctx context.Context, job *Job, err error) { reported = err },
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work panic: %v", err)
	}
	var panicErr *PanicError
	if !errors.As(reported, &panicErr) || panicErr.Value != "boom" {
		t.Fatalf("reported = %v", reported)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
}

func TestWorkerRetryDelay(t *testing.T) {
	ctx := context.Background()
	queue, now := newTestFile(t)
	if _, err := queue.Push(ctx, "task.run", nil, 0); err != nil {
		t.Fatal(err)
	}
	handler := func(context.Context, []byte) error { return errors.New("later") }
	worker := &Worker{
		Queue:       queue,
		Handlers:    map[string]Handler{"task.run": handler},
		MaxAttempts: 2,
		RetryDelay:  time.Hour,
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 1 {
		t.Fatalf("Size = %d, %v", size, err)
	}
	*now = now.Add(time.Hour)
	worker.Handlers["task.run"] = func(context.Context, []byte) error { return nil }
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work after delay: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
}

func TestWorkerValidation(t *testing.T) {
	var nilWorker *Worker
	if err := nilWorker.Work(context.Background()); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil worker = %v", err)
	}
	worker := &Worker{}
	if err := worker.Work(context.Background()); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil queue = %v", err)
	}
	queue, _ := newTestFile(t)
	worker.Queue = queue
	if err := worker.Work(nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.Work(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled context = %v", err)
	}
}

func TestWorkerRetryDelayComputation(t *testing.T) {
	worker := &Worker{RetryDelay: time.Second, MaxRetryDelay: 5 * time.Second}
	for attempt, want := range map[int]time.Duration{
		1:  time.Second,
		2:  2 * time.Second,
		3:  4 * time.Second,
		4:  5 * time.Second,
		10: 5 * time.Second,
	} {
		if got := worker.retryDelay(attempt); got != want {
			t.Errorf("attempt %d = %v, want %v", attempt, got, want)
		}
	}

	custom := &Worker{
		RetryDelay: time.Second,
		Backoff:    func(attempt int, base time.Duration) time.Duration { return base * time.Duration(attempt) },
	}
	if got := custom.retryDelay(3); got != 3*time.Second {
		t.Errorf("custom backoff = %v", got)
	}

	zero := &Worker{}
	if got := zero.retryDelay(5); got != 0 {
		t.Errorf("zero base = %v", got)
	}
}

func TestWorkerExponentialBackoff(t *testing.T) {
	ctx := context.Background()
	queue, now := newTestFile(t)
	if _, err := queue.Push(ctx, "task.run", nil, 0); err != nil {
		t.Fatal(err)
	}
	worker := &Worker{
		Queue:       queue,
		Handlers:    map[string]Handler{"task.run": func(context.Context, []byte) error { return errors.New("again") }},
		MaxAttempts: 4,
		RetryDelay:  time.Minute,
	}

	if err := worker.Work(ctx); err != nil {
		t.Fatalf("attempt 1: %v", err)
	}
	*now = now.Add(59 * time.Second)
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("before due: %v", err)
	}
	if size, _ := queue.Size(ctx); size != 1 {
		t.Fatalf("size before due = %d", size)
	}

	*now = now.Add(time.Second)
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("attempt 2: %v", err)
	}
	*now = now.Add(119 * time.Second)
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("before doubled due: %v", err)
	}
	if size, _ := queue.Size(ctx); size != 1 {
		t.Fatalf("size before doubled due = %d", size)
	}

	*now = now.Add(time.Second)
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("attempt 3: %v", err)
	}
	*now = now.Add(4 * time.Minute)
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("attempt 4: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("final size = %d, %v", size, err)
	}
}

func TestWorkerDeadLetter(t *testing.T) {
	ctx := context.Background()
	main, _ := newTestFile(t)
	dead, _ := newTestFile(t)
	if _, err := main.Push(ctx, "mail.send", []byte("payload"), 0); err != nil {
		t.Fatal(err)
	}

	var reported *Job
	worker := &Worker{
		Queue:           main,
		Handlers:        map[string]Handler{"mail.send": func(context.Context, []byte) error { return errors.New("permanent") }},
		MaxAttempts:     1,
		DeadLetterQueue: dead,
		DeadLetterName:  "mail.dead",
		OnDeadLetter:    func(ctx context.Context, job *Job, err error) { reported = job },
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if size, _ := main.Size(ctx); size != 0 {
		t.Fatalf("main size = %d", size)
	}
	if size, _ := dead.Size(ctx); size != 1 {
		t.Fatalf("dead size = %d", size)
	}
	if reported == nil || reported.Name != "mail.send" {
		t.Fatalf("reported = %+v", reported)
	}

	job, err := dead.Reserve(ctx)
	if err != nil {
		t.Fatalf("reserve dead: %v", err)
	}
	if job.Name != "mail.dead" || string(job.Payload) != "payload" {
		t.Fatalf("dead job = %+v", job)
	}
}

func TestWorkerDeadLetterDefaultName(t *testing.T) {
	ctx := context.Background()
	main, _ := newTestFile(t)
	dead, _ := newTestFile(t)
	if _, err := main.Push(ctx, "unknown", nil, 0); err != nil {
		t.Fatal(err)
	}
	worker := &Worker{Queue: main, Handlers: map[string]Handler{}, DeadLetterQueue: dead}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	job, err := dead.Reserve(ctx)
	if err != nil {
		t.Fatalf("reserve dead: %v", err)
	}
	if job.Name != "unknown" {
		t.Fatalf("dead name = %q, want original", job.Name)
	}
}

func TestWorkerConcurrency(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	for index := 0; index < 20; index++ {
		if _, err := queue.Push(ctx, "task.run", nil, 0); err != nil {
			t.Fatal(err)
		}
	}

	var active, peak, handled atomic.Int64
	worker := &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"task.run": func(context.Context, []byte) error {
				current := active.Add(1)
				for {
					previous := peak.Load()
					if current <= previous || peak.CompareAndSwap(previous, current) {
						break
					}
				}
				time.Sleep(5 * time.Millisecond)
				active.Add(-1)
				handled.Add(1)
				return nil
			},
		},
		Concurrency: 4,
	}
	if err := worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if handled.Load() != 20 {
		t.Fatalf("handled = %d, want 20", handled.Load())
	}
	if peak.Load() < 2 {
		t.Fatalf("peak concurrency = %d, want >= 2", peak.Load())
	}
	if size, _ := queue.Size(ctx); size != 0 {
		t.Fatalf("size = %d", size)
	}
}

func TestWorkerConcurrencyCancelledContext(t *testing.T) {
	queue, _ := newTestFile(t)
	worker := &Worker{Queue: queue, Handlers: map[string]Handler{}, Concurrency: 4}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.Work(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled = %v", err)
	}
}

func TestWorkerRunProcessesUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	queue, _ := newTestFile(t)
	if _, err := queue.Push(ctx, "task.run", nil, 0); err != nil {
		t.Fatal(err)
	}

	handled := make(chan struct{}, 1)
	worker := &Worker{
		Queue: queue,
		Handlers: map[string]Handler{
			"task.run": func(context.Context, []byte) error {
				handled <- struct{}{}
				return nil
			},
		},
		IdleDelay: time.Millisecond,
	}

	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()

	select {
	case <-handled:
	case <-time.After(time.Second):
		t.Fatal("Run did not handle the job")
	}

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after cancellation")
	}
}

func TestWorkerRunValidation(t *testing.T) {
	var nilWorker *Worker
	if err := nilWorker.Run(context.Background()); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil worker = %v", err)
	}
	worker := &Worker{}
	if err := worker.Run(context.Background()); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil queue = %v", err)
	}
	queue, _ := newTestFile(t)
	worker.Queue = queue
	if err := worker.Run(nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled context = %v", err)
	}
}
