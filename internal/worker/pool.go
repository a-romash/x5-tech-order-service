package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"example.com/order-service/internal/observability"
)

type Task func(ctx context.Context, workerID int) error

type job struct {
	task    Task
	traceID string
}

type Pool struct {
	mu     sync.RWMutex
	closed bool
	queue  chan job
	done   chan struct{}
	cancel context.CancelFunc
}

func New(parent context.Context, count, size int) *Pool {
	ctx, cancel := context.WithCancel(parent)
	p := &Pool{queue: make(chan job, size), done: make(chan struct{}), cancel: cancel}

	var wg sync.WaitGroup
	wg.Add(count)

	for i := range count {
		go func() {
			defer wg.Done()

			p.run(ctx, i+1)
		}()
	}

	go func() {
		wg.Wait()
		p.stopAccepting()

		for range p.queue {
			observability.QueueSize.Dec()
			observability.Tasks.WithLabelValues("cancelled").Inc()
		}

		close(p.done)
	}()

	return p
}

// Enqueue returns false if the pool is closed or the queue is full.
func (p *Pool) Enqueue(ctx context.Context, task Task) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.closed {
		select {
		case p.queue <- job{task: task, traceID: observability.TraceID(ctx)}:
			observability.QueueSize.Inc()

			return true

		default:
		}
	}

	observability.Tasks.WithLabelValues("dropped").Inc()

	return false
}

// Shutdown stops producers first and drains pending tasks until the deadline.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.stopAccepting()
	defer p.cancel()

	select {
	case <-p.done:
		return nil

	case <-ctx.Done():
		return fmt.Errorf("drain tasks: %w", ctx.Err())
	}
}

func (p *Pool) run(ctx context.Context, workerID int) {
	for {
		select {
		case <-ctx.Done():
			return

		case job, ok := <-p.queue:
			if !ok {
				return
			}

			observability.QueueSize.Dec()

			if ctx.Err() != nil {
				observability.Tasks.WithLabelValues("cancelled").Inc()
				return
			}

			execute(observability.WithTraceID(ctx, job.traceID), workerID, job.task)
		}
	}
}

func execute(ctx context.Context, workerID int, task Task) {
	start := time.Now()
	result := "success"

	defer func() {
		if value := recover(); value != nil {
			result = "failed"

			slog.ErrorContext(ctx, "task panicked", "panic", value,
				"worker_id", workerID,
				"trace_id", observability.TraceID(ctx),
			)
		}

		observability.TaskTime.Observe(time.Since(start).Seconds())
		observability.Tasks.WithLabelValues(result).Inc()
	}()

	err := task(ctx, workerID)
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		result = "cancelled"

	default:
		result = "failed"

		slog.ErrorContext(ctx, "task failed", "error", err,
			"worker_id", workerID,
			"trace_id", observability.TraceID(ctx),
		)
	}
}

func (p *Pool) stopAccepting() {
	p.mu.Lock()

	if !p.closed {
		p.closed = true
		close(p.queue)
	}

	p.mu.Unlock()
}
