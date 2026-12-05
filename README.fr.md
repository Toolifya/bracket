# Bracket

**Langues :** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket est un **framework web Go sans dépendance, orienté compilation**. Il repose uniquement sur la bibliothèque standard de Go et transforme les routes, l'injection de dépendances, la configuration, la validation, les formulaires, les migrations, les commandes, le scheduler, les policies, les vues et les événements en code Go classique.

## Fonctionnalités

- **Cœur HTTP :** routes statiques, `{id}` et `{path...}`, groupes, middleware, cookies, fichiers statiques, Range, SSE, WebSocket et Problem Details RFC 9457.
- **Génération à la compilation :** `routes_gen.go`, `urls_gen.go`, `container_gen.go`, validation, form binding, migrations, commandes, tâches, policies, vues, événements et handlers @Controller résolus par le conteneur.
- **Binding et validation :** JSON, formulaires, query, upload multipart et règles générées.
- **Auth et session :** mots de passe PBKDF2, tokens/URLs signés, rôles, policies, sessions mémoire/SQL et messages flash.
- **Middleware :** Logger, RequestID, SecureHeaders, CSRF, RateLimiter, CORS, Timeout, BodyLimit, Compress, SignedURL et ClientIP.
- **Infrastructure :** SQL builders et migrations, cache, storage, queue, mail, events, scheduler et console.
- **Médias :** métadonnées d'image, miniatures PNG/JPEG, streaming Range, URLs signées et SSE/WebSocket.
- **Observabilité :** métriques compatibles Prometheus, tracing W3C et logs `slog`.

## Prérequis

Go **1.24 ou plus récent**.

## Installation

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## Démarrage rapide

```bash
bracket new                 # interactif : nom, module et modèle
bracket new ../demo         # non interactif
cd ../demo
go generate ./...
go run .
```

Application minimale :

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

## Documentation

- [English README](README.md) — guide complet et exemples.
- [Türkçe README](README.tr.md) — documentation détaillée en turc.
- [DESIGN.md](DESIGN.md), [docs/index.html](docs/index.html), [CHANGELOG.md](CHANGELOG.md).

## Licence

MIT. Voir [LICENSE](LICENSE).
