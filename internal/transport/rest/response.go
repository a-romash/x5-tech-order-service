package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"example.com/order-service/internal/observability"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/transport/rest/orders"
)

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func handle[T any](logger *slog.Logger, status int, fn func(*http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		value, err := fn(r)
		if err != nil {
			writeError(w, r, logger, err)
			return
		}

		writeJSON(w, status, value)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	switch {
	case errors.Is(err, orders.ErrInvalidID):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid order id", Code: "INVALID_ID"})

	case errors.Is(err, orders.ErrInvalidJSON):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body", Code: "INVALID_JSON"})

	case errors.Is(err, context.DeadlineExceeded):
		writeJSON(w, http.StatusGatewayTimeout, errorResponse{Error: "request timed out", Code: "TIMEOUT"})

	case errors.Is(err, context.Canceled):
		writeJSON(w, http.StatusRequestTimeout, errorResponse{Error: "request cancelled", Code: "CANCELLED"})

	case errors.Is(err, service.ErrInvalidOrder):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid order", Code: "INVALID_ORDER"})

	case errors.Is(err, service.ErrInvalidStatus):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid status", Code: "INVALID_STATUS"})

	case errors.Is(err, service.ErrOrderNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "order not found", Code: "ORDER_NOT_FOUND"})

	case errors.Is(err, service.ErrInvalidStatusTransition):
		writeJSON(w, http.StatusConflict, errorResponse{
			Error: "status transition is not allowed",
			Code:  "INVALID_STATUS_TRANSITION",
		})

	default:
		logger.Error("request failed",
			"error", err,
			"trace_id", observability.TraceID(r.Context()),
		)

		internalError(w)
	}
}

func internalError(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error", Code: "INTERNAL_ERROR"})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		slog.Error("encode JSON response", "error", err)

		status = http.StatusInternalServerError
		body = []byte(`{"error":"internal server error","code":"INTERNAL_ERROR"}`)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(append(body, '\n'))
	if err != nil {
		slog.Error("write JSON response", "error", err)
	}
}
