package http

import (
	"context"
	"fmt"
	"io"
	"net"
	nethttp "net/http"
	"testing"
	"time"
)

func TestServerDefaultTimeouts(t *testing.T) {
	kernel := newTestKernel()
	server := kernel.Server(":0")

	if server.ReadHeaderTimeout != DefaultReadHeaderTimeout {
		t.Errorf("ReadHeaderTimeout = %v, want %v", server.ReadHeaderTimeout, DefaultReadHeaderTimeout)
	}
	if server.ReadTimeout != DefaultReadTimeout {
		t.Errorf("ReadTimeout = %v, want %v", server.ReadTimeout, DefaultReadTimeout)
	}
	if server.WriteTimeout != DefaultWriteTimeout {
		t.Errorf("WriteTimeout = %v, want %v", server.WriteTimeout, DefaultWriteTimeout)
	}
	if server.IdleTimeout != DefaultIdleTimeout {
		t.Errorf("IdleTimeout = %v, want %v", server.IdleTimeout, DefaultIdleTimeout)
	}
}

func TestServerWithOverrides(t *testing.T) {
	kernel := newTestKernel()
	server := kernel.ServerWith(ServerConfig{
		Addr:         "127.0.0.1:1234",
		ReadTimeout:  2 * time.Second,
		WriteTimeout: -1,
	})

	if server.Addr != "127.0.0.1:1234" {
		t.Errorf("Addr = %q", server.Addr)
	}
	if server.ReadTimeout != 2*time.Second {
		t.Errorf("ReadTimeout = %v, want 2s", server.ReadTimeout)
	}
	if server.WriteTimeout != 0 {
		t.Errorf("WriteTimeout = %v, want disabled", server.WriteTimeout)
	}
	if server.ReadHeaderTimeout != DefaultReadHeaderTimeout {
		t.Errorf("ReadHeaderTimeout = %v, want default", server.ReadHeaderTimeout)
	}
	if server.IdleTimeout != DefaultIdleTimeout {
		t.Errorf("IdleTimeout = %v, want default", server.IdleTimeout)
	}
}

func TestRunNilContext(t *testing.T) {
	kernel := newTestKernel()
	if err := kernel.Run(nil, "127.0.0.1:0"); err != ErrNilContext {
		t.Fatalf("Run(nil) = %v, want ErrNilContext", err)
	}
}

func TestRunListenError(t *testing.T) {
	kernel := newTestKernel()
	if err := kernel.Run(context.Background(), "127.0.0.1:99999"); err == nil {
		t.Fatal("Run returned nil for an invalid address")
	}
}

func TestRunGracefulShutdown(t *testing.T) {
	kernel := newTestKernel()
	started := make(chan struct{})
	release := make(chan struct{})
	kernel.Router().Get("/slow", func(c *Context) error {
		close(started)
		<-release
		return c.String(StatusOK, "done")
	})

	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- kernel.Run(ctx, addr) }()

	waitForServer(t, addr)

	response := make(chan string, 1)
	go func() {
		resp, err := nethttp.Get("http://" + addr + "/slow")
		if err != nil {
			response <- "error: " + err.Error()
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		response <- fmt.Sprintf("%d%s", resp.StatusCode, body)
	}()

	<-started
	cancel()
	close(release)

	select {
	case got := <-response:
		if got != "200done" {
			t.Errorf("in-flight response = %q, want 200done", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("in-flight request did not complete during shutdown")
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after shutdown")
	}
}

func TestSetShutdownTimeoutRestoresDefault(t *testing.T) {
	kernel := newTestKernel()
	kernel.SetShutdownTimeout(0)
	if kernel.shutdownTimeout != DefaultShutdownTimeout {
		t.Fatalf("shutdownTimeout = %v, want %v", kernel.shutdownTimeout, DefaultShutdownTimeout)
	}
	kernel.SetShutdownTimeout(2 * time.Second)
	if kernel.shutdownTimeout != 2*time.Second {
		t.Fatalf("shutdownTimeout = %v, want 2s", kernel.shutdownTimeout)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return addr
}

func waitForServer(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("server at %s did not start", addr)
}
