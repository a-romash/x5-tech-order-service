package observability

import (
	"context"

	"github.com/google/uuid"
)

type traceKey struct{}

func WithTraceID(ctx context.Context, id string) context.Context {
	if id == "" || len(id) > 128 {
		id = uuid.NewString()
	}

	return context.WithValue(ctx, traceKey{}, id)
}

func TraceID(ctx context.Context) string {
	id, _ := ctx.Value(traceKey{}).(string)
	return id
}
