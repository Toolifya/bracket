package http

import (
	stdhttp "net/http"
	"time"
)

// Default server timeouts. They bound how long a slow client can hold a
// connection open. Applications that stream responses, use SSE/WebSockets or
// accept large uploads should override the relevant value through
// ServerConfig.
const (
	DefaultReadHeaderTimeout = 5 * time.Second
	DefaultReadTimeout       = 60 * time.Second
	DefaultWriteTimeout      = 60 * time.Second
	DefaultIdleTimeout       = 60 * time.Second
)

// ServerConfig configures the standard library server built by ServerWith.
// A zero field falls back to the matching Default* constant. A negative
// duration disables that timeout, which is useful for streaming.
type ServerConfig struct {
	// Addr is the TCP listen address, for example ":8080".
	Addr string
	// ReadHeaderTimeout bounds reading request headers.
	ReadHeaderTimeout time.Duration
	// ReadTimeout bounds reading the whole request including the body.
	ReadTimeout time.Duration
	// WriteTimeout bounds writing the response.
	WriteTimeout time.Duration
	// IdleTimeout bounds idle keep-alive connections between requests.
	IdleTimeout time.Duration
}

// resolveTimeout turns a ServerConfig duration into a concrete value: zero
// selects the fallback, negative disables the timeout.
func resolveTimeout(value, fallback time.Duration) time.Duration {
	switch {
	case value == 0:
		return fallback
	case value < 0:
		return 0
	default:
		return value
	}
}

// Server builds a standard library server with safe default timeouts.
func (k *Kernel) Server(addr string) *stdhttp.Server {
	return k.ServerWith(ServerConfig{Addr: addr})
}

// ServerWith builds a standard library server from config. Fields left zero
// use the Default* timeouts; negative durations disable a timeout.
func (k *Kernel) ServerWith(config ServerConfig) *stdhttp.Server {
	return &stdhttp.Server{
		Addr:              config.Addr,
		Handler:           k,
		ReadHeaderTimeout: resolveTimeout(config.ReadHeaderTimeout, DefaultReadHeaderTimeout),
		ReadTimeout:       resolveTimeout(config.ReadTimeout, DefaultReadTimeout),
		WriteTimeout:      resolveTimeout(config.WriteTimeout, DefaultWriteTimeout),
		IdleTimeout:       resolveTimeout(config.IdleTimeout, DefaultIdleTimeout),
	}
}

// ListenAndServe starts an HTTP server on addr and blocks until it stops.
// Prefer Run for graceful shutdown.
func (k *Kernel) ListenAndServe(addr string) error {
	return k.Server(addr).ListenAndServe()
}
