// Command api is the entrypoint for the HTTP API server.
//
//	@title			my-golang API
//	@version		1.0
//	@description	Production-ready Go backend boilerplate: Clean Architecture, JWT auth, PostgreSQL, Redis, and more.
//	@BasePath		/api/v1
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Type "Bearer" followed by a space and the JWT access token.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourorg/my-golang/internal/app"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx)
	if err != nil {
		slog.Error("failed to initialize application", slog.String("error", err.Error()))
		return 1
	}
	defer application.Close()

	application.Logger.Info("application initialized",
		slog.String("environment", string(application.Config.App.Environment)),
		slog.String("version", application.Config.App.Version),
	)

	httpServer := app.NewServer(application)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.Start()
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			application.Logger.Error("http server error", slog.String("error", err.Error()))
			return 1
		}
	case <-ctx.Done():
		application.Logger.Info("shutdown signal received")
	}

	shutdownCtx := context.Background()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		application.Logger.Error("failed to shut down http server gracefully", slog.String("error", err.Error()))
		return 1
	}

	application.Logger.Info("application stopped gracefully")

	return 0
}
