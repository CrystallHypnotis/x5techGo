package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"example.com/order-service/internal/order"
)

type Notifyer struct {
	jobs       chan order.Order
	stopping   chan struct{}
	done       chan struct{}
	mut        sync.Mutex
	workers    sync.WaitGroup
	submitters sync.WaitGroup
	logger     *slog.Logger
}

func New(workers, queue int, logger *slog.Logger) *Notifyer {
	if workers < 1 {
		workers = 1
	}
	if queue < 0 {
		queue = 0
	}
	if logger == nil {
		logger = slog.Default()
	}

	pool := &Notifyer{
		jobs:     make(chan order.Order, queue),
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}

	pool.workers.Add(workers)
	for workerID := range workers {
		go func(workerID int) {
			defer pool.workers.Done()
			for task := range pool.jobs {
				time.Sleep(500 * time.Millisecond)
				logger.Info("notified order", "order_id", task.ID, "worker_id", workerID)
			}
		}(workerID)
	}
	return pool
}

func (pool *Notifyer) Enqueue(ctx context.Context, value order.Order) error {
	pool.mut.Lock()
	select {
	case <-pool.stopping:
		pool.mut.Unlock()
		return ErrNotifyerClosed
	case <-ctx.Done():
		pool.mut.Unlock()
		return ctx.Err()
	default:
		pool.submitters.Add(1)
		defer pool.submitters.Done()
		pool.mut.Unlock()
	}

	select {
	case pool.jobs <- value:
		return nil
	case <-pool.stopping:
		return ErrNotifyerClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
		return ErrNotifyerQueueFull
	}

}

func (pool *Notifyer) Shutdown(ctx context.Context) error {
	pool.mut.Lock()
	select {
	case <-pool.stopping:
	default:
		close(pool.stopping)
		go func() {
			pool.submitters.Wait()
			close(pool.jobs)
			pool.workers.Wait()
			close(pool.done)
		}()
	}
	pool.mut.Unlock()

	select {
	case <-pool.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
