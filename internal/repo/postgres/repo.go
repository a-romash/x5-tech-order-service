package postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"example.com/order-service/internal/config"
	"example.com/order-service/internal/observability"
	"example.com/order-service/internal/repo/postgres/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
	timeout time.Duration
}

func Open(ctx context.Context, c config.Postgres) (*pgxpool.Pool, error) {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:     c.Database,
		RawQuery: "sslmode=disable",
	}

	cfg, err := pgxpool.ParseConfig(dsn.String())
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}

	cfg.MaxConns = c.MaxConns
	cfg.MinConns = c.MinConns
	cfg.ConnConfig.ConnectTimeout = c.ConnectTimeout

	ctx, cancel := context.WithTimeout(ctx, c.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return pool, nil
}

func New(pool *pgxpool.Pool, timeout time.Duration) *Repo {
	return &Repo{pool: pool, queries: sqlc.New(pool), timeout: timeout}
}

func (r *Repo) operation(parent context.Context, name string) (context.Context, context.CancelFunc) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(parent, r.timeout)

	return ctx, func() {
		cancel()
		observability.DBTime.WithLabelValues(name).Observe(time.Since(start).Seconds())
	}
}
