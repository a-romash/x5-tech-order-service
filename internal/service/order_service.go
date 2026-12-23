package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"example.com/order-service/internal/order"
)

type OrderService struct {
	repository order.Repository
}

func NewOrderService(repository order.Repository) *OrderService {
	return &OrderService{repository: repository}
}

func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	if len(input.Items) == 0 {
		return order.Order{}, order.ErrInvalidOrder
	}

	var totalPrice int64

	for _, item := range input.Items {
		if item.Quantity <= 0 || strings.TrimSpace(item.Name) == "" || item.Price <= 0 {
			return order.Order{}, order.ErrInvalidOrder
		}

		if item.Price > (math.MaxInt64-totalPrice)/int64(item.Quantity) {
			return order.Order{}, order.ErrInvalidOrder
		}

		totalPrice += item.Price * int64(item.Quantity)
	}

	now := time.Now().UTC()
	newOrder := order.Order{
		Items:      input.Items,
		TotalPrice: totalPrice,
		Status:     order.StatusNew,
		CreatedAt:  now,
		History: []order.StatusChange{
			{
				Status:    order.StatusNew,
				ChangedAt: now,
			},
		},
	}

	created, err := s.repository.Create(ctx, newOrder)
	if err != nil {
		return order.Order{}, fmt.Errorf("create order: %w", err)
	}

	return created, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	ord, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, fmt.Errorf("get order %d: %w", id, err)
	}

	return ord, nil
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	orders, err := s.repository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return orders, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	updated, err := s.repository.Update(ctx, id, func(ord *order.Order) error {
		if err := order.ValidateStatusAndMove(ord.Status, status); err != nil {
			return fmt.Errorf("transition from %q to %q: %w", ord.Status, status, err)
		}

		ord.Status = status
		ord.History = append(ord.History, order.StatusChange{
			Status:    status,
			ChangedAt: time.Now().UTC(),
		})

		return nil
	})
	if err != nil {
		return order.Order{}, fmt.Errorf("update status of order %d: %w", id, err)
	}

	return updated, nil
}

func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	ord, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get history of order %d: %w", id, err)
	}

	return ord.History, nil
}
