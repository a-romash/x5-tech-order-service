package rest

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"example.com/order-service/internal/observability"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func traceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Trace-Id")
		if id == "" {
			id = r.Header.Get("X-Request-Id")
		}

		ctx := observability.WithTraceID(r.Context(), id)

		w.Header().Set("X-Trace-Id", observability.TraceID(ctx))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestLoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			id := observability.TraceID(r.Context())
			w.Header().Set("X-Request-Id", id)
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			observability.HTTPActive.Inc()
			defer observability.HTTPActive.Dec()

			next.ServeHTTP(ww, r)

			route := chi.RouteContext(r.Context()).RoutePattern()
			method := r.Method

			if route == "" || ww.Status() == http.StatusMethodNotAllowed {
				route = "unmatched"
				method = "other"
			}

			observability.HTTPRequests.WithLabelValues(method, route, strconv.Itoa(ww.Status())).Inc()
			observability.HTTPDuration.WithLabelValues(method, route).Observe(time.Since(start).Seconds())

			logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration", time.Since(start),
				"request_id", id,
				"trace_id", id,
			)
		})
	}
}

func recoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func(ctx context.Context) {
				if value := recover(); value != nil {
					logger.ErrorContext(ctx, "panic",
						"panic", value,
						"trace_id", observability.TraceID(ctx),
					)

					if ww, ok := w.(middleware.WrapResponseWriter); ok && ww.Status() != 0 {
						return
					}

					internalError(w)
				}
			}(r.Context())

			next.ServeHTTP(w, r)
		})
	}
}
