package service

import (
	"context"
	"errors"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, ord model.Order) (model.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Order, error)
	List(ctx context.Context) ([]model.Order, error)
	ChangeStatus(ctx context.Context, id uuid.UUID, from, to model.Status) error
	History(ctx context.Context, id uuid.UUID) ([]model.StatusChange, error)
}

type Receipts interface {
	Enqueue(ctx context.Context, receipt model.Receipt)
}

type Service struct {
	repo     Repository
	receipts Receipts
}

func New(r Repository, receipts Receipts) *Service {
	return &Service{repo: r, receipts: receipts}
}

func storageError(err error) error {
	switch {
	case errors.Is(err, repo.ErrNotFound):
		return ErrOrderNotFound

	case errors.Is(err, repo.ErrConflict):
		return ErrInvalidStatusTransition

	default:
		return err
	}
}
