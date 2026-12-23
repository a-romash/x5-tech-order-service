package rest

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	_ "example.com/order-service/api/swagger" // Register the generated OpenAPI document.
	"example.com/order-service/internal/transport/rest/health"
	"example.com/order-service/internal/transport/rest/orders"
	"example.com/order-service/internal/transport/rest/system"

	"github.com/go-chi/chi/v5"
	swagger "github.com/swaggo/http-swagger/v2"
)

func NewRouter(service orders.Service, logger *slog.Logger) http.Handler {
	h := orders.New(service)
	router := chi.NewRouter()

	router.Use(traceMiddleware)
	router.Use(requestLoggingMiddleware(logger))
	router.Use(recoveryMiddleware(logger))
	router.Get("/swagger/*", swagger.Handler())
	router.Get("/health", handle(logger, http.StatusOK, health.Check))

	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "route not found", Code: "NOT_FOUND"})
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
			Error: "method not allowed",
			Code:  "METHOD_NOT_ALLOWED",
		})
	})

	router.Route("/api/v1/orders", func(r chi.Router) {
		r.Post("/", handle(logger, http.StatusCreated, h.Create))
		r.Get("/", handle(logger, http.StatusOK, h.List))
		r.Get("/{id}", handle(logger, http.StatusOK, h.Get))
		r.Patch("/{id}/status", handle(logger, http.StatusOK, h.UpdateStatus))
		r.Get("/{id}/history", handle(logger, http.StatusOK, h.History))
	})

	return router
}

func NewAdminRouter(metrics http.Handler, ping func(context.Context) error, timeout time.Duration) http.Handler {
	mux := http.NewServeMux()
	ready := system.Readyz(ping, timeout)

	mux.Handle("GET /metrics", metrics)
	mux.HandleFunc("GET /system/livez", system.Livez)
	mux.HandleFunc("GET /system/readyz", ready)

	// Keep the original probe URLs for existing deployments.
	mux.HandleFunc("GET /health/live", system.Livez)
	mux.HandleFunc("GET /health/ready", ready)

	return mux
}
