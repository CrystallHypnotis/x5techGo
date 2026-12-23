package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"example.com/order-service/internal/handler"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"
	_ "github.com/lib/pq"
)

func envStrOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func envIntOrDefault(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value < 0 {
		return defaultValue
	}
	return value
}

func envDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(key))
	if err != nil || value <= 0 {
		return defaultValue
	}
	return value
}

func initDatabase(ctx context.Context) (*sql.DB, *memory.OrderRepository, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, nil, errors.New("DATABASE_URL env param is required")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, nil, err
	}

	db.SetMaxOpenConns(envIntOrDefault("DB_MAX_OPEN_CONNS", 25))
	db.SetMaxIdleConns(envIntOrDefault("DB_MAX_IDLE_CONNS", 10))

	repository, err := memory.NewOrderRepository(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}

	initCtx, cancel := context.WithTimeout(ctx, envDurationOrDefault("DB_INIT_TIMEOUT", 5*time.Second))
	defer cancel()
	if err := repository.Init(initCtx); err != nil {
		_ = db.Close()
		return nil, nil, err
	}

	return db, repository, nil
}

func initNotifier(logger *slog.Logger) *service.Notifyer {
	return service.New(
		envIntOrDefault("WORKER_COUNT", 3),
		envIntOrDefault("WORKER_QUEUE_SIZE", 100),
		logger,
	)
}

// @title           Order Service
// @version         1.0
// @description     Backend сервиса для создания, ведения и обработки заказов
// @host            localhost:8080
// @BasePath        /
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, repository, err := initDatabase(context.Background())
	if err != nil {
		logger.Error("failed to initialize repository", "error", err.Error())
		os.Exit(1)
	}

	notifyer := initNotifier(logger)
	orderService := service.NewOrderService(repository, notifyer)
	router := handler.NewRouter(orderService, logger)

	server := &http.Server{
		Addr:    envStrOrDefault("HTTP_ADDR", ":8080"),
		Handler: router,
	}

	serverErrors := make(chan error)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignal, cancelShutdownSignal := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelShutdownSignal()

	logger.Info("starting HTTP server", slog.String("address", server.Addr))

	var serveErr error
	select {
	case <-shutdownSignal.Done():
		logger.Info("shutdown signal received, graceful shutdown started")
	case serveErr = <-serverErrors:
		if !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly", "error", serveErr.Error())
		}
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), envDurationOrDefault("SHUTDOWN_TIMEOUT", 15*time.Second))
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown failed", "error", err.Error())
		_ = server.Close()
	}
	if err := notifyer.Shutdown(shutdownCtx); err != nil {
		logger.Error("worker pool shutdown failed", "error", err.Error())
	}
	if err := db.Close(); err != nil {
		logger.Error("PostgreSQL pool close failed", "error", err.Error())
	}

	logger.Info("shutdown completed")
}
