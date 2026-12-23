package order

import (
	"fmt"
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

func ValidateStatus(status Status) error {
	if status != StatusNew &&
		status != StatusProcessing &&
		status != StatusCompleted &&
		status != StatusCancelled {
		return ErrInvalidStatus
	}

	return nil
}

func ValidateStatusAndMove(from, to Status) error {
	err := ValidateStatus(to)
	if err != nil {
		return err
	}

	switch from {
	case StatusNew:
		if to != StatusProcessing && to != StatusCancelled {
			return ErrInvalidStatusTransition
		}

	case StatusProcessing:
		if to != StatusCompleted && to != StatusCancelled {
			return ErrInvalidStatusTransition
		}

	case StatusCompleted, StatusCancelled:
		return ErrInvalidStatusTransition

	default:
		return fmt.Errorf("unknown current status %q: %w", from, ErrInvalidStatusTransition)
	}

	return nil
}

type Item struct {
	Name     string `json:"name" example:"Keyboard" minLength:"1" validate:"required"`
	Quantity int    `json:"quantity" example:"2" minimum:"1" validate:"required"`
	Price    int64  `json:"price" example:"500" minimum:"1" validate:"required"`
}

type StatusChange struct {
	Status    Status    `json:"status"`
	ChangedAt time.Time `json:"changed_at"`
}

type Order struct {
	ID         int64          `json:"id"`
	Items      []Item         `json:"items"`
	TotalPrice int64          `json:"total_price"`
	Status     Status         `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	History    []StatusChange `json:"-"`
}

type CreateOrderInput struct {
	Items []Item `json:"items" validate:"required"`
}

type UpdateStatusInput struct {
	Status Status `json:"status" example:"processing" validate:"required"`
}
