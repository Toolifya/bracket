package main

import (
	"context"
	"sync/atomic"
)

// UserRegistered demonstrates a typed, compile-time event payload.
//
//bracket:event user.registered
type UserRegistered struct {
	Email string
}

var registrationCount atomic.Int64

// RecordRegistration demonstrates a typed listener registered by generated
// NewEvents. The listener receives the concrete payload without reflection.
//
//bracket:listener user.registered
func RecordRegistration(ctx context.Context, event *UserRegistered) error {
	_ = ctx
	registrationCount.Add(1)
	return nil
}
