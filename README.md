# Bracket

**Languages:** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![Go Report Card](https://goreportcard.com/badge/github.com/Toolifya/bracket)](https://goreportcard.com/report/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket is a **zero-dependency, compile-time-oriented Go web framework**. It uses only the Go standard library and turns route, DI, config, validation, form, migration, command, scheduler, policy, view and event declarations into plain Go code.

> Status: `v1.3.0` — stable API line. The v1 API contract is frozen; incompatible changes require a new major version.

## Why Bracket

- **Zero dependencies.** `go.mod` has no third-party requirements; `go list -m all` returns only Bracket.
- **Compile-time.** `bracket generate` turns annotations into typed Go code. No runtime route scanning, reflection-based DI or service locator.
- **Go first.** Handlers are ordinary Go functions; the compiler and IDE see every connection.
- **Small, focused packages.** Runtime helpers, code generation and infrastructure are separate packages.
- **Safe defaults.** Body limits, timeouts, graceful shutdown, security headers, CSRF and request IDs are available out of the box.

## Features

### HTTP core

- Static, `{id}` and `{path...}` routes; route groups and route-level middleware.
- Named routes, `urls_gen.go` and `http.PathFor` for compile-time URL generation.
- JSON, string, byte, stream, download and Range-aware `SendContent` responses.
- Cookies, static files, `HEAD` fallback, conditional requests and trailing-slash normalization.
- Server-Sent Events (`Context.EventStream`) and server-side WebSocket (`bracket/websocket`, RFC 6455).
- Request body limits, response hijacking and graceful shutdown.

### Compile-time generation

`bracket generate` emits:

- `routes_gen.go`
- `urls_gen.go`
- `container_gen.go`
- `validate_gen.go`
- `bind_gen.go`
- `migrations_gen.go`
- `commands_gen.go`
- `schedules_gen.go`
- `policies_gen.go`
- `views_gen.go`
- `events_gen.go`

`bracket generate -check` fails CI when generated output is stale.

### Binding and validation

- `BindJSON`, `BindForm`, `BindQuery`.
- URL-encoded and multipart forms; `FormFile` / `FormFiles` uploads, plus `FormFileStream` / `FormFilesStream` to stream uploads straight to an `io.Writer` without buffering the form.
- Generated rules: `required`, `min/max`, `email`, `url`, `uuid`, `gt/lt`, `eqfield/nefield`, nested structs, slices, maps and pointers.
- Validation error keys use `json`, then `form`, then the Go field name. Non-required fields skip other rules when zero/empty; add `required` when `min`/`max` must apply at the zero value.
- Typed errors mapped to `400`, `413`, `415` and `422`.

### Auth and session

- PBKDF2-HMAC-SHA256 password hashing.
- HMAC-SHA256 signed tokens and signed URLs.
- `User`, roles, claims and generated policies.
- Memory and SQL session stores; flash messages.

### Middleware

- `Logger`, `RequestID`, `SecureHeaders`.
- Session-bound `CSRF` with optional path exemptions (`CSRFWith` + `Except`).
- Memory or SQL-backed `RateLimiter`.
- `CORS`, `Timeout`, `BodyLimit`.
- `Compress` with pluggable codecs (gzip/deflate built in).
- `SignedURL` and trusted-proxy-aware `ClientIP`.

### Data and infrastructure

- `database/sql` connection management and pure SQL builders: joins, CTEs, unions, upsert, `RETURNING`, row locking, filters and pagination.
- Dialects for SQLite (`Question`), PostgreSQL (`Dollar`), MySQL (`Backtick`) and SQL Server (`Bracket`).
- `Get` / `All` row scanning into structs or scalars.
- Migration runner and `MigrateFromEnv`.
- Memory/SQL TTL cache, single-flight `GetOrLoad`, `DeletePrefix`.
- `os.Root` storage with `Stat` and `OpenSeeker` for Range media.
- File/SQL queue with retry, backoff, dead-letter and concurrent workers.
- RFC 5322 mail with memory and SMTP drivers.
- Typed event dispatcher, cron scheduler and console commands.

### Media and real-time

- Image metadata detection and PNG/JPEG thumbnails.
- Range-aware media streaming.
- SSE keep-alive, IDs and retry hints.
- WebSocket text/binary messages, fragmentation, ping/pong, close handshake, origin checks and read limits.
- Signed, expiring media URLs.

### Observability

- Prometheus-compatible HTTP metrics.
- W3C `traceparent` tracing.
- Request IDs and `slog` logging.

### Trusted proxies

```go
clientIP, err := middleware.ClientIP(middleware.ClientIPConfig{
	TrustedProxies: []string{"10.0.0.0/8", "192.0.2.10"},
})
if err != nil {
	return err
}
kernel.Use(clientIP)

// In a handler:
ip := middleware.ClientIPFrom(c)
```

Forwarding headers are ignored unless the immediate peer is a configured trusted proxy. The chain is walked from right to left and the first untrusted address is used. `ClientIPKey` returns the resolved address automatically, so `RateLimiter` uses the real client behind a proxy.

### Problem details

`http.ProblemHandler` writes RFC 9457 `application/problem+json` errors:

```go
kernel.SetErrorHandler(http.ProblemHandler)

return http.NewProblem(http.StatusForbidden, "Forbidden", "no access").
	WithExtension("code", "media_locked")
```

- Fields: `type`, `title`, `status`, `detail`, `instance`; `WithExtension` adds members.
- Validation errors are exposed in the `errors` member.
- 5xx responses never include internal error details; `WithError` only feeds the error chain/logs.
- The default `{"error": ...}` envelope remains unchanged; problem details are opt-in.
- For server-rendered pages, `http.HTMLErrorHandler` writes an escaped HTML error page and lists validation fields.

## Performance

Local 4-core/8-thread run with 200 connections and 8s per endpoint: `/health` ~35.3k req/s, gzip ~32.6k, `/users/42` ~34.0k, `/search` ~21.0k, static ~21.8k, `POST /echo` ~26.7k, `/metrics` ~6.5k. **1,423,859 requests, zero 4xx/5xx.** See [benchmarks/loadtest](benchmarks/loadtest/README.md).

## Requirements

Go **1.24 or newer**.

## Install

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## Quick start

Run the interactive creator:

```bash
bracket new
```

It asks for a project name, module path and template (`minimal`, `api` or `web`).
You can also pass a directory for a non-interactive minimal project:

```bash
bracket new ../demo
cd ../demo
go generate ./...
go run .
```

Or start with a minimal app:

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Toolifya/bracket/http"
)

