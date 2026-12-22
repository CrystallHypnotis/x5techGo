package fileproc

import (
	"bufio"
	"cmp"
	"context"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

// Stat — статистика одного файла. Err содержит ошибку его обработки.
type Stat struct {
	Path  string
	Lines int
	Words int
	Err   error
}

// countFile считает строки и слова в одном файле.
func countFile(ctx context.Context, path string) Stat {
	// TODO: реализуйте обработку файла по условиям этапа.
	stat := Stat{Path: path}
	file, err := os.Open(path)
	if err != nil {
		stat.Err = err
		return stat
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	for {
		if err := ctx.Err(); err != nil {
			stat.Err = err
			return stat
		}
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			stat.Lines++
			stat.Words += len(strings.Fields(line))
		}
		if readErr == io.EOF {
			return stat
		}
		if readErr != nil {
			stat.Err = readErr
			return stat
		}
	}
}

func worker(ctx context.Context, jobs <-chan string, out chan<- Stat, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case path, ok := <-jobs:
			if !ok {
				return
			}
			result := countFile(ctx, path)
			select {
			case out <- result:
				continue
			case <-ctx.Done():
				return
			}
		}
	}
}

// Process обрабатывает файлы фиксированным числом воркеров.
func Process(ctx context.Context, paths []string, workers int) ([]Stat, error) {
	// TODO: реализуйте требования этапа.
	if err := ctx.Err(); err != nil {
		return []Stat{}, err
	}
	if workers <= 0 {
		workers = 1
	}
	if len(paths) == 0 {
		return []Stat{}, ctx.Err()
	}

	jobs := make(chan string)
	resultsChan := make(chan Stat, workers)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, path := range paths {
			select {
			case <-ctx.Done():
				return
			case jobs <- path:
				continue
			}
		}
	}()

	for range workers {
		wg.Add(1)
		go worker(ctx, jobs, resultsChan, &wg)
	}
	closerDone := make(chan struct{})
	go func() {
		defer close(closerDone)
		wg.Wait()
		close(resultsChan)
	}()

	var results []Stat
	for result := range resultsChan {
		results = append(results, result)
	}
	<-closerDone
	slices.SortFunc(results, func(a, b Stat) int {
		return cmp.Compare(a.Path, b.Path)
	})
	return results, ctx.Err()
}

// Total суммирует счётчики успешных файлов и отдельно считает ошибки.
func Total(stats []Stat) (lines, words, failed int) {
	// TODO: реализуйте сводку.
	for _, stat := range stats {
		if stat.Err != nil {
			failed++
			continue
		}
		lines += stat.Lines
		words += stat.Words
	}
	return lines, words, failed
}
