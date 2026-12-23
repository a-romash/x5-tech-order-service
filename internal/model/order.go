package model

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

type Item struct {
	Name     string
	Quantity int64
	Price    int64
}

type StatusChange struct {
	Status    Status
	ChangedAt time.Time
}

type Order struct {
	ID         uuid.UUID
	Items      []Item
	TotalPrice int64
	Status     Status
	CreatedAt  time.Time
}
