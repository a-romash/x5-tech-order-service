package memory

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"

	"github.com/google/uuid"
)

type record struct {
	order   model.Order
	history []model.StatusChange
}

type Repo struct {
	mu      sync.RWMutex
	records map[uuid.UUID]*record
	ids     []uuid.UUID
}

func New() *Repo {
	return &Repo{records: make(map[uuid.UUID]*record)}
}

func (r *Repo) Create(ctx context.Context, ord model.Order) (model.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	err := ctx.Err()
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", err)
	}

	ord.ID = uuid.New()
	ord.CreatedAt = time.Now().UTC()

	r.records[ord.ID] = &record{
		order:   clone(ord),
		history: []model.StatusChange{{Status: ord.Status, ChangedAt: ord.CreatedAt}},
	}
	r.ids = append(r.ids, ord.ID)

	return ord, nil
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	err := ctx.Err()
	if err != nil {
		return model.Order{}, fmt.Errorf("get order: %w", err)
	}

	rec, ok := r.records[id]
	if !ok {
		return model.Order{}, repo.ErrNotFound
	}

	return clone(rec.order), nil
}

func (r *Repo) List(ctx context.Context) ([]model.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	orders := make([]model.Order, len(r.ids))
	for i, id := range r.ids {
		orders[i] = clone(r.records[id].order)
	}

	return orders, nil
}

func (r *Repo) ChangeStatus(ctx context.Context, id uuid.UUID, from, to model.Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("change status: %w", err)
	}

	rec, ok := r.records[id]
	if !ok || rec.order.Status != from {
		return repo.ErrConflict
	}

	rec.order.Status = to
	rec.history = append(rec.history, model.StatusChange{Status: to, ChangedAt: time.Now().UTC()})

	return nil
}

func (r *Repo) History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	rec, ok := r.records[id]
	if !ok {
		return nil, repo.ErrNotFound
	}

	return slices.Clone(rec.history), nil
}

func clone(ord model.Order) model.Order {
	ord.Items = slices.Clone(ord.Items)

	return ord
}
