package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

func (s *servers) shutdown(ctx context.Context) error {
	started := time.Now()

	slog.Info("shutdown started")

	var group errgroup.Group

	group.Go(func() error { return shutdownHTTP(ctx, s.api) })
	group.Go(func() error { return shutdownHTTP(ctx, s.admin) })
	group.Go(func() error { return shutdownGRPC(ctx, s.rpc) })

	serverErr := group.Wait()
	workerErr := s.workers.Shutdown(ctx)
	result := errors.Join(serverErr, workerErr)

	slog.Info("shutdown finished", "duration", time.Since(started), "error", result)

	return result
}

func shutdownHTTP(ctx context.Context, srv *http.Server) error {
	err := srv.Shutdown(ctx)
	if err != nil {
		return errors.Join(err, srv.Close())
	}

	return nil
}

func shutdownGRPC(ctx context.Context, srv *grpc.Server) error {
	done := make(chan struct{})

	go func() {
		srv.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil

	case <-ctx.Done():
		srv.Stop()

		return fmt.Errorf("stop gRPC: %w", ctx.Err())
	}
}
