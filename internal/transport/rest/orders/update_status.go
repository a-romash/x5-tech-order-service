package orders

import (
	"fmt"
	"net/http"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/transport/rest/orders/dto"
)

// UpdateStatus changes the status of an existing order.
// @Summary Изменить статус заказа
// @Description Из new можно перейти в processing или cancelled, из processing в completed или cancelled.
// @Accept json
// @Produce json
// @Param id path string true "UUID заказа" Format(uuid)
// @Param input body dto.UpdateStatusInput true "Новый статус"
// @Success 200 {object} dto.Order
// @Failure 400 {object} rest.errorResponse
// @Failure 404 {object} rest.errorResponse
// @Failure 409 {object} rest.errorResponse "Переход запрещён"
// @Failure 408 {object} rest.errorResponse
// @Failure 504 {object} rest.errorResponse
// @Failure 500 {object} rest.errorResponse
// @Router /api/v1/orders/{id}/status [patch]
func (h *Handler) UpdateStatus(r *http.Request) (dto.Order, error) {
	id, err := orderID(r)
	if err != nil {
		return dto.Order{}, err
	}

	var input dto.UpdateStatusInput

	err = decodeBody(r, &input)
	if err != nil {
		return dto.Order{}, err
	}

	ord, err := h.service.UpdateStatus(r.Context(), id, model.Status(input.Status))
	if err != nil {
		return dto.Order{}, fmt.Errorf("update status: %w", err)
	}

	return dto.FromOrder(ord), nil
}
