package processor

import (
	"context"
	"sync"
	"time"
)

// ProcessFiles запускает обработчик и сразу возвращает два канала.
// results передаёт результаты; done закрывается после выхода раздатчика и работников.
// После отмены получатель может перестать читать results, но должен дождаться done.
func ProcessFiles(ctx context.Context, paths []string, workers int, lineDelay time.Duration) (<-chan Result, <-chan struct{}) {
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan string)
	results := make(chan Result)
	done := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, path := range paths {
			// TODO 2: дайте раздатчику выйти, если контекст отменили.
			select {
			case <-ctx.Done():
				return
			case jobs <- path:
				continue
			}
		}
	}()

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// TODO 2: работник должен замечать отмену и при ожидании задания.
			// TODO 2: не начинайте новый файл, если отмена уже известна.
			// TODO 2: получатель после отмены может больше не читать results.
			for {
				select {
				case <-ctx.Done():
					return
				case path, ok := <-jobs:
					if !ok {
						return
					}
					if ctx.Err() != nil {
						return
					}
					result := analyzeFile(ctx, path, lineDelay)
					select {
					case <-ctx.Done():
						return
					case results <- result:
						continue
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
		close(done)
	}()
	return results, done
}
