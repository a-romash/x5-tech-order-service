package model

import (
	"time"

	"github.com/google/uuid"
)

type Receipt struct {
	OrderID    uuid.UUID
	TotalPrice int64
	CreatedAt  time.Time
}
