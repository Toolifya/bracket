package http

import (
	"log/slog"
	stdhttp "net/http"
	"strings"
	"time"
)

// Kernel connects a router, global middleware, error handling and the
// standard library server.
type Kernel struct {
	router          *Router
	middleware      []Middleware
	errorHandler    ErrorHandler
	logger          *slog.Logger
	shutdownTimeout time.Duration
}

// NewKernel creates a kernel around router.
func NewKernel(router *Router) *Kernel {
	if router == nil {
		panic("http: nil router")
	}
	return &Kernel{
		router:          router,
		errorHandler:    DefaultErrorHandler,
		logger:          slog.Default(),
		shutdownTimeout: DefaultShutdownTimeout,
	}
}

// Router returns the underlying router.
func (k *Kernel) Router() *Router {
	return k.router
}

// Use appends global middleware. The first one added is the outermost.
func (k *Kernel) Use(middleware ...Middleware) *Kernel {
	k.middleware = append(k.middleware, middleware...)
	return k
}

// SetErrorHandler replaces the default JSON error handler.
func (k *Kernel) SetErrorHandler(handler ErrorHandler) *Kernel {
	if handler == nil {
		handler = DefaultErrorHandler
	}
	k.errorHandler = handler
	return k
}

// SetLogger replaces the logger used for 500s and recovered panics.
func (k *Kernel) SetLogger(logger *slog.Logger) *Kernel {
	if logger == nil {
		logger = slog.Default()
	}
	k.logger = logger
	return k
}

// ServeHTTP implements standard library http.Handler.
func (k *Kernel) ServeHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	ctx := NewContext(w, r)
	defer k.finish(ctx)
	defer k.recoverPanic(ctx)

	handler := Chain(k.dispatch, k.middleware...)
	if err := handler(ctx); err != nil {
		k.handleError(ctx, err)
	}
}

// finish runs registered context finalizers in reverse order. It runs after
// panic recovery and error handling, so a finalizer can safely close a
// wrapping response writer.
func (k *Kernel) finish(c *Context) {
	if c == nil {
		return
	}
	logger := k.logger
	if logger == nil {
		logger = slog.Default()
	}
	for index := len(c.finalizers) - 1; index >= 0; index-- {
		if err := c.finalizers[index](); err != nil {
			logger.Error("http: response finalizer failed", "error", err)
		}
	}
}

func (k *Kernel) dispatch(c *Context) error {
	route, values, allowed := k.router.match(c.Request.Method, c.Request.URL.Path)
	if route == nil {
		if len(allowed) > 0 {
			c.Writer.Header().Set("Allow", strings.Join(allowed, ", "))
			k.handleError(c, MethodNotAllowed(""))
		} else {
			k.handleError(c, NotFound(""))
		}
		return nil
	}

	c.route = route
	c.values = values
	if err := route.Handler(c); err != nil {
		k.handleError(c, err)
	}
	return nil
}

func (k *Kernel) handleError(c *Context, err error) {
	e := AsError(err)
	if e == nil {
		return
	}
	if c.Writer.Wrote() {
		k.logger.Error("http: response already written",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"error", err,
		)
		return
	}
	if e.Status >= stdhttp.StatusInternalServerError {
		k.logger.Error("http: request failed",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", e.Status,
			"error", err,
		)
	}
	handler := k.errorHandler
	if handler == nil {
		handler = DefaultErrorHandler
	}
	handler(c, err)
}
