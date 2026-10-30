package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rosa/go-orderflow-api/internal/auth"
	"github.com/rosa/go-orderflow-api/internal/config"
	"github.com/rosa/go-orderflow-api/internal/handler"
	"github.com/rosa/go-orderflow-api/internal/queue"
	"github.com/rosa/go-orderflow-api/internal/repository/postgres"
	"github.com/rosa/go-orderflow-api/internal/router"
	"github.com/rosa/go-orderflow-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := cfg.ValidateAPI(); err != nil {
		slog.Error("invalid config", "error", err)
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

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiry)
	authSvc := service.NewAuthService(postgres.NewUserRepository(pool), tokens)

	productSvc := service.NewProductService(postgres.NewProductRepository(pool))

	jobs := queue.NewClient(cfg.RedisAddr)
	defer jobs.Close()
	orderSvc := service.NewOrderService(postgres.NewOrderRepository(pool), jobs, logger)

	engine := router.New(router.Deps{
		Logger:   logger,
		Tokens:   tokens,
		Auth:     handler.NewAuthHandler(authSvc),
		Products: handler.NewProductHandler(productSvc),
		Orders:   handler.NewOrderHandler(orderSvc),
	})

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: engine, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		logger.Info("api listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "error", err)
	}
}
