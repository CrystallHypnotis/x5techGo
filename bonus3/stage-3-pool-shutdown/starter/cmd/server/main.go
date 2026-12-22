package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"workerpool"
)

func main() {
	// TODO: настройте параметры сервиса из README.
	// TODO: соедините HTTP-сервер, пул и обработку сигналов ОС.
	addr := flag.String("addr", ":8080", "адрес HTTP-сервера")
	workers := flag.Int("workers", 4, "количество работников пула")
	queue := flag.Int("queue", 64, "ёмкость очереди задач")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	pool := workerpool.New(*workers, *queue)
	srv := &http.Server{Addr: *addr, Handler: workerpool.NewMux(pool)}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		logger.Error("не удалось открыть listener", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := workerpool.Run(ctx, srv, listener, 10*time.Second)
	if serverErr != nil {
		logger.Error("ошибка HTTP-сервера", slog.String("error", serverErr.Error()))
	}

	poolCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Shutdown(poolCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		logger.Error("ошибка остановки пула", slog.String("error", err.Error()))
	} else if err != nil {
		logger.Error("таймаут остановки пула", slog.String("error", err.Error()))
	}

	if serverErr != nil {
		os.Exit(1)
	}
}
