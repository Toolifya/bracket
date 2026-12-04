package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/Toolifya/bracket/scheduler"
)

// Cron enqueues a job whenever a five-field cron expression matches. It
// bridges github.com/Toolifya/bracket/scheduler and a Queue so work runs on workers instead of
// inside the scheduling process.
type Cron struct {
	Name    string
	Cron    string
	Payload []byte

	schedule scheduler.Schedule
}

// NewCron validates the job name and cron expression.
func NewCron(name, expression string, payload []byte) (*Cron, error) {
	if err := validateName(name); err != nil {
		return nil, err
	}
	schedule, err := scheduler.Parse(expression)
	if err != nil {
		return nil, fmt.Errorf("queue: cron %q: %w", expression, err)
	}
	return &Cron{
		Name:     name,
		Cron:     expression,
		Payload:  append([]byte(nil), payload...),
		schedule: schedule,
	}, nil
}

// Matches reports whether now falls on the cron schedule.
func (c *Cron) Matches(now time.Time) bool {
	if c == nil {
		return false
	}
	return c.schedule.Matches(now)
}

// Task adapts the cron to a scheduler.Task that pushes into q.
func (c *Cron) Task(q Queue) scheduler.Task {
	name := "cron"
	expression := "* * * * *"
	if c != nil {
		name = c.Name
		expression = c.Cron
	}
	return scheduler.Task{
		Name: name,
		Cron: expression,
		Run: func(ctx context.Context) error {
			if c == nil || q == nil {
				return ErrNilQueue
			}
			_, err := q.Push(ctx, c.Name, c.Payload, 0)
			return err
		},
	}
}

// PushIfDue enqueues the job when now matches and reports whether it pushed.
func (c *Cron) PushIfDue(ctx context.Context, q Queue, now time.Time) (bool, error) {
	if c == nil || q == nil {
		return false, ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return false, err
	}
	if !c.schedule.Matches(now) {
		return false, nil
	}
	if _, err := q.Push(ctx, c.Name, c.Payload, 0); err != nil {
		return false, err
	}
	return true, nil
}
