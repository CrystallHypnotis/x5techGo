package pool

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrWorkers = errors.New("workers must be positive")
	ErrQueue   = errors.New("queue size must not be negative")
	ErrHandler = errors.New("handler must not be nil")
)

type Order struct{ ID int }
type Result struct {
	OrderID      int
	Confirmation string
	Err          error
}
type Handler func(context.Context, Order) (string, error)

func worker(ctx context.Context, handle Handler, jobs <-chan Order, out chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case order, ok := <-jobs:
			if !ok {
				return
			}
			confirmation, err := handle(ctx, order)
			result := Result{
				OrderID:      order.ID,
				Confirmation: confirmation,
				Err:          err,
			}
			select {
			case out <- result:
				continue
			case <-ctx.Done():
				return
			}
		}
	}
}

// Run возвращает результаты в порядке завершения. Ошибка отдельного заказа
// остаётся в Result.Err; отмена всей обработки возвращается вторым значением.
// handle обязан сам реагировать на ctx: пул не может прервать чужую функцию.
func Run(ctx context.Context, workers, queueSize int, orders []Order, handle Handler) ([]Result, error) {
	if workers <= 0 {
		return nil, ErrWorkers
	}
	if queueSize < 0 {
		return nil, ErrQueue
	}
	if handle == nil {
		return nil, ErrHandler
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// TODO A: jobs с буфером queueSize, workers работников, поставщик и сбор результатов.
	// Для ожиданий добавьте выход по ctx.Done(). Дождитесь всех своих горутин.
	jobs := make(chan Order, queueSize)
	resultsChan := make(chan Result, workers)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, order := range orders {
			select {
			case <-ctx.Done():
				return
			case jobs <- order:
				continue
			}
		}
	}()

	for range workers {
		wg.Add(1)
		go worker(ctx, handle, jobs, resultsChan, &wg)
	}
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var results []Result
	for result := range resultsChan {
		results = append(results, result)
	}

	return results, ctx.Err()
}
