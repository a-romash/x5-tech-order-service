package service

import (
	"context"
	"fmt"
	"math"
	"strings"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/observability"

	"github.com/google/uuid"
)

func (s *Service) Create(ctx context.Context, items []model.Item) (model.Order, error) {
	if len(items) == 0 {
		return model.Order{}, ErrInvalidOrder
	}

	var total int64

	for _, item := range items {
		if item.Quantity <= 0 || strings.TrimSpace(item.Name) == "" || item.Price <= 0 {
			return model.Order{}, ErrInvalidOrder
		}

		if item.Price > (math.MaxInt64-total)/item.Quantity {
			return model.Order{}, ErrInvalidOrder
		}

		total += item.Price * item.Quantity
	}

	created, err := s.repo.Create(ctx, model.Order{
		Items:      items,
		TotalPrice: total,
		Status:     model.StatusNew,
	})
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", storageError(err))
	}

	observability.OrdersCreated.Inc()
	s.receipts.Enqueue(ctx, model.Receipt{
		OrderID:    created.ID,
		TotalPrice: created.TotalPrice,
		CreatedAt:  created.CreatedAt,
	})

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (model.Order, error) {
	ord, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Order{}, fmt.Errorf("get order %s: %w", id, storageError(err))
	}

	return ord, nil
}

func (s *Service) List(ctx context.Context) ([]model.Order, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", storageError(err))
	}

	return orders, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id uuid.UUID, status model.Status) (model.Order, error) {
	switch status {
	case model.StatusNew, model.StatusProcessing, model.StatusCompleted, model.StatusCancelled:
	default:
		return model.Order{}, ErrInvalidStatus
	}

	ord, err := s.GetByID(ctx, id)
	if err != nil {
		return model.Order{}, err
	}

	err = validateTransition(ord.Status, status)
	if err != nil {
		return model.Order{}, err
	}

	err = s.repo.ChangeStatus(ctx, id, ord.Status, status)
	if err != nil {
		return model.Order{}, fmt.Errorf("update status of order %s: %w", id, storageError(err))
	}

	observability.StatusChanges.WithLabelValues(string(ord.Status), string(status)).Inc()
	ord.Status = status

	return ord, nil
}

func validateTransition(from, to model.Status) error {
	switch from {
	case model.StatusNew:
		if to == model.StatusProcessing || to == model.StatusCancelled {
			return nil
		}

	case model.StatusProcessing:
		if to == model.StatusCompleted || to == model.StatusCancelled {
			return nil
		}

	case model.StatusCompleted, model.StatusCancelled:
		return ErrInvalidStatusTransition

	default:
		return fmt.Errorf("unknown current status %q: %w", from, ErrInvalidStatusTransition)
	}

	return ErrInvalidStatusTransition
}

func (s *Service) History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error) {
	history, err := s.repo.History(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get history of order %s: %w", id, storageError(err))
	}

	return history, nil
}
