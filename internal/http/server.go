// Package http is the HTTP transport layer: server lifecycle, router wiring,
// health endpoints, and handlers. Handlers translate between HTTP and services;
// no business logic or database access lives here.
//
// The package is named `http`; import it with an alias (e.g. httpsrv) where it
// sits alongside net/http.
package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/rundock-dev/go-template/internal/config"
)

// Server wraps *http.Server with start and graceful-shutdown helpers.
type Server struct {
	srv *http.Server
	log *slog.Logger
}

// NewServer builds a Server from configuration and a handler.
func NewServer(cfg config.HTTPConfig, log *slog.Logger, handler http.Handler) *Server {
	return &Server{
		srv: &http.Server{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
		log: log,
	}
}

// Start begins listening and blocks until the server stops. A clean shutdown
// (ErrServerClosed) is not reported as an error.
func (s *Server) Start() error {
	s.log.Info("http server listening", "addr", s.srv.Addr)
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}

// Shutdown gracefully drains in-flight requests until ctx is done.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
