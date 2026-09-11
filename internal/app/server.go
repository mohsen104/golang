package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Server wraps the HTTP server lifecycle: engine construction happens in
// NewRouter, while Start/Shutdown handle graceful runtime behavior.
type Server struct {
	httpServer      *http.Server
	logger          *slog.Logger
	shutdownTimeout time.Duration
}

// NewServer constructs a Server from the application dependencies.
func NewServer(a *App) *Server {
	engine := NewRouter(a)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", a.Config.HTTP.Port),
		Handler:      engine,
		ReadTimeout:  a.Config.HTTP.ReadTimeout,
		WriteTimeout: a.Config.HTTP.WriteTimeout,
		IdleTimeout:  a.Config.HTTP.IdleTimeout,
	}

	return &Server{
		httpServer:      httpServer,
		logger:          a.Logger,
		shutdownTimeout: a.Config.HTTP.ShutdownTimeout,
	}
}

// Start begins serving HTTP requests. It blocks until the server stops,
// returning nil on a clean shutdown (triggered via Shutdown).
func (s *Server) Start() error {
	s.logger.Info("starting http server", slog.String("addr", s.httpServer.Addr))

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: failed to listen and serve: %w", err)
	}

	return nil
}

// Shutdown gracefully stops the HTTP server, allowing in-flight requests to
// complete within the configured shutdown timeout.
func (s *Server) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, s.shutdownTimeout)
	defer cancel()

	s.logger.Info("shutting down http server")

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server: failed to shut down gracefully: %w", err)
	}

	return nil
}
