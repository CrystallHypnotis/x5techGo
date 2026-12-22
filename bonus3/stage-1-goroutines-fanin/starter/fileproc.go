package fileproc

import (
	"bufio"
	"cmp"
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
func countFile(path string) Stat {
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

func worker(jobs <-chan string, out chan<- Stat, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		path, ok := <-jobs
		if !ok {
			return
		}
		result := countFile(path)
		out <- result
	}
}

// Process обрабатывает файлы фиксированным числом воркеров.
func Process(paths []string, workers int) []Stat {
	// TODO: реализуйте требования этапа.
	if workers <= 0 {
		workers = 1
	}
	if len(paths) == 0 {
		return []Stat{}
	}

	jobs := make(chan string)
	resultsChan := make(chan Stat, workers)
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
		go worker(jobs, resultsChan, &wg)
	}
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var results []Stat
	for result := range resultsChan {
		results = append(results, result)
	}
	slices.SortFunc(results, func(a, b Stat) int {
		return cmp.Compare(a.Path, b.Path)
	})
	return results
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
