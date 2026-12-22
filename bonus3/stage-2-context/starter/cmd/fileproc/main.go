package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"fileproc"
)

func main() {
	// TODO: разберите аргументы командной строки из README этапа.
	// TODO: вызовите обработчик и выведите результаты и ошибки.
	workers := flag.Int("workers", 4, "количество работников")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут обработки")
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		entries, err := os.ReadDir(".")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ошибка чтения текущей директории: %v\n", err)
			os.Exit(1)
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				fmt.Fprintf(os.Stderr, "ошибка чтения файла %s: %v\n", entry.Name(), err)
				continue
			}
			if info.Mode().IsRegular() {
				paths = append(paths, entry.Name())
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	goroutinesBefore := runtime.NumGoroutine()
	stats, procErr := fileproc.Process(ctx, paths, *workers)
	goroutinesAfter := runtime.NumGoroutine()
	fmt.Printf("Горутин до обработки: %d, после обработки: %d\n", goroutinesBefore, goroutinesAfter)
	if procErr != nil {
		fmt.Printf("Ошибка во время обработки: %v \n", procErr)
		os.Exit(1)
	}
	for _, stat := range stats {
		if stat.Err != nil {
			fmt.Printf("%s: ошибка(%v) получена во время обработки\n", stat.Path, stat.Err)
		} else {
			fmt.Printf("%s: строк %d, слов %d\n", stat.Path, stat.Lines, stat.Words)
		}
	}
	lines, words, failed := fileproc.Total(stats)
	fmt.Printf("Итоговая сводка: %d строк, %d слов, %d ошибок\n", lines, words, failed)
}
