package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Toolifya/bracket/console"
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/middleware"
	"github.com/Toolifya/bracket/tracing"
)

func main() {
	container, err := NewContainer()
	if err != nil {
		log.Fatal(err)
	}

	if len(os.Args) > 1 {
		if err := console.Run(context.Background(), CommandsWith(container), os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	router := http.NewRouter()
	RegisterRoutes(router)
	registerAssets(router)

	cors, err := middleware.NewCORS(middleware.CORSConfig{
		AllowedOrigins: []string{"https://app.example.com"},
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		AllowedHeaders: []string{"Content-Type", "X-Request-ID"},
		MaxAge:         10 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	kernel := http.NewKernel(router)
	kernel.SetLogger(container.App.Logger)
	kernel.SetShutdownTimeout(10 * time.Second)
	kernel.Use(
		middleware.LoggerWith(container.App.Logger),
		appMetrics.Middleware(),
		tracing.Middleware(),
		middleware.Timeout(30*time.Second),
		middleware.BodyLimit(10<<20),
		middleware.Compress(),
		middleware.RequestID(),
		middleware.SecureHeaders(),
		cors.Middleware(),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("%s listening on %s", container.App.Greeter.Message, container.App.Config.Addr)
	if err := kernel.Run(ctx, container.App.Config.Addr); err != nil {
		log.Fatal(err)
	}
	log.Print("shutdown complete")
}
