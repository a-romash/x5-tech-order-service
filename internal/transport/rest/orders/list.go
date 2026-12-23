package orders

import (
	"fmt"
	"net/http"

	"example.com/order-service/internal/transport/rest/orders/dto"
)

// List returns all orders in creation order.
// @Summary Получить все заказы
// @Produce json
// @Success 200 {array} dto.Order
// @Failure 408 {object} rest.errorResponse
// @Failure 504 {object} rest.errorResponse
// @Failure 500 {object} rest.errorResponse
// @Router /api/v1/orders [get]
func (h *Handler) List(r *http.Request) ([]dto.Order, error) {
	orders, err := h.service.List(r.Context())
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	result := make([]dto.Order, len(orders))
	for i, ord := range orders {
		result[i] = dto.FromOrder(ord)
	}

	return result, nil
}
