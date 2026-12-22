package main

import (
	"fileproc"
	"flag"
	"fmt"
	"os"
)

func main() {
	// TODO: разберите аргументы командной строки из README этапа.
	// TODO: вызовите обработчик и выведите результаты и ошибки.
	workers := flag.Int("workers", 4, "количество работников")
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		entries, err := os.ReadDir(".")
		if err != nil {
			fmt.Printf("ошибка чтения текущей директории: %v\n", err)
			os.Exit(1)
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				fmt.Printf("ошибка чтения файла %s: %v\n", entry, err)
				continue
			}
			if info.Mode().IsRegular() {
				paths = append(paths, entry.Name())
			}
		}
	}

	stats := fileproc.Process(paths, *workers)
	for _, stat := range stats {
		if stat.Err != nil {
			fmt.Printf("%s: ошибка(%v) получена во время обработки\n", stat.Path, stat.Err)
		} else {
			fmt.Printf("%s: строк %d, слов %d\n", stat.Path, stat.Lines, stat.Words)
		}
	}

	lines, words, failed := fileproc.Total(stats)
	fmt.Printf("Итоговая сводка: %d строк, %d слов, %d ошибок\n", lines, words, failed)
	if failed > 0 {
		os.Exit(1)
	}
}
