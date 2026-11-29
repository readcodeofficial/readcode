package intake

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Service runs the HTTP server until its context is cancelled, then stops
// accepting connections, lets in-flight requests finish (up to grace) and
// flushes the batcher.
type Service struct {
	srv     *http.Server
	batcher *Batcher
	grace   time.Duration
}

func NewService(h http.Handler, b *Batcher, grace time.Duration) *Service {
	return &Service{srv: &http.Server{Handler: h}, batcher: b, grace: grace}
}

// Run blocks until the service has shut down completely.
func (s *Service) Run(ctx context.Context, ln net.Listener) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- s.srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		s.batcher.Close()
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.grace)
	defer cancel()
	go s.srv.Shutdown(shutdownCtx)

	err := <-serveErr
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	if cerr := s.batcher.Close(); err == nil {
		err = cerr
	}
	return err
}