func main() {
	router := http.NewRouter()
	router.Get("/health", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Fatal(http.NewKernel(router).Run(ctx, ":8080"))
}
```

Route annotations:

```go
//bracket:route GET /users/{id} -> users.Show name=user.show
//bracket:route GET /files/{path...} -> Files name=file
```

Generated URL helpers:

```go
link := URLs{}.UserShow("42")   // /users/42
file := URLs{}.File("a/b.txt")  // /files/a/b.txt
```

Container-backed controllers use `@Controller.Method`:

```go
//bracket:inject
type TodoController struct {
	Store *TodoStore
}

//bracket:route GET /todos -> @TodoController.Index
func (c *TodoController) Index(ctx *http.Context) error {
	return ctx.JSON(http.StatusOK, c.Store.All())
}
```

`RegisterRoutes(router)` creates the container with `NewContainer()`. Applications that already built a container can call `RegisterRoutesWith(router, container)` instead.

## Example application

The `examples/hello` app exercises routing, validation, forms, uploads, cache, storage, mail, queue, events, scheduler, views, metrics, tracing, SSE, WebSocket and signed URLs:

```bash
go generate ./examples/hello
go run ./examples/hello
```

```bash
curl http://localhost:8080/health
curl http://localhost:8080/users/42
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada"}'
```

## Packages

| Package | Responsibility |
|---|---|
| `github.com/Toolifya/bracket/http` | router, context, responses, middleware, kernel, binding, static files, path generation, SSE |
| `github.com/Toolifya/bracket/middleware` | logging, request IDs, security headers, CSRF, rate limiting, CORS, timeout, body limit, compression, signed URLs, client IP |
| `github.com/Toolifya/bracket/auth` | password hashing, signed tokens/URLs, users and policies |
| `github.com/Toolifya/bracket/session` | cookie-backed sessions and stores |
| `github.com/Toolifya/bracket/database` | SQL builders, scanning, dialects, pagination and migrations |
| `github.com/Toolifya/bracket/cache` | memory/SQL TTL cache and single-flight loading |
| `github.com/Toolifya/bracket/storage` | `os.Root` local storage and range streams |
| `github.com/Toolifya/bracket/queue` | file/SQL queues and workers |
| `github.com/Toolifya/bracket/mail` | RFC 5322 messages and SMTP |
| `github.com/Toolifya/bracket/event` | typed event dispatcher |
| `github.com/Toolifya/bracket/scheduler` | cron scheduler |
| `github.com/Toolifya/bracket/console` | command registry |
| `github.com/Toolifya/bracket/imaging` | image metadata and thumbnails |
| `github.com/Toolifya/bracket/metrics` | Prometheus-compatible metrics |
| `github.com/Toolifya/bracket/tracing` | W3C trace context |
| `github.com/Toolifya/bracket/websocket` | RFC 6455 server-side WebSocket |
| `github.com/Toolifya/bracket/view` | embedded templates and layouts |

## Development

```bash
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go run ./cmd/bracket generate -check ./examples/hello
make check
```

## Documentation

- [Turkish README](README.tr.md) — detailed Turkish documentation.
- [DESIGN.md](DESIGN.md) — architecture and internal milestones.
- [docs/index.html](docs/index.html) — static documentation site (Turkish, English, German, Spanish, French, Japanese and Chinese).
- [docs/howto.md](docs/howto.md) — focused how-to patterns (DI handlers, errors, CSRF, validation).
- [CHANGELOG.md](CHANGELOG.md) — public release notes.
- [docs/internal-changelog.md](docs/internal-changelog.md) — pre-v1 internal history.

## Versioning

`v1.0.0` froze the public package API and generated-code contract. Backward-compatible features and fixes ship as minor/patch releases; removals and incompatible changes require a new major version. Generated `*_gen.go` declarations are part of the contract.

## Security

Please report vulnerabilities through GitHub Security Advisories, not public issues. See [SECURITY.md](SECURITY.md).

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

MIT. See [LICENSE](LICENSE).
