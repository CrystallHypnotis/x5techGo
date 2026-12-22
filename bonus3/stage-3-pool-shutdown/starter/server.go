package workerpool

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

func NewMux(pool *Pool) *http.ServeMux {
	// TODO: реализуйте маршруты из README.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/enqueue", func(w http.ResponseWriter, _ *http.Request) {
		if err := pool.Submit(func() { time.Sleep(50 * time.Millisecond) }); err != nil {
			http.Error(w, "stopped", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("accepted"))
	})
	return mux
}

func Run(ctx context.Context, srv *http.Server, ln net.Listener, drain time.Duration) error {
	// TODO: реализуйте запуск сервера и остановку по контексту.
	serveDone := make(chan error)
	go func() {
		serveDone <- srv.Serve(ln)
	}()

	select {
	case err := <-serveDone:
		return serveError(err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	shutdownErr := srv.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = srv.Close()
	}

	serveErr := <-serveDone
	if shutdownErr != nil {
		return shutdownErr
	}
	return serveError(serveErr)
}

func serveError(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
