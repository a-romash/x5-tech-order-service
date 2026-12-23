//go:build integration

package postgres_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"example.com/order-service/internal/config"
	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"
	"example.com/order-service/internal/repo/postgres"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/service/mocks"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	pgcontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func database(ctx context.Context, t *testing.T) (config.Postgres, *pgxpool.Pool) {
	t.Helper()

	password := uuid.NewString()
	container, err := pgcontainer.Run(ctx, "postgres:17.9-bookworm",
		pgcontainer.WithDatabase("orders"),
		pgcontainer.WithUsername("postgres"),
		pgcontainer.WithPassword(password),
		pgcontainer.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	number, err := strconv.ParseUint(port.Port(), 10, 16)
	require.NoError(t, err)

	cfg := config.Postgres{
		Host:           host,
		Port:           uint16(number),
		User:           "postgres",
		Password:       password,
		Database:       "orders",
		MaxConns:       4,
		MinConns:       0,
		ConnectTimeout: 5 * time.Second,
		QueryTimeout:   5 * time.Second,
	}
	pool := connect(ctx, t, cfg)

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	migrations, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../../../migrations"))
	require.NoError(t, err)

	_, err = migrations.Up(ctx)
	require.NoError(t, err)

	return cfg, pool
}

func connect(ctx context.Context, t *testing.T, cfg config.Postgres) *pgxpool.Pool {
	t.Helper()

	pool, err := postgres.Open(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pool
}

func order() model.Order {
	return model.Order{
		ID:        uuid.Nil,
		CreatedAt: time.Time{},
		Items: []model.Item{
			{Name: "Keyboard", Quantity: 2, Price: 500},
			{Name: "Mouse", Quantity: 3, Price: 120},
		},
		TotalPrice: 1360,
		Status:     model.StatusNew,
	}
}

func TestOrderAfterReconnect(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg, pool := database(ctx, t)
	store := postgres.New(pool, cfg.QueryTimeout)

	created, err := store.Create(ctx, order())
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, created.ID)
	require.False(t, created.CreatedAt.IsZero())

	err = store.ChangeStatus(ctx, created.ID, model.StatusNew, model.StatusProcessing)
	require.NoError(t, err)

	pool.Close()

	store = postgres.New(connect(ctx, t, cfg), cfg.QueryTimeout)

	expected := created
	expected.Status = model.StatusProcessing

	got, err := store.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, expected, got)

	list, err := store.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []model.Order{expected}, list)

	history, err := store.History(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, model.StatusChange{Status: model.StatusNew, ChangedAt: created.CreatedAt}, history[0])
	require.Equal(t, model.StatusProcessing, history[1].Status)
	require.False(t, history[1].ChangedAt.IsZero())
}

// NOT VALID keeps existing history readable but rejects every new entry.
func rejectHistory(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	_, err := pool.Exec(ctx, "ALTER TABLE status_history ADD CONSTRAINT reject_history CHECK (false) NOT VALID")
	require.NoError(t, err)
}

func requireHistoryFailure(t *testing.T, err error) {
	t.Helper()

	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "reject_history", pgErr.ConstraintName)
}

func TestCreateRollback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg, pool := database(ctx, t)
	rejectHistory(ctx, t, pool)

	// A receipt on a failed transaction is an unexpected mock call.
	svc := service.New(postgres.New(pool, cfg.QueryTimeout), mocks.NewMockReceipts(t))
	_, err := svc.Create(ctx, order().Items)
	requireHistoryFailure(t, err)

	var orders, items, history int

	err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM orders),
		(SELECT count(*) FROM order_items), (SELECT count(*) FROM status_history)`).Scan(&orders, &items, &history)
	require.NoError(t, err)
	require.Zero(t, orders)
	require.Zero(t, items)
	require.Zero(t, history)
}

func TestStatusRollback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg, pool := database(ctx, t)
	store := postgres.New(pool, cfg.QueryTimeout)

	created, err := store.Create(ctx, order())
	require.NoError(t, err)
	rejectHistory(ctx, t, pool)

	err = store.ChangeStatus(ctx, created.ID, model.StatusNew, model.StatusProcessing)
	requireHistoryFailure(t, err)

	got, err := store.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, created, got)

	history, err := store.History(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, []model.StatusChange{{Status: model.StatusNew, ChangedAt: created.CreatedAt}}, history)
}

func TestConcurrentStatusChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cfg, pool := database(ctx, t)
	store := postgres.New(pool, cfg.QueryTimeout)

	created, err := store.Create(ctx, order())
	require.NoError(t, err)

	start := make(chan struct{})
	results := make(chan error, 2)

	for _, next := range []model.Status{model.StatusProcessing, model.StatusCancelled} {
		go func() {
			<-start

			results <- store.ChangeStatus(ctx, created.ID, model.StatusNew, next)
		}()
	}

	close(start)

	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}

	require.NoError(t, first)
	require.ErrorIs(t, second, repo.ErrConflict)

	got, err := store.GetByID(ctx, created.ID)
	require.NoError(t, err)
	require.Contains(t, []model.Status{model.StatusProcessing, model.StatusCancelled}, got.Status)

	history, err := store.History(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)
	require.Equal(t, model.StatusNew, history[0].Status)
	require.Equal(t, got.Status, history[1].Status)
}
