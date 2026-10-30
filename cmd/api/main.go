package main

import (
	"log/slog"
	"os"

	"github.com/rosa/go-orderflow-api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	logger := cfg.NewLogger()
	logger.Info("api starting", "port", cfg.Port)
}
