package orders

import (
	"fmt"
	"net/http"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/transport/rest/orders/dto"
)

// Create validates the request and creates an order.
// @Summary Создать заказ
// @Accept json
// @Produce json
// @Param input body dto.CreateOrderInput true "Укажите хотя бы одну позицию с положительной ценой и количеством"
// @Success 201 {object} dto.Order
// @Failure 400 {object} rest.errorResponse
// @Failure 408 {object} rest.errorResponse
// @Failure 504 {object} rest.errorResponse
// @Failure 500 {object} rest.errorResponse
// @Router /api/v1/orders [post]
func (h *Handler) Create(r *http.Request) (dto.Order, error) {
	var input dto.CreateOrderInput

	err := decodeBody(r, &input)
	if err != nil {
		return dto.Order{}, err
	}

	items := make([]model.Item, len(input.Items))
	for i, item := range input.Items {
		items[i] = model.Item(item)
	}

	ord, err := h.service.Create(r.Context(), items)
	if err != nil {
		return dto.Order{}, fmt.Errorf("create order: %w", err)
	}

	return dto.FromOrder(ord), nil
}
