package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/order-service/internal/handler"
	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"

	"github.com/stretchr/testify/require"
)

func TestRoutes(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	orderService := service.NewOrderService(memory.NewOrderRepository())
	router := handler.NewRouter(orderService, logger)

	const orders = "/api/v1/orders"

	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/health", "", 200, `"status":"ok"`},
		{"GET", orders, "", 200, "[]"},

		{"POST", orders, "{", 400, "INVALID_JSON"},
		{"POST", orders, "{} {}", 400, "INVALID_JSON"},
		{"POST", orders, "{}", 400, "INVALID_ORDER"},
		{"GET", orders + "/x", "", 400, "INVALID_ID"},
		{"GET", orders + "/1", "", 404, "ORDER_NOT_FOUND"},

		{"POST", orders, `{"items":[{"name":"Keyboard","quantity":2,"price":500}]}`, 201, `"total_price":1000`},
		{"GET", orders, "", 200, `[{"id":1`},
		{"GET", orders + "/1", "", 200, `"status":"new"`},

		{"PATCH", orders + "/1/status", `{"status":"unknown"}`, 400, "INVALID_STATUS"},
		{"PATCH", orders + "/1/status", `{"status":"completed"}`, 409, "INVALID_STATUS_TRANSITION"},
		{"PATCH", orders + "/1/status", `{"status":"processing"}`, 200, `"status":"processing"`},
		{"GET", orders + "/1/history", "", 200, `"status":"processing"`},

		{"GET", "/swagger/doc.json", "", 200, "/api/v1/orders/{id}/history"},
		{"GET", "/swagger/index.html", "", 200, "swagger-ui"},
		{"GET", "/swagger/swagger-ui-bundle.js", "", 200, "SwaggerUIBundle"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))

			router.ServeHTTP(w, req)

			require.Equal(t, tc.status, w.Code)
			require.NotEmpty(t, w.Header().Get("X-Request-ID"))

			if !strings.HasPrefix(tc.path, "/swagger/") || tc.path == "/swagger/doc.json" {
				require.True(t, json.Valid(w.Body.Bytes()), w.Body.String())
			}

			require.Contains(t, w.Body.String(), tc.contains)
		})
	}
}

type panicService struct{ handler.OrderService }

func (panicService) List(context.Context) ([]order.Order, error) {
	panic("private details")
}

func TestRecovery(t *testing.T) {
	var logs bytes.Buffer
	router := handler.NewRouter(panicService{}, slog.New(slog.NewJSONHandler(&logs, nil)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	req.Header.Set("X-Request-ID", "test-id")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, 500, w.Code)
	require.JSONEq(t, `{"code":"INTERNAL_ERROR","error":"internal server error"}`, w.Body.String())

	require.Contains(t, logs.String(), "private details")
	require.Contains(t, logs.String(), `"status":500`)
	require.Contains(t, logs.String(), `"request_id":"test-id"`)
}
