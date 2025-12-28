package graceful

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Run shutdown hooks
	s.mu.Lock()
	hooks := make([]ShutdownFunc, len(s.shutdown))
	copy(hooks, s.shutdown)
	s.mu.Unlock()

	var wg sync.WaitGroup
	for i, fn := range hooks {
		wg.Add(1)
		go func(idx int, f ShutdownFunc) {
			defer wg.Done()
			if err := f(ctx); err != nil {
				s.logger.Error("Shutdown hook failed", zap.Int("hook", idx), zap.Error(err))
			}
		}(i, fn)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
		s.logger.Info("Shutdown hooks completed")
	case <-ctx.Done():
		s.logger.Warn("Shutdown hooks timed out")
	}

	s.logger.Info("Shutting down HTTP server")
	return s.server.Shutdown(ctx)
}

// WaitForShutdown blocks until shutdown signal is received
func WaitForShutdown(logger *zap.Logger) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigChan
	logger.Info("Received shutdown signal", zap.String("signal", sig.String()))
}
