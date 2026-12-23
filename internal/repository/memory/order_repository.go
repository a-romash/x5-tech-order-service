package memory

import (
	"context"
	"slices"
	"sync"

	"example.com/order-service/internal/order"
)

type OrderRepository struct {
	items  []order.Order
	nextID int64

	mu sync.RWMutex
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		items:  make([]order.Order, 0),
		nextID: 1,
	}
}

func (r *OrderRepository) Create(_ context.Context, value order.Order) (order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	newOrder := value
	newOrder.ID = r.nextID
	r.nextID++
	r.items = append(r.items, cloneOrder(newOrder))

	return newOrder, nil
}

func (r *OrderRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, ord := range r.items {
		if ord.ID == id {
			return cloneOrder(ord), nil
		}
	}

	return order.Order{}, order.ErrOrderNotFound
}

func (r *OrderRepository) List(_ context.Context) ([]order.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]order.Order, len(r.items))
	for i, ord := range r.items {
		items[i] = cloneOrder(ord)
	}

	return items, nil
}

func (r *OrderRepository) Update(_ context.Context, id int64, change func(*order.Order) error) (order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, ord := range r.items {
		if ord.ID == id {
			updated := cloneOrder(ord)
			if err := change(&updated); err != nil {
				return order.Order{}, err
			}

			r.items[i] = cloneOrder(updated)

			return updated, nil
		}
	}

	return order.Order{}, order.ErrOrderNotFound
}

func cloneOrder(ord order.Order) order.Order {
	ord.Items = slices.Clone(ord.Items)
	ord.History = slices.Clone(ord.History)

	return ord
}
