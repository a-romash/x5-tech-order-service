package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"example.com/order-service/internal/config"
	"example.com/order-service/internal/repo/postgres"
	"example.com/order-service/internal/service"
	rpc "example.com/order-service/internal/transport/grpc"
	"example.com/order-service/internal/transport/rest"
	"example.com/order-service/internal/worker"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

type servers struct {
	api     *http.Server
	admin   *http.Server
	rpc     *grpc.Server
	workers *worker.Pool
}

func Run(ctx context.Context, cfg config.Config) error {
	var lc net.ListenConfig

	api, err := lc.Listen(ctx, "tcp", cfg.HTTP.Address)
	if err != nil {
		return fmt.Errorf("listen REST: %w", err)
	}
	defer api.Close()

	admin, err := lc.Listen(ctx, "tcp", cfg.AdminAddress)
	if err != nil {
		return fmt.Errorf("listen admin: %w", err)
	}
	defer admin.Close()

	rpcListener, err := lc.Listen(ctx, "tcp", cfg.GRPCAddress)
	if err != nil {
		return fmt.Errorf("listen gRPC: %w", err)
	}
	defer rpcListener.Close()

	pool, err := postgres.Open(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("start database: %w", err)
	}
	defer pool.Close()

	// A termination signal stops producers first. Workers drain within the remaining timeout.
	workers := worker.New(context.WithoutCancel(ctx), cfg.Worker.Count, cfg.Worker.QueueSize)
	svc := service.New(postgres.New(pool, cfg.Postgres.QueryTimeout), worker.ReceiptQueue{Pool: workers})
	srv := servers{
		api:     httpServer(cfg.HTTP, rest.NewRouter(svc, slog.Default())),
		admin:   httpServer(cfg.HTTP, adminRouter(pool, cfg.Postgres.QueryTimeout)),
		rpc:     rpc.New(svc),
		workers: workers,
	}

	return srv.serve(ctx, api, admin, rpcListener, cfg.ShutdownTimeout)
}

func (s *servers) serve(ctx context.Context, api, admin, rpcListener net.Listener, timeout time.Duration) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var group errgroup.Group

	start := func(name string, ln net.Listener, serve func(net.Listener) error) {
		group.Go(func() error {
			defer cancel()

			err := serve(ln)
			if err == nil || errors.Is(err, http.ErrServerClosed) || errors.Is(err, grpc.ErrServerStopped) {
				return nil
			}

			return fmt.Errorf("serve %s: %w", name, err)
		})
	}

	start("rest", api, s.api.Serve)
	start("admin", admin, s.admin.Serve)
	start("grpc", rpcListener, s.rpc.Serve)

	slog.Info("listening", "rest", api.Addr(), "admin", admin.Addr(), "grpc", rpcListener.Addr())
	<-runCtx.Done()

	shutdownCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer stop()

	shutdownErr := s.shutdown(shutdownCtx)

	return errors.Join(group.Wait(), shutdownErr)
}

func httpServer(c config.HTTP, h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: c.ReadTimeout,
		ReadTimeout:       c.ReadTimeout,
		WriteTimeout:      c.WriteTimeout,
		IdleTimeout:       c.IdleTimeout,
	}
}
