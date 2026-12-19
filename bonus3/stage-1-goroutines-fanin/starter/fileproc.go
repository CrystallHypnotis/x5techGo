package fileproc

import "sync"

// Stat — статистика одного файла. Err содержит ошибку его обработки.
type Stat struct {
	Path  string
	Lines int
	Words int
	Err   error
}

// countFile считает строки и слова в одном файле.
func countFile(path string) Stat {
	// TODO: реализуйте обработку файла по условиям этапа.

	panic("TODO")
}

// Process обрабатывает файлы фиксированным числом воркеров.
func Process(paths []string, workers int) []Stat {
	// TODO: реализуйте требования этапа.
	//
	if workers <= 0 {
		workers = 1
	}

	jobs := make(chan string)
	results := make(chan Stat, workers)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, path := range paths {
			jobs <- path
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

}

// Total суммирует счётчики успешных файлов и отдельно считает ошибки.
func Total(stats []Stat) (lines, words, failed int) {
	// TODO: реализуйте сводку.
	panic("TODO")
}
