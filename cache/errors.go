package cache

import "errors"

// ErrNilStore is returned by a nil Store.
var ErrNilStore = errors.New("cache: nil store")

// ErrNilContext is returned when a nil context is passed.
var ErrNilContext = errors.New("cache: nil context")

// ErrEmptyKey is returned for an empty cache key.
var ErrEmptyKey = errors.New("cache: empty key")

// ErrKeyTooLong is returned when a key exceeds MaxKeyLength bytes.
var ErrKeyTooLong = errors.New("cache: key is too long")

// ErrNilLoader is returned for a nil Loader or a Loader without a store.
var ErrNilLoader = errors.New("cache: nil loader")

// ErrNilLoadFunc is returned when GetOrLoad is called without a load function.
var ErrNilLoadFunc = errors.New("cache: nil load function")

// ErrLoaderTypeMismatch is returned when one key is loaded with different
// generic types.
var ErrLoaderTypeMismatch = errors.New("cache: loader key has a different value type")

// ErrUnsupported is returned when a store does not implement an optional
// operation such as prefix deletion.
var ErrUnsupported = errors.New("cache: operation is not supported by this store")
