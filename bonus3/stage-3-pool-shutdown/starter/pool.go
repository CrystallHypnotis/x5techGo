package workerpool

import (
	"context"
	"errors"
	"sync"
)

var ErrPoolClosed = errors.New("workerpool: pool closed")

// Pool выполняет задачи фиксированным числом воркеров.
// Создавайте пул через New; нулевое значение использовать не требуется.
type Pool struct {
	jobs       chan func()
	stopping   chan struct{}
	done       chan struct{}
	mut        sync.Mutex
	workers    sync.WaitGroup
	submitters sync.WaitGroup
}

func New(workers, queue int) *Pool {
	// TODO: создайте пул согласно контракту в README.
	if workers < 1 {
		workers = 1
	}
	if queue < 0 {
		queue = 0
	}

	pool := &Pool{
		jobs:     make(chan func(), queue),
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}

	pool.workers.Add(workers)
	for range workers {
		go func() {
			defer pool.workers.Done()
			for task := range pool.jobs {
				task()
			}
		}()
	}
	return pool
}

func (pool *Pool) Submit(task func()) error {
	// TODO: реализуйте приём задачи.
	pool.mut.Lock()
	select {
	case <-pool.stopping:
		pool.mut.Unlock()
		return ErrPoolClosed
	default:
		pool.submitters.Add(1)
		defer pool.submitters.Done()
		pool.mut.Unlock()
	}

	select {
	case pool.jobs <- task:
		return nil
	case <-pool.stopping:
		return ErrPoolClosed
	}

}

func (pool *Pool) Shutdown(ctx context.Context) error {
	// TODO: реализуйте остановку и ожидание завершения.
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
