package app

import (
	"net/http"
	"time"

	"example.com/order-service/internal/observability"
	"example.com/order-service/internal/transport/rest"

	"github.com/jackc/pgx/v5/pgxpool"
)

func adminRouter(db *pgxpool.Pool, timeout time.Duration) http.Handler {
	metrics := observability.MetricsHandler(
		func() float64 { return float64(db.Stat().TotalConns()) },
		func() float64 { return float64(db.Stat().AcquiredConns()) },
	)

	return rest.NewAdminRouter(metrics, db.Ping, timeout)
}
