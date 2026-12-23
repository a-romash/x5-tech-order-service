package rest_test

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
	"time"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/repo"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/service/mocks"
	"example.com/order-service/internal/transport/rest"
	"example.com/order-service/internal/transport/rest/orders"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRoutes(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	id := uuid.New()
	ord := model.Order{
		ID:         id,
		TotalPrice: 1000,
		Status:     model.StatusNew,
		Items:      []model.Item{{Name: "Keyboard", Quantity: 2, Price: 500}},
	}

	db := mocks.NewMockRepository(t)
	queue := mocks.NewMockReceipts(t)

	db.EXPECT().List(mock.Anything).Return(nil, nil).Once()
	db.EXPECT().GetByID(mock.Anything, id).Return(model.Order{}, repo.ErrNotFound).Once()
	db.EXPECT().Create(mock.Anything, mock.Anything).Return(ord, nil).Once()
	queue.EXPECT().Enqueue(mock.Anything, model.Receipt{
		OrderID:    ord.ID,
		TotalPrice: ord.TotalPrice,
		CreatedAt:  ord.CreatedAt,
	}).Once()
	db.EXPECT().List(mock.Anything).Return([]model.Order{ord}, nil).Once()
	db.EXPECT().GetByID(mock.Anything, id).Return(ord, nil).Times(3)
	db.EXPECT().ChangeStatus(mock.Anything, id, model.StatusNew, model.StatusProcessing).Return(nil).Once()
	db.EXPECT().History(mock.Anything, id).Return([]model.StatusChange{{Status: model.StatusProcessing}}, nil).Once()

	orderService := service.New(db, queue)
	router := rest.NewRouter(orderService, logger)

	const ordersPath = "/api/v1/orders"

	path := ordersPath + "/" + id.String()

	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/health", "", 200, `"status":"ok"`},
		{"GET", ordersPath, "", 200, "[]"},

		{"POST", ordersPath, "{", 400, "INVALID_JSON"},
		{"POST", ordersPath, "{} {}", 400, "INVALID_JSON"},
		{"POST", ordersPath, "{}", 400, "INVALID_ORDER"},
		{"GET", ordersPath + "/x", "", 400, "INVALID_ID"},
		{"GET", path, "", 404, "ORDER_NOT_FOUND"},

		{"POST", ordersPath, `{"items":[{"name":"Keyboard","quantity":2,"price":500}]}`, 201, `"total_price":1000`},
		{"GET", ordersPath, "", 200, id.String()},
		{"GET", path, "", 200, `"status":"new"`},

		{"PATCH", path + "/status", `{"status":"unknown"}`, 400, "INVALID_STATUS"},
		{"PATCH", path + "/status", `{"status":"completed"}`, 409, "INVALID_STATUS_TRANSITION"},
		{"PATCH", path + "/status", `{"status":"processing"}`, 200, `"status":"processing"`},
		{"GET", path + "/history", "", 200, `"status":"processing"`},

		{"GET", "/swagger/doc.json", "", 200, "/api/v1/orders/{id}/history"},
		{"GET", "/swagger/index.html", "", 200, "swagger-ui"},
		{"GET", "/swagger/swagger-ui-bundle.js", "", 200, "SwaggerUIBundle"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))

			router.ServeHTTP(w, req)

			require.Equal(t, tc.status, w.Code)
			require.NotEmpty(t, w.Header().Get("X-Request-Id"))

			if !strings.HasPrefix(tc.path, "/swagger/") || tc.path == "/swagger/doc.json" {
				require.True(t, json.Valid(w.Body.Bytes()), w.Body.String())
			}

			require.Contains(t, w.Body.String(), tc.contains)
		})
	}
}

type panicService struct{ orders.Service }

func (panicService) List(context.Context) ([]model.Order, error) {
	panic("private details")
}

func TestRecovery(t *testing.T) {
	var logs bytes.Buffer

	router := rest.NewRouter(panicService{}, slog.New(slog.NewJSONHandler(&logs, nil)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	req.Header.Set("X-Request-Id", "test-id")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, 500, w.Code)
	require.JSONEq(t, `{"code":"INTERNAL_ERROR","error":"internal server error"}`, w.Body.String())

	require.Contains(t, logs.String(), "private details")
	require.Contains(t, logs.String(), `"status":500`)
	require.Contains(t, logs.String(), `"request_id":"test-id"`)
}

func TestAdminProbes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path    string
		pingErr error
		status  int
		body    string
		calls   int
	}{
		{"/system/livez", context.DeadlineExceeded, http.StatusOK, "ok\n", 0},
		{"/system/readyz", nil, http.StatusOK, "ok\n", 1},
		{"/system/readyz", context.DeadlineExceeded, http.StatusServiceUnavailable, "unavailable\n", 1},
		{"/health/live", context.DeadlineExceeded, http.StatusOK, "ok\n", 0},
		{"/health/ready", nil, http.StatusOK, "ok\n", 1},
	} {
		t.Run(tc.path+" "+http.StatusText(tc.status), func(t *testing.T) {
			t.Parallel()

			calls := 0
			ping := func(ctx context.Context) error {
				calls++
				_, ok := ctx.Deadline()
				require.True(t, ok)

				return tc.pingErr
			}

			router := rest.NewAdminRouter(http.NotFoundHandler(), ping, time.Second)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			require.Equal(t, tc.status, w.Code)
			require.Equal(t, tc.body, w.Body.String())
			require.Equal(t, tc.calls, calls)
		})
	}
}
