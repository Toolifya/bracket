package main

import (
	"context"
	"log/slog"
)

// CleanupTask runs once a day at 03:00. Schedule functions receive a context
// and return an error; they are registered in schedules_gen.go.
//
//bracket:schedule cleanup 0 3 * * *
func CleanupTask(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	slog.Default().Info("example cleanup")
	return nil
}

// HeartbeatTask runs every fifteen minutes.
//
//bracket:schedule heartbeat */15 * * * *
func HeartbeatTask(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	slog.Default().Info("example heartbeat")
	return nil
}
