// Package http serves an HTTP server for as long as a context lives.
package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/sonirico/vago/lol"
)

const shutdownTimeout = 10 * time.Second

// Serve serves srv over plain HTTP on its address until ctx ends.
func Serve(ctx context.Context, srv *http.Server, log lol.Logger) error {
	go Shutdown(ctx, srv, log)
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	log.Info().Str("addr", ln.Addr().String()).Msg("serving")
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

// Shutdown shuts srv down once ctx ends, giving the requests in flight time to finish.
func Shutdown(ctx context.Context, srv *http.Server, log lol.Logger) {
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("shutdown")
	}
}
