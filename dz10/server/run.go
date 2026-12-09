package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Run обслуживает уже открытый listener. При отмене ctx прекращает приём
// соединений и ждёт активные запросы. По истечении timeout закрывает соединения.
// Фоновые задачи и hijacked-соединения требуют отдельного управления.
func Run(ctx context.Context, srv *http.Server, listener net.Listener, timeout time.Duration) error {
	serveDone := make(chan error, 1)
	go func() { serveDone <- srv.Serve(listener) }()
	select {
	case err := <-serveDone:
		return serveError(err)
	case <-ctx.Done():
		ctxShutDown, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		errShutdown := srv.Shutdown(ctxShutDown)
		if errShutdown != nil {
			_ = srv.Close()
		}

		errServe := serveError(<-serveDone)
		if errShutdown != nil {
			return errShutdown
		}
		return errServe
	}

	// TODO B: замените немедленное закрытие на Shutdown с отдельным контекстом.
	// Если срок истёк, вызовите Close и верните ошибку. Дождитесь serveDone.
}

func serveError(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
