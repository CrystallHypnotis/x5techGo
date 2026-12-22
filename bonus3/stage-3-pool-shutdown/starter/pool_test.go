package workerpool

import (
	"context"
	"errors"

	"sync/atomic"
	"testing"
	"time"
)

func TestPoolProcessesAll(t *testing.T) {
	const workers = 3
	pool := New(workers, 2)
	const taskCount = 20
	var completed atomic.Int32

	for range taskCount {
		if err := pool.Submit(func() { completed.Add(1) }); err != nil {
			t.Fatalf("Submit() вернул ошибку: %v", err)
		}
	}
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() вернул ошибку: %v", err)
	}
	if res := completed.Load(); res != taskCount {
		t.Fatalf("выполнено %d задач, ожидалось %d", res, taskCount)
	}
}

func TestPoolBoundedConcurrency(t *testing.T) {
	const workers = 3
	pool := New(workers, workers+1)
	started := make(chan struct{}, workers+1)
	release := make(chan struct{})
	var active atomic.Int32

	for range workers + 1 {
		if err := pool.Submit(func() {
			active.Add(1)
			started <- struct{}{}
			<-release
			active.Add(-1)
		}); err != nil {
			t.Fatalf("Submit() вернул ошибку: %v", err)
		}
	}

	for range workers {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(release)
			t.Fatal("Не все воркеры начали работать при достаточном количестве задач")
		}
	}
	if nowExecutes := active.Load(); nowExecutes != workers {
		close(release)
		t.Fatalf("Одновременно выполняется %d задач, ожидалось %d", nowExecutes, workers)
	}

	close(release)
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() вернул ошибку: %v", err)
	}
}

func TestPoolBackpressure(t *testing.T) {
	pool := New(1, 0)
	started := make(chan struct{})
	release := make(chan struct{})
	if err := pool.Submit(func() {
		close(started)
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Воркер не начал выполнение задачи")
	}

	blockedSubmit := make(chan error)
	go func() { blockedSubmit <- pool.Submit(func() {}) }()
	select {
	case <-blockedSubmit:
		t.Fatal("Submit() смог передать задачу в полную очередь")
	case <-time.After(500 * time.Millisecond):
	}

	close(release)
	select {
	case err := <-blockedSubmit:
		if err != nil {
			t.Fatalf("заблокированный Submit() после освобождения очереди вернул ошибку: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Submit() не смог передать задачу после освобождения очереди")
	}
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() вернул ошибку: %v", err)
	}
}

func TestPoolShutdownUnblocksSubmit(t *testing.T) {
	pool := New(1, 1)
	started := make(chan struct{})
	release := make(chan struct{})
	if err := pool.Submit(func() {
		close(started)
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Воркер не начал выполнение задачи")
	}

	if err := pool.Submit(func() {}); err != nil {
		t.Fatalf("Submit() вернул ошибку: %v", err)
	}

	blockedSubmit := make(chan error)
	go func() { blockedSubmit <- pool.Submit(func() {}) }()
	select {
	case <-blockedSubmit:
		t.Fatal("Submit() смог передать задачу в полную очередь:")
	case <-time.After(500 * time.Millisecond):
	}

	shutdown := make(chan error, 1)
	go func() { shutdown <- pool.Shutdown(context.Background()) }()
	select {
	case err := <-blockedSubmit:
		if !errors.Is(err, ErrPoolClosed) {
			t.Errorf("заблокированный Submit() вернул %v, ожидалась ErrPoolClosed", err)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatal("Остановка не освободила ожидающий Submit()")
	}
	close(release)
	if err := <-shutdown; err != nil {
		t.Fatalf("Shutdown() вернул ошибку: %v", err)
	}
}

func TestPoolShutdown(t *testing.T) {
	pool := New(1, 1)
	release := make(chan struct{})
	shutdown := make(chan error, 4)

	for range 4 {
		go func() {
			<-release
			shutdown <- pool.Shutdown(context.Background())
		}()
	}
	close(release)
	for range 4 {
		select {
		case err := <-shutdown:
			if err != nil {
				t.Errorf("Shutdown() вернул ошибку: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("Не все вызовы Shutdown() завершились")
		}
	}
}

func TestPoolShutdownTimeout(t *testing.T) {
	pool := New(1, 1)
	started := make(chan struct{})
	release := make(chan struct{})
	if err := pool.Submit(func() {
		close(started)
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Воркер не начал выполнение задачи")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if err := pool.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown() вернул %v, ожидалась context.DeadlineExceeded", err)
	}

	close(release)
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Повторный Shutdown() вернул ошибку: %v", err)
	}
}

func TestPoolNoLeak(t *testing.T) {
	pool := New(1, 1)
	completed := make(chan struct{}, 3)
	for range 3 {
		if err := pool.Submit(func() { completed <- struct{}{} }); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() вернул ошибку: %v", err)
	}
	if got := len(completed); got != 3 {
		t.Fatalf("Завершено %d задач, ожидалось 3", got)
	}
}
