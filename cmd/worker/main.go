package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rosa/go-orderflow-api/internal/config"
	"github.com/rosa/go-orderflow-api/internal/queue"
	"github.com/rosa/go-orderflow-api/internal/repository/postgres"
	"github.com/rosa/go-orderflow-api/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	logger := cfg.NewLogger()
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	srv := asynq.NewServer(asynq.RedisClientOpt{Addr: cfg.RedisAddr}, asynq.Config{
		Concurrency: 10,
		Logger:      queue.SlogAdapter{L: logger},
	})

	mux := asynq.NewServeMux()
	worker.NewOrderWorker(postgres.NewUserRepository(pool), postgres.NewOrderRepository(pool), logger).Register(mux)

	if err := srv.Start(mux); err != nil {
		logger.Error("start worker", "error", err)
		os.Exit(1)
	}
	logger.Info("worker started", "redis", cfg.RedisAddr)

	<-ctx.Done()
	logger.Info("shutting down worker")
	srv.Shutdown() // waits for in-flight tasks (up to the default grace period)
}
