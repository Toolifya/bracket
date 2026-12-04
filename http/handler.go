package http

// HandlerFunc handles a request. Returning an error lets the kernel turn it
// into an HTTP response and keeps handlers free of repetitive error branches.
type HandlerFunc func(*Context) error
