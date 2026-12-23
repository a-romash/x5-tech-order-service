package postgres

import (
	"context"
	"fmt"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"
	"example.com/order-service/internal/repo/postgres/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repo) Create(ctx context.Context, ord model.Order) (model.Order, error) {
	ctx, done := r.operation(ctx, "create")
	defer done()

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)

		row, err := q.CreateOrder(ctx, sqlc.CreateOrderParams{
			TotalPrice: ord.TotalPrice,
			Status:     string(ord.Status),
		})
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}

		ord.ID = row.ID
		ord.CreatedAt = row.CreatedAt.UTC()

		var position int32
		for _, item := range ord.Items {
			err = q.AddItem(ctx, sqlc.AddItemParams{
				OrderID:  ord.ID,
				Position: position,
				Name:     item.Name,
				Quantity: item.Quantity,
				Price:    item.Price,
			})
			if err != nil {
				return fmt.Errorf("insert item %d: %w", position, err)
			}

			position++
		}

		err = q.AddHistory(ctx, sqlc.AddHistoryParams{
			OrderID:   ord.ID,
			Status:    row.Status,
			CreatedAt: pgtype.Timestamptz{Time: ord.CreatedAt, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("insert initial status: %w", err)
		}

		return nil
	})
	if err != nil {
		return model.Order{}, fmt.Errorf("create transaction: %w", err)
	}

	return ord, nil
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (model.Order, error) {
	ctx, done := r.operation(ctx, "get")
	defer done()

	orders, err := r.read(ctx, sqlc.ReadOrdersParams{ID: id})
	if err != nil {
		return model.Order{}, err
	}

	if len(orders) == 0 {
		return model.Order{}, repo.ErrNotFound
	}

	return orders[0], nil
}

func (r *Repo) List(ctx context.Context) ([]model.Order, error) {
	ctx, done := r.operation(ctx, "list")
	defer done()

	return r.read(ctx, sqlc.ReadOrdersParams{ListAll: true})
}

func (r *Repo) read(ctx context.Context, params sqlc.ReadOrdersParams) ([]model.Order, error) {
	rows, err := r.queries.ReadOrders(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}

	orders := make([]model.Order, 0)

	// SQL keeps each order's items together in their original positions.
	for _, row := range rows {
		if len(orders) == 0 || orders[len(orders)-1].ID != row.Order.ID {
			orders = append(orders, model.Order{
				ID:         row.Order.ID,
				Status:     model.Status(row.Order.Status),
				TotalPrice: row.Order.TotalPrice,
				CreatedAt:  row.Order.CreatedAt.UTC(),
			})
		}

		ord := &orders[len(orders)-1]
		ord.Items = append(ord.Items, model.Item{Name: row.Name, Price: row.Price, Quantity: row.Quantity})
	}

	return orders, nil
}

func (r *Repo) ChangeStatus(ctx context.Context, id uuid.UUID, from, to model.Status) error {
	ctx, done := r.operation(ctx, "change_status")
	defer done()

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)

		n, err := q.ChangeStatus(ctx, sqlc.ChangeStatusParams{
			ID:             id,
			PreviousStatus: string(from),
			NextStatus:     string(to),
		})
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}

		if n == 0 {
			return repo.ErrConflict
		}

		err = q.AddHistory(ctx, sqlc.AddHistoryParams{OrderID: id, Status: string(to)})
		if err != nil {
			return fmt.Errorf("insert status: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("status transaction: %w", err)
	}

	return nil
}

func (r *Repo) History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error) {
	ctx, done := r.operation(ctx, "history")
	defer done()

	rows, err := r.queries.History(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("read status history: %w", err)
	}

	if len(rows) == 0 {
		return nil, repo.ErrNotFound
	}

	history := make([]model.StatusChange, len(rows))
	for i, row := range rows {
		history[i] = model.StatusChange{Status: model.Status(row.Status), ChangedAt: row.ChangedAt.UTC()}
	}

	return history, nil
}
