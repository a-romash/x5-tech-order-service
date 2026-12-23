package orders

import (
	"fmt"
	"net/http"

	"example.com/order-service/internal/transport/rest/orders/dto"
)

// Get returns an order by UUID.
// @Summary Получить заказ
// @Produce json
// @Param id path string true "UUID заказа" Format(uuid)
// @Success 200 {object} dto.Order
// @Failure 400 {object} rest.errorResponse
// @Failure 404 {object} rest.errorResponse
// @Failure 408 {object} rest.errorResponse
// @Failure 504 {object} rest.errorResponse
// @Failure 500 {object} rest.errorResponse
// @Router /api/v1/orders/{id} [get]
func (h *Handler) Get(r *http.Request) (dto.Order, error) {
	id, err := orderID(r)
	if err != nil {
		return dto.Order{}, err
	}

	ord, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		return dto.Order{}, fmt.Errorf("get order: %w", err)
	}

	return dto.FromOrder(ord), nil
}
