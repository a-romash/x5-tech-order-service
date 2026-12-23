package observability

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	OrdersCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "orders_created_total",
		Help: "Committed orders.",
	})
	StatusChanges = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "order_status_changes_total",
		Help: "Committed transitions.",
	}, []string{"from", "to"})

	HTTPRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "REST requests.",
	}, []string{"method", "route", "code"})
	HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "http_request_duration_seconds",
		Help: "REST latency.",
	}, []string{"method", "route"})
	HTTPActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "http_requests_in_flight",
		Help: "Active REST requests.",
	})

	GRPCRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_requests_total",
		Help: "Unary RPC calls.",
	}, []string{"method", "code"})
	GRPCDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "grpc_request_duration_seconds",
		Help: "Unary RPC latency.",
	}, []string{"method"})

	DBTime = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "db_operation_duration_seconds",
		Help: "Database operation latency including transactions.",
	}, []string{"operation"})
	QueueSize = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "worker_queue_size",
		Help: "Tasks waiting for a worker.",
	})
	Tasks = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "worker_tasks_total",
		Help: "Task outcomes.",
	}, []string{"result"})
	TaskTime = promauto.NewHistogram(prometheus.HistogramOpts{
		Name: "worker_task_duration_seconds",
		Help: "Task processing latency.",
	})
)

func MetricsHandler(open, inUse func() float64) http.Handler {
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_connections_open",
			Help: "Open PostgreSQL connections.",
		}, open),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_connections_in_use",
			Help: "Acquired PostgreSQL connections.",
		}, inUse),
	)

	gatherers := prometheus.Gatherers{prometheus.DefaultGatherer, registry}

	return promhttp.HandlerFor(gatherers, promhttp.HandlerOpts{})
}
