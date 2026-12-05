# Bracket

**Idiomas:** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket es un **framework web para Go sin dependencias y orientado al tiempo de compilación**. Usa únicamente la biblioteca estándar de Go y convierte rutas, DI, configuración, validación, formularios, migraciones, comandos, scheduler, políticas, vistas y eventos en código Go normal.

## Características

- **Núcleo HTTP:** rutas estáticas, `{id}` y `{path...}`, grupos, middleware, cookies, archivos estáticos, Range, SSE, WebSocket y Problem Details RFC 9457.
- **Generación en compilación:** `routes_gen.go`, `urls_gen.go`, `container_gen.go`, validación, form binding, migraciones, comandos, tareas, políticas, vistas, eventos y handlers @Controller resueltos por el contenedor.
- **Binding y validación:** JSON, formularios, query, subida multipart y reglas generadas.
- **Auth y sesión:** contraseñas PBKDF2, tokens/URLs firmadas, roles, políticas, sesiones en memoria/SQL y mensajes flash.
- **Middleware:** Logger, RequestID, SecureHeaders, CSRF, RateLimiter, CORS, Timeout, BodyLimit, Compress, SignedURL y ClientIP.
- **Infraestructura:** SQL builders y migraciones, cache, storage, queue, mail, events, scheduler y consola.
- **Medios:** metadatos de imagen, miniaturas PNG/JPEG, streaming con Range, URLs firmadas y SSE/WebSocket.
- **Observabilidad:** métricas compatibles con Prometheus, tracing W3C y logging con `slog`.

## Requisitos

Go **1.24 o superior**.

## Instalación

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## Inicio rápido

```bash
bracket new                 # interactivo: nombre, módulo y plantilla
bracket new ../demo         # no interactivo
cd ../demo
go generate ./...
go run .
```

Aplicación mínima:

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

## Documentación

- [English README](README.md) — guía completa y ejemplos.
- [Türkçe README](README.tr.md) — documentación detallada en turco.
- [DESIGN.md](DESIGN.md), [docs/index.html](docs/index.html), [CHANGELOG.md](CHANGELOG.md).

## Licencia

MIT. Consulta [LICENSE](LICENSE).
