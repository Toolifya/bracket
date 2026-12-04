package session

import "errors"

var (
	// ErrNilStore is returned when a session store is missing.
	ErrNilStore = errors.New("session: nil store")
	// ErrNilManager is returned when a session has no manager.
	ErrNilManager = errors.New("session: nil manager")
	// ErrNilSession is returned when a nil session is used.
	ErrNilSession = errors.New("session: nil session")
	// ErrNilRequest is returned when Load receives a nil request.
	ErrNilRequest = errors.New("session: nil request")
	// ErrNilContext is returned when a nil context is passed.
	ErrNilContext = errors.New("session: nil context")
	// ErrDestroyed is returned when a destroyed session is saved again.
	ErrDestroyed = errors.New("session: session destroyed")
)
