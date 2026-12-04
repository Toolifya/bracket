package queue

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// DefaultMaxAttempts is the default number of attempts per job.
const DefaultMaxAttempts = 3

// DefaultIdleDelay is how long Run waits between empty polls.
const DefaultIdleDelay = time.Second

const maxRetryDelay = time.Duration(1<<63 - 1)

// Handler processes one job payload.
type Handler func(ctx context.Context, payload []byte) error

// Worker drains available jobs from a Queue. Handlers are registered
// explicitly by name; no reflection or package discovery is performed.
type Worker struct {
	Queue       Queue
	Handlers    map[string]Handler
	MaxAttempts int
	// RetryDelay is the base delay before a failed job is retried. Zero retries
	// immediately. When Backoff is nil the delay doubles per attempt.
	RetryDelay time.Duration
	// MaxRetryDelay caps the computed backoff. Zero means no cap.
	MaxRetryDelay time.Duration
	// Backoff overrides the default exponential delay. It receives the attempt
	// number (1-based) and the base RetryDelay.
	Backoff func(attempt int, base time.Duration) time.Duration
	// DeadLetterQueue receives jobs that exhausted their attempts or used an
	// unknown handler. When nil those jobs are deleted. Use a separate queue to
	// avoid reprocessing a dead letter as a live job.
	DeadLetterQueue Queue
	// DeadLetterName overrides the name used when pushing to DeadLetterQueue.
	// Empty reuses the original job name.
	DeadLetterName string
	OnError        func(ctx context.Context, job *Job, err error)
	OnDeadLetter   func(ctx context.Context, job *Job, err error)
	// Concurrency is the number of jobs processed in parallel. Zero or one
	// processes serially.
	Concurrency int
	// IdleDelay is how long Run waits between empty polls. Zero uses
	// DefaultIdleDelay.
	IdleDelay time.Duration
}

// Work reserves and handles jobs until the queue has no ready job. A handler
// error is retried with backoff until MaxAttempts, after which the job is
// deleted or moved to DeadLetterQueue. Unknown handlers are treated the same
// way immediately and reported through OnError.
func (w *Worker) Work(ctx context.Context) error {
	if w == nil || w.Queue == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}

	if w.Concurrency <= 1 {
		return w.work(ctx)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		group    sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	for index := 0; index < w.Concurrency; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			err := w.work(runCtx)
			if err == nil || errors.Is(err, context.Canceled) {
				return
			}
			mu.Lock()
			if firstErr == nil {
				firstErr = err
				cancel()
			}
			mu.Unlock()
		}()
	}
	group.Wait()

	if firstErr != nil {
		return firstErr
	}
	return contextError(ctx)
}

// Run processes jobs until ctx is cancelled and returns ctx.Err(). Between
// empty polls it waits IdleDelay (default DefaultIdleDelay). Work drains the
// current backlog and returns; Run keeps polling, so it is the entry point for
// a long-running worker process.
func (w *Worker) Run(ctx context.Context) error {
	if w == nil || w.Queue == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	delay := w.IdleDelay
	if delay <= 0 {
		delay = DefaultIdleDelay
	}
	for {
		if err := w.Work(ctx); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return ctx.Err()
			}
			return err
		}
		if err := waitContext(ctx, delay); err != nil {
			return err
		}
	}
}

func waitContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (w *Worker) work(ctx context.Context) error {
	maxAttempts := w.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxAttempts
	}

	for {
		if err := contextError(ctx); err != nil {
			return err
		}
		job, err := w.Queue.Reserve(ctx)
		if err != nil {
			if errors.Is(err, ErrEmpty) {
				return nil
			}
			return err
		}
		if job == nil {
			return fmt.Errorf("queue: reserve returned a nil job")
		}
		if err := validateID(job.ID); err != nil {
			return err
		}

		handler, known := w.Handlers[job.Name]
		var handlerErr error
		if !known || handler == nil {
			handlerErr = &UnknownJobError{Name: job.Name}
		} else {
			handlerErr = callHandler(ctx, handler, job.Payload)
		}
		if handlerErr == nil {
			if err := w.Queue.Delete(ctx, job.ID); err != nil {
				return err
			}
			continue
		}

		w.report(ctx, job, handlerErr)
		if !known || handler == nil || job.Attempts >= maxAttempts {
			if err := w.deadLetter(ctx, job, handlerErr); err != nil {
				return err
			}
			continue
		}
		if err := w.Queue.Release(ctx, job.ID, w.retryDelay(job.Attempts)); err != nil {
			return err
		}
	}
}

// retryDelay computes the delay before the next attempt. attempt is 1-based.
func (w *Worker) retryDelay(attempt int) time.Duration {
	base := nonNegative(w.RetryDelay)
	if w.Backoff != nil {
		return nonNegative(w.Backoff(attempt, base))
	}
	if base == 0 {
		return 0
	}
	delay := base
	for index := 1; index < attempt; index++ {
		if delay > maxRetryDelay/2 {
			delay = maxRetryDelay
			break
		}
		delay *= 2
	}
	if w.MaxRetryDelay > 0 && delay > w.MaxRetryDelay {
		delay = w.MaxRetryDelay
	}
	return delay
}

// deadLetter moves an exhausted job to DeadLetterQueue, or deletes it when no
// dead letter queue is configured.
func (w *Worker) deadLetter(ctx context.Context, job *Job, cause error) error {
	if w.DeadLetterQueue == nil {
		return w.Queue.Delete(ctx, job.ID)
	}
	name := w.DeadLetterName
	if name == "" {
		name = job.Name
	}
	if _, err := w.DeadLetterQueue.Push(ctx, name, job.Payload, 0); err != nil {
		return err
	}
	if err := w.Queue.Delete(ctx, job.ID); err != nil {
		return err
	}
	if w.OnDeadLetter != nil {
		w.OnDeadLetter(ctx, job, cause)
	}
	return nil
}

func callHandler(ctx context.Context, handler Handler, payload []byte) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &PanicError{Value: recovered}
		}
	}()
	return handler(ctx, append([]byte(nil), payload...))
}

func (w *Worker) report(ctx context.Context, job *Job, err error) {
	if w.OnError != nil {
		w.OnError(ctx, job, err)
	}
}
