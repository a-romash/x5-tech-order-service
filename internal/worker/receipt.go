package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"example.com/order-service/internal/model"
	"example.com/order-service/internal/observability"
)

type ReceiptQueue struct {
	Pool *Pool
}

func (q ReceiptQueue) Enqueue(ctx context.Context, receipt model.Receipt) {
	accepted := q.Pool.Enqueue(ctx, func(workerCtx context.Context, workerID int) error {
		return SendReceipt(workerCtx, workerID, receipt)
	})
	if !accepted {
		slog.WarnContext(ctx, "receipt skipped", "order_id", receipt.OrderID, "trace_id", observability.TraceID(ctx))
	}
}

func SendReceipt(ctx context.Context, workerID int, receipt model.Receipt) error {
	const delay = 100 * time.Millisecond

	logger := slog.With(
		"worker_id", workerID,
		"order_id", receipt.OrderID,
		"trace_id", observability.TraceID(ctx),
	)

	select {
	case <-ctx.Done():
		logger.WarnContext(ctx, "receipt cancelled", "error", ctx.Err())

		return fmt.Errorf("send receipt for order %s: %w", receipt.OrderID, ctx.Err())

	case <-time.After(delay):
		logger.InfoContext(ctx, "receipt sent (simulation)",
			"total_price", receipt.TotalPrice,
			"created_at", receipt.CreatedAt,
		)

		return nil
	}
}
