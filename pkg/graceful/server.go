package graceful

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// ShutdownFunc is a function to call during shutdown
type ShutdownFunc func(ctx context.Context) error

// Server wraps an HTTP server with graceful shutdown
type Server struct {
	server   *http.Server
	logger   *zap.Logger
	shutdown []ShutdownFunc
	mu       sync.Mutex
}

// NewServer creates a new graceful server
func NewServer(addr string, handler http.Handler, logger *zap.Logger) *Server {
	return &Server{
		server: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		logger:   logger,
		shutdown: make([]ShutdownFunc, 0),
	}
}

// OnShutdown registers a function to call during shutdown
func (s *Server) OnShutdown(fn ShutdownFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shutdown = append(s.shutdown, fn)
}

// ListenAndServe starts the server and handles graceful shutdown
func (s *Server) ListenAndServe() error {
	errChan := make(chan error, 1)
	go func() {
		s.logger.Info("Server starting", zap.String("addr", s.server.Addr))
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case sig := <-sigChan:
		s.logger.Info("Shutdown signal received", zap.String("signal", sig.String()))
	}

	return s.Shutdown(30 * time.Second)
}
