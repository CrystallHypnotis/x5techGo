package workerpool

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMux(t *testing.T) {
	// TODO: реализуйте сценарий из README.
	pool := New(1, 1)
	mux := NewMux(pool)

	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootRec := httptest.NewRecorder()
	mux.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusOK || rootRec.Body.String() != "ok" {
		t.Errorf(`GET / : (%d, %q), ожидалось (200, "ok")`, rootRec.Code, rootRec.Body.String())
	}

	enqueueReq := httptest.NewRequest(http.MethodGet, "/enqueue", nil)
	enqueueRec := httptest.NewRecorder()
	mux.ServeHTTP(enqueueRec, enqueueReq)
	if enqueueRec.Code != http.StatusOK {
		t.Errorf("GET /enqueue вернул %d, ожидалось 200", enqueueRec.Code)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := pool.Shutdown(shutdownCtx); err != nil {
		t.Errorf("Ошибка остановки пула обработчиков: %v", err)
	}

	rejectedRec := httptest.NewRecorder()
	mux.ServeHTTP(rejectedRec, enqueueReq)
	if rejectedRec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /enqueue после остановки пула обработчиков вернул %d, ожидалось 503", rejectedRec.Code)
	}
}

func TestGracefulShutdown(t *testing.T) {
	// TODO: реализуйте сценарий из README.
	started := make(chan struct{})
	release := make(chan struct{})
	requestDone := make(chan error, 1)
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})

	pool := New(1, 1)
	mux := NewMux(pool)
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "ok")
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: mux}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- Run(ctx, server, listener, time.Second) }()
	go func() {
		response, err := http.Get("http://" + listener.Addr().String() + "/slow")
		if err == nil {
			_, err = io.Copy(io.Discard, response.Body)
			response.Body.Close()
		}
		requestDone <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Медленный запрос не начался")
	}
	cancel()
	close(release)

	select {
	case err := <-requestDone:
		if err != nil {
			t.Errorf("Активный запрос завершился с ошибкой: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Активный запрос не завершился")
	}
	select {
	case err := <-runDone:
		if err != nil {
			t.Errorf("Run() вернул ошибку: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run() не завершился")
	}

	response, err := http.Get("http://" + listener.Addr().String() + "/")
	if err == nil {
		response.Body.Close()
		t.Fatal("Cервер принял запрос после остановки")
	}
}
