package fileproc

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestCountFile(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	path := filepath.Join("tests", "TestCountFile", "input.txt")
	stat := countFile(context.Background(), path)
	if stat.Err != nil {
		t.Fatalf("countFile() ошибка = %v", stat.Err)
	}
	if stat.Path != path || stat.Lines != 2 || stat.Words != 3 {
		t.Errorf("countFile(%q) = %+v, ожидалось 2 строки, 3 слова и путь %q", path, stat, path)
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
	for _, workers := range []int{1, 2, 8} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		stats, err := Process(ctx, []string{paths[1], paths[0]}, workers)
		cancel()
		if err != nil {
			t.Fatalf("Process() с %d работниками вернул ошибку: %v", workers, err)
		}
		if len(stats) != len(expected) {
			t.Errorf("Process() с %d работниками вернул %d результатов, ожидалось %d", workers, len(stats), len(expected))
		}
		for i, stat := range stats {
			if stat.Err != nil || stat != expected[i] {
				t.Errorf("с %d работниками результат %d: %+v, ожидалось %+v", workers, i, stat, expected[i])
			}
		}
	}
}

func TestProcessEdgeCases(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	emptyPath := filepath.Join("tests", "TestProcessEdgeCases", "1empty.txt")
	lastLinePath := filepath.Join("tests", "TestProcessEdgeCases", "2last-line.txt")
	missingPath := filepath.Join("tests", "TestProcessEdgeCases", "3missing.txt")
	expected := map[string]Stat{
		emptyPath:    {Path: emptyPath},
		lastLinePath: {Path: lastLinePath, Lines: 1, Words: 2},
		missingPath:  {Path: missingPath},
	}
	stats, err := Process(context.Background(), []string{emptyPath, lastLinePath, missingPath}, 0)
	if err != nil {
		t.Fatalf("Process() вернул ошибку: %v", err)
	}
	if len(stats) != len(expected) {
		t.Fatalf("Process() вернул %d результатов, ожидалось %d", len(stats), len(expected))
	}
	for _, stat := range stats {
		want, ok := expected[stat.Path]
		if !ok {
			t.Errorf("неожиданный путь до файла %q", stat.Path)
			continue
		}
		if stat.Path == missingPath {
			if stat.Err == nil {
				t.Errorf("для отсутствующего файла ожидалась ошибка, получен результат %+v", stat)
			}
			continue
		}
		if stat.Err != nil || stat.Lines != want.Lines || stat.Words != want.Words {
			t.Errorf("неверная статистика для %q: %+v, ожидалось %+v", stat.Path, stat, want)
		}
	}
	if stats, err := Process(context.Background(), nil, 3); err != nil || len(stats) != 0 {
		t.Errorf("Process() для пустого списка вернул %v, %v; ожидались пустой результат и nil", stats, err)
	}
}

func TestTotal(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	stats := []Stat{
		{Lines: 2, Words: 3},
		{Lines: 1, Words: 2},
		{Lines: 10, Words: 10, Err: errors.New("ooooups")},
	}
	lines, words, failed := Total(stats)
	if lines != 3 || words != 5 || failed != 1 {
		t.Fatalf("Total() = (%d, %d, %d), ожидалось (3, 5, 1)", lines, words, failed)
	}
}

func TestProcessCancel(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stats, err := Process(ctx, []string{"test"}, 2)
	if !errors.Is(err, context.Canceled) || len(stats) != 0 {
		t.Fatalf("Process() = (%v, %v): ожидался пустой результат и ошибка context.Canceled", stats, err)
	}
}

func TestProcessTimeout(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	stats, err := Process(ctx, []string{"test"}, 2)
	if !errors.Is(err, context.DeadlineExceeded) || len(stats) != 0 {
		t.Fatalf("Process() = (%v, %v): ожидался пустой результат и ошибка context.DeadlineExceeded", stats, err)
	}
}

func TestProcessNoLeak(t *testing.T) {
	// TODO: напишите проверку по списку сценариев в README.
	path := filepath.Join("tests", "TestCountFile", "input.txt")
	before := runtime.NumGoroutine()
	stats, err := Process(context.Background(), []string{path}, 4)
	if err != nil {
		t.Fatalf("Process() вернул ошибку: %v", err)
	}
	if len(stats) != 1 {
		t.Errorf("Process() вернул %d результатов, ожидался 1", len(stats))
	}
	if after := runtime.NumGoroutine(); after != before {
		t.Errorf("после Process() осталось %d горутин, до запуска было %d", after, before)
	}
}
