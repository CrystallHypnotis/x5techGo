package fileproc

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestCountFile(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	path := filepath.Join("tests", "TestCountFile", "input.txt")
	stat := countFile(path)
	if stat.Err != nil {
		t.Fatalf("countFile() ошибка = %v", stat.Err)
	}
	if stat.Path != path || stat.Lines != 2 || stat.Words != 3 {
		t.Errorf("countFile(%+v) = %+v, путь %q. Ожидалось 2 строки, 3 слова", path, stat, stat.Path)
	}
}

func TestProcess(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	paths := []string{
		filepath.Join("tests", "TestProcess", "1first.txt"),
		filepath.Join("tests", "TestProcess", "2second.txt"),
	}
	expected := []Stat{
		{Path: paths[0], Lines: 1, Words: 2},
		{Path: paths[1], Lines: 1, Words: 1},
	}
	for _, workers := range []int{1, 2, 20} {
		stats := Process([]string{paths[1], paths[0]}, workers)
		if len(stats) != len(expected) {
			t.Errorf("Process() с %d работниками вернул %d результатов, ожидалось %d", workers, len(stats), len(expected))
		}
		for testNum, stat := range stats {
			if stat.Err != nil {
				t.Errorf("Process() с %d работниками вернул ошибку для %q: %v", workers, stat.Path, stat.Err)
			}
			if stat != expected[testNum] {
				t.Errorf("с %d работниками результат %d: %+v, ожидалось %+v", workers, testNum, stat, expected[testNum])
			}
		}
	}
}

func TestProcessEdgeCases(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	if got := Process(nil, 3); len(got) != 0 {
		t.Errorf("Process(nil, 3) вернул %d результатов, ожидалось 0", len(got))
	}

	emptyPath := filepath.Join("tests", "TestProcessEdgeCases", "1empty.txt")
	lastLinePath := filepath.Join("tests", "TestProcessEdgeCases", "2last-line.txt")
	missingPath := filepath.Join("tests", "TestProcessEdgeCases", "3missing.txt")

	expected := map[string]Stat{
		emptyPath:    {Path: emptyPath},
		lastLinePath: {Path: lastLinePath, Lines: 1, Words: 2},
		missingPath:  {Path: missingPath},
	}

	stats := Process([]string{emptyPath, lastLinePath, missingPath}, 0)
	if len(stats) != len(expected) {
		t.Errorf("Process() вернул %d результатов, ожидалось %d", len(stats), len(expected))
	}

	for _, stat := range stats {
		want, ok := expected[stat.Path]
		if !ok {
			t.Errorf("Неожиданный путь до файла %q", stat.Path)
			continue
		}
		if stat.Path == missingPath {
			if stat.Err == nil {
				t.Errorf("для отсутствующего файла ожидалась ошибка, получен результат %+v", stat)
			}
			continue
		}
		if stat.Err != nil || stat.Lines != want.Lines || stat.Words != want.Words {
			t.Errorf("Неверная статистика для %q: %+v, ожидалось %+v", stat.Path, stat, want)
		}
	}
}

func TestTotal(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	stats := []Stat{
		{Lines: 2, Words: 3},
		{Lines: 1, Words: 2},
		{Lines: 10, Words: 10, Err: errors.New("test")},
	}
	lines, words, failed := Total(stats)
	if lines != 3 || words != 5 || failed != 1 {
		t.Errorf("Total() = (%d, %d, %d), ожидалось (3, 5, 1)", lines, words, failed)
	}
}
