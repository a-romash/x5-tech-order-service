package worker_test

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"example.com/order-service/internal/observability"
	"example.com/order-service/internal/worker"

	"github.com/stretchr/testify/require"
)

func TestBoundedQueueAndDrain(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var count atomic.Int32

	type execution struct {
		id    int
		trace string
	}

	started := make(chan execution, 4)
	release := make(chan struct{})
	pool := worker.New(ctx, 2, 1)
	task := func(ctx context.Context, workerID int) error {
		started <- execution{id: workerID, trace: observability.TraceID(ctx)}

		select {
		case <-release:
			count.Add(1)
			return nil

		case <-ctx.Done():
			return context.Canceled
		}
	}

	var ids []int

	request := observability.WithTraceID(ctx, "example")
	for range 2 {
		require.True(t, pool.Enqueue(request, task))

		select {
		case task := <-started:
			require.Equal(t, "example", task.trace)

			ids = append(ids, task.id)

		case <-ctx.Done():
			t.Fatal("worker never started")
		}
	}

	require.ElementsMatch(t, []int{1, 2}, ids)

	// Both workers are blocked. Only one more task fits.
	require.True(t, pool.Enqueue(request, task))
	require.False(t, pool.Enqueue(request, task))
	close(release)

	require.NoError(t, pool.Shutdown(ctx))
	require.Equal(t, int32(3), count.Load())
	require.False(t, pool.Enqueue(request, task))
	require.NoError(t, pool.Shutdown(ctx))
}

func TestWorkerCancellation(t *testing.T) {
	for _, mode := range []string{"parent", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			parent, cancel := context.WithCancel(context.Background())
			defer cancel()

			timeout, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()

			started := make(chan struct{})
			exited := make(chan struct{})
			pool := worker.New(parent, 1, 1)
			pool.Enqueue(parent, func(ctx context.Context, _ int) error {
				close(started)
				<-ctx.Done()
				close(exited)

				return context.Canceled
			})

			select {
			case <-started:
			case <-timeout.Done():
				t.Fatal("worker never started")
			}

			if mode == "parent" {
				cancel()
			} else {
				expired, done := context.WithDeadline(context.Background(), time.Now())
				defer done()

				require.ErrorIs(t, pool.Shutdown(expired), context.DeadlineExceeded)
			}

			require.NoError(t, pool.Shutdown(timeout))

			select {
			case <-exited:
			default:
				t.Fatal("shutdown returned before worker exited")
			}
		})
	}
}

func TestTaskFailureDoesNotStopWorker(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool := worker.New(ctx, 1, 3)
	require.True(t, pool.Enqueue(ctx, func(context.Context, int) error { return io.ErrUnexpectedEOF }))
	require.True(t, pool.Enqueue(ctx, func(context.Context, int) error { panic("failed task") }))

	finished := make(chan struct{})

	require.True(t, pool.Enqueue(ctx, func(context.Context, int) error {
		close(finished)

		return nil
	}))

	require.NoError(t, pool.Shutdown(ctx))

	select {
	case <-finished:
	default:
		t.Fatal("last task was not executed")
	}
}
