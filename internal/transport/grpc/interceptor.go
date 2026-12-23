package grpc

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"example.com/order-service/internal/observability"
	"example.com/order-service/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func intercept(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (resp any, err error) {
	start := time.Now()

	var id string
	if ids := metadata.ValueFromIncomingContext(ctx, "x-trace-id"); len(ids) > 0 {
		id = ids[0]
	}

	ctx = observability.WithTraceID(ctx, id)
	id = observability.TraceID(ctx)

	headerErr := grpc.SetHeader(ctx, metadata.Pairs("x-trace-id", id))
	if headerErr != nil {
		slog.Warn("set trace header", "error", headerErr, "trace_id", id)
	}

	defer func() {
		if value := recover(); value != nil {
			slog.Error("rpc panic", "panic", value, "trace_id", id)

			err = status.Error(codes.Internal, "internal server error")
		} else if err != nil {
			err = rpcStatus(ctx, err).Err()
		}

		code := status.Code(err).String()
		observability.GRPCRequests.WithLabelValues(info.FullMethod, code).Inc()
		observability.GRPCDuration.WithLabelValues(info.FullMethod).Observe(time.Since(start).Seconds())

		slog.Info("rpc", "method", info.FullMethod, "status", code, "duration", time.Since(start), "trace_id", id)
	}()

	return next(ctx, req)
}

func rpcStatus(ctx context.Context, err error) *status.Status {
	switch {
	case errors.Is(err, context.Canceled):
		return status.New(codes.Canceled, "request cancelled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.New(codes.DeadlineExceeded, "request timed out")

	case errors.Is(err, service.ErrOrderNotFound):
		return status.New(codes.NotFound, "order not found")

	case errors.Is(err, service.ErrInvalidStatusTransition):
		return status.New(codes.FailedPrecondition, "status transition is not allowed")

	case errors.Is(err, service.ErrInvalidOrder):
		return status.New(codes.InvalidArgument, "invalid order")

	case errors.Is(err, service.ErrInvalidStatus):
		return status.New(codes.InvalidArgument, "invalid status")

	case errors.Is(err, errInvalidID):
		return status.New(codes.InvalidArgument, "invalid order id")

	default:
		slog.ErrorContext(ctx, "rpc failed", "error", err, "trace_id", observability.TraceID(ctx))

		return status.New(codes.Internal, "internal server error")
	}
}
