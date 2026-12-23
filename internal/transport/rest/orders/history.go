package orders

import (
	"fmt"
	"net/http"

	"example.com/order-service/internal/transport/rest/orders/dto"
)

// History returns status changes in chronological order.
// @Summary Получить историю статусов от первого к последнему
// @Produce json
// @Param id path string true "UUID заказа" Format(uuid)
// @Success 200 {array} dto.StatusChange
// @Failure 400 {object} rest.errorResponse
// @Failure 404 {object} rest.errorResponse
// @Failure 408 {object} rest.errorResponse
// @Failure 504 {object} rest.errorResponse
// @Failure 500 {object} rest.errorResponse
// @Router /api/v1/orders/{id}/history [get]
func (h *Handler) History(r *http.Request) ([]dto.StatusChange, error) {
	id, err := orderID(r)
	if err != nil {
		return nil, err
	}

	history, err := h.service.History(r.Context(), id)
	if err != nil {
		return nil, fmt.Errorf("get status history: %w", err)
	}

	result := make([]dto.StatusChange, len(history))
	for i, change := range history {
		result[i] = dto.StatusChange{Status: string(change.Status), ChangedAt: change.ChangedAt}
	}

	return result, nil
}
