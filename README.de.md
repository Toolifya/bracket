# Bracket

**Sprachen:** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket ist ein **abhängigkeitsfreies, auf Compile-Zeit ausgerichtetes Go-Web-Framework**. Es nutzt ausschließlich die Go-Standardbibliothek und übersetzt Routen, DI, Config, Validierung, Formulare, Migrationen, Commands, Scheduler, Policies, Views und Events in normalen Go-Code.

## Funktionen

- **HTTP-Kern:** statische, `{id}`- und `{path...}`-Routen, Gruppen, Middleware, Cookies, statische Dateien, Range-Requests, SSE, WebSocket und RFC-9457-Problem-Details.
- **Codegenerierung:** `routes_gen.go`, `urls_gen.go`, `container_gen.go`, Validierung, Form-Binding, Migrationen, Commands, Schedules, Policies, Views, Events und container-gestützte @Controller-Handler.
- **Binding und Validierung:** JSON, Formulare, Query-Parameter, Multipart-Uploads und generierte Regeln.
- **Auth und Session:** PBKDF2-Passwörter, signierte Tokens/URLs, Rollen, Policies, Memory-/SQL-Sessions und Flash-Nachrichten.
- **Middleware:** Logger, RequestID, SecureHeaders, CSRF, RateLimiter, CORS, Timeout, BodyLimit, Compress, SignedURL und ClientIP.
- **Infrastruktur:** SQL-Builder und Migrationen, Cache, Storage, Queue, Mail, Events, Scheduler und Console.
- **Medien:** Bildmetadaten, PNG/JPEG-Thumbnails, Range-Streaming, signierte Medien-URLs und SSE/WebSocket.
- **Observability:** Prometheus-kompatible Metriken, W3C-Tracing und `slog`-Logging.

## Voraussetzungen

Go **1.24 oder neuer**.

## Installation

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## Schnellstart

```bash
bracket new                 # interaktiv: Name, Modulpfad, Vorlage
bracket new ../demo         # nicht interaktiv
cd ../demo
go generate ./...
go run .
```

Minimale Anwendung:

```go
package main

import (
	"context"
	"log"

	"github.com/Toolifya/bracket/http"
)

func main() {
	router := http.NewRouter()
	router.Get("/health", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	log.Fatal(http.NewKernel(router).Run(context.Background(), ":8080"))
}
```

## Dokumentation

- [English README](README.md) — vollständige Übersicht und Beispiele.
- [Türkçe README](README.tr.md) — ausführliche türkische Dokumentation.
- [DESIGN.md](DESIGN.md), [docs/index.html](docs/index.html), [CHANGELOG.md](CHANGELOG.md).

## Lizenz

MIT. Siehe [LICENSE](LICENSE).
