package storage

import "errors"

// ErrNilDisk is returned by a nil Disk.
var ErrNilDisk = errors.New("storage: nil disk")

// ErrNilContext is returned when a nil context is passed.
var ErrNilContext = errors.New("storage: nil context")

// ErrInvalidPath is returned for a path outside the disk root.
var ErrInvalidPath = errors.New("storage: invalid path")
