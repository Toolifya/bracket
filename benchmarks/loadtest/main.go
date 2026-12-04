// Command loadtest is a small, dependency-free HTTP target for load testing
// bracket with tools such as bombardier.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Toolifya/bracket/database"
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/metrics"
	"github.com/Toolifya/bracket/middleware"
	"github.com/Toolifya/bracket/tracing"
)

type echoInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (e *echoInput) Validate() error {
	if e.Name == "" {
		return http.Unprocessable("name is required")
	}
	return nil
}

func main() {
	registry := metrics.New()

	staticDir, err := os.MkdirTemp("", "bracket-loadtest-static-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(staticDir)
	if err := os.WriteFile(filepath.Join(staticDir, "app.css"), []byte("body{color:#000;background:#fff}"), 0o644); err != nil {
		log.Fatal(err)
	}

	router := http.NewRouter()
	router.Get("/health", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Get("/users/{id}", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
	})
	router.Get("/search", func(c *http.Context) error {
		query := c.Request.URL.Query()
		statement, args, err := database.Select("id", "title").
			From("anime").
			WhereContains("title", query.Get("q")).
			Paginate(database.NewPage(1, 20)).
			Build()
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"query": statement, "args": args})
	})
	router.Post("/echo", func(c *http.Context) error {
		var input echoInput
		if err := c.BindJSON(&input); err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, input)
	})
	router.Get("/metrics", registry.Handler())
	router.Static("/static", staticDir)

	kernel := http.NewKernel(router)
	kernel.Use(
		middleware.RequestID(),
		middleware.SecureHeaders(),
		middleware.Compress(),
		middleware.Timeout(30*time.Second),
		tracing.Middleware(),
		registry.Middleware(),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := ":18099"
	if value := os.Getenv("ADDR"); value != "" {
		addr = value
	}
	log.Printf("loadtest listening on %s", addr)
	if err := kernel.Run(ctx, addr); err != nil {
		log.Fatal(err)
	}
}
