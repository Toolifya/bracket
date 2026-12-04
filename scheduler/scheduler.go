package scheduler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Handler is the executable body of a scheduled task.
type Handler func(ctx context.Context) error

// Task is a named cron job registered at generation time.
type Task struct {
	// Name is the unique task name used in logs and errors.
	Name string
	// Cron is a five-field cron expression.
	Cron string
	// Run executes the task.
	Run Handler
}

// ErrNilScheduler is returned by a nil Scheduler's Run method.
var ErrNilScheduler = errors.New("scheduler: nil scheduler")

type entry struct {
	task     Task
	schedule Schedule
}

// Scheduler owns parsed tasks and runs them on minute boundaries.
type Scheduler struct {
	entries []entry

	mu      sync.RWMutex
	onError func(Task, error)
}

// New validates tasks and parses their cron expressions. Adlar benzersiz,
// cron ifadeleri geçerli ve işleyiciler boş olmamalıdır.
func New(tasks ...Task) (*Scheduler, error) {
	scheduler := &Scheduler{}
	seen := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		if err := validateTask(task); err != nil {
			return nil, err
		}
		if seen[task.Name] {
			return nil, fmt.Errorf("scheduler: duplicate task name %q", task.Name)
		}
		schedule, err := Parse(task.Cron)
		if err != nil {
			return nil, fmt.Errorf("scheduler: task %q: %w", task.Name, err)
		}
		seen[task.Name] = true
		scheduler.entries = append(scheduler.entries, entry{task: task, schedule: schedule})
	}
	return scheduler, nil
}

// WithErrorHandler sets the callback used by Run for task failures. Set it
// before Run; nil disables reporting.
func (s *Scheduler) WithErrorHandler(handler func(Task, error)) *Scheduler {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.onError = handler
	s.mu.Unlock()
	return s
}

// Due returns tasks whose schedule matches now, in registration order.
func (s *Scheduler) Due(now time.Time) []Task {
	if s == nil {
		return nil
	}
	var due []Task
	for _, entry := range s.entries {
		if entry.schedule.Matches(now) {
			due = append(due, entry.task)
		}
	}
	return due
}

// RunOnce executes tasks due at now sequentially and returns their errors.
// Test ve elle çalıştırma içindir; Run gibi hata işleyicisini kullanmaz.
func (s *Scheduler) RunOnce(ctx context.Context, now time.Time) []error {
	if s == nil {
		return []error{ErrNilScheduler}
	}
	if err := ctx.Err(); err != nil {
		return []error{err}
	}

	var failures []error
	for _, task := range s.Due(now) {
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		if err := runTask(ctx, task); err != nil {
			failures = append(failures, err)
		}
	}
	return failures
}

// Run blocks until ctx is cancelled and executes due tasks at each minute
// boundary. Görevler eşzamanlı çalışır; önceki çalışma bitmeden yenisi
// başlayabilir. Task hataları WithErrorHandler ile raporlanır.
func (s *Scheduler) Run(ctx context.Context) error {
	if s == nil {
		return ErrNilScheduler
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	next := time.Now().Truncate(time.Minute).Add(time.Minute)
	for {
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			stopTimer(timer)
			return ctx.Err()
		case <-timer.C:
		}

		for _, task := range s.Due(next) {
			go func(task Task) {
				if err := runTask(ctx, task); err != nil {
					s.report(task, err)
				}
			}(task)
		}

		next = next.Add(time.Minute)
		if now := time.Now(); !next.After(now) {
			next = now.Truncate(time.Minute).Add(time.Minute)
		}
	}
}

func (s *Scheduler) report(task Task, err error) {
	s.mu.RLock()
	handler := s.onError
	s.mu.RUnlock()
	if handler != nil {
		handler(task, err)
	}
}

func runTask(ctx context.Context, task Task) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("scheduler: task %s panicked: %v", task.Name, recovered)
		}
	}()
	return task.Run(ctx)
}

func stopTimer(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}

func validateTask(task Task) error {
	if strings.TrimSpace(task.Name) == "" {
		return errors.New("scheduler: task name is empty")
	}
	for index := 0; index < len(task.Name); index++ {
		character := task.Name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '_', character == '-', character == '.', character == ':':
		default:
			return fmt.Errorf("scheduler: task name %q may only contain letters, digits, '_', '-', '.' and ':'", task.Name)
		}
	}
	if task.Run == nil {
		return fmt.Errorf("scheduler: task %q has no handler", task.Name)
	}
	return nil
}
