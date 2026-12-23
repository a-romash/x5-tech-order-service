package rest_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/transport/rest"
	"example.com/order-service/internal/transport/rest/orders"

	"github.com/stretchr/testify/require"
)

type invalidTimeService struct {
	orders.Service
}

func (invalidTimeService) List(context.Context) ([]model.Order, error) {
	var ord model.Order

	// JSON timestamps require a four-digit year.
	ord.CreatedAt = time.Date(10000, time.January, 1, 0, 0, 0, 0, time.UTC)

	return []model.Order{ord}, nil
}

func TestWriteJSONEncodingFailure(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := rest.NewRouter(invalidTimeService{Service: nil}, logger)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	require.JSONEq(t, `{"error":"internal server error","code":"INTERNAL_ERROR"}`, w.Body.String())
}
