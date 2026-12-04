package http

import (
	"context"
	"errors"
	stdhttp "net/http"
	"time"
)

// DefaultShutdownTimeout bounds how long Run waits for in-flight requests to
// finish after its context is cancelled.
const DefaultShutdownTimeout = 5 * time.Second

// SetShutdownTimeout changes how long Run waits for in-flight requests during
// graceful shutdown. A non-positive value restores DefaultShutdownTimeout.
func (k *Kernel) SetShutdownTimeout(timeout time.Duration) *Kernel {
	if timeout <= 0 {
		timeout = DefaultShutdownTimeout
	}
	k.shutdownTimeout = timeout
	return k
}

// Run starts a server on addr and blocks until ctx is cancelled or the server
// stops. When ctx is cancelled it stops accepting new connections and waits up
// to the shutdown timeout for active requests to finish. It returns nil on a
// clean shutdown and the listen or shutdown error otherwise.
func (k *Kernel) Run(ctx context.Context, addr string) error {
	return k.RunWith(ctx, ServerConfig{Addr: addr})
}

// RunWith is Run with an explicit ServerConfig.
func (k *Kernel) RunWith(ctx context.Context, config ServerConfig) error {
	if ctx == nil {
		return ErrNilContext
	}

	server := k.ServerWith(config)
	listenErr := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, stdhttp.ErrServerClosed) {
			err = nil
		}
		listenErr <- err
	}()

	select {
	case err := <-listenErr:
		return err
	case <-ctx.Done():
	}

	timeout := k.shutdownTimeout
	if timeout <= 0 {
		timeout = DefaultShutdownTimeout
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return err
	}
	return <-listenErr
}
