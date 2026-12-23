package dto

import (
	"time"

	"example.com/order-service/internal/model"
)

type Item struct {
	Name     string `json:"name" example:"Keyboard" minLength:"1" validate:"required"`
	Quantity int64  `json:"quantity" example:"2" minimum:"1" validate:"required"`
	Price    int64  `json:"price" example:"500" minimum:"1" validate:"required"`
}

type Order struct {
	ID         string    `json:"id" format:"uuid"`
	Items      []Item    `json:"items"`
	TotalPrice int64     `json:"total_price"`
	Status     string    `json:"status" enums:"new,processing,completed,cancelled"`
	CreatedAt  time.Time `json:"created_at"`
}

type StatusChange struct {
	Status    string    `json:"status"`
	ChangedAt time.Time `json:"changed_at"`
}

type CreateOrderInput struct {
	Items []Item `json:"items" validate:"required"`
}

type UpdateStatusInput struct {
	Status string `json:"status" example:"processing" validate:"required" enums:"new,processing,completed,cancelled"`
}

func FromOrder(ord model.Order) Order {
	items := make([]Item, len(ord.Items))
	for i, item := range ord.Items {
		items[i] = Item(item)
	}

	return Order{
		ID:         ord.ID.String(),
		Items:      items,
		TotalPrice: ord.TotalPrice,
		Status:     string(ord.Status),
		CreatedAt:  ord.CreatedAt,
	}
}
