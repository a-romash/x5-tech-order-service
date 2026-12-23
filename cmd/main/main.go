package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"example.com/order-service/internal/app"
	"example.com/order-service/internal/config"
	"example.com/order-service/internal/observability"
)

// @title Order Service
// @version 1.0
// @description Создание заказов, смена статуса и просмотр истории. Цены указаны в копейках.
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration failed", "error", err)
		os.Exit(1)
	}

	logger := observability.NewLogger(os.Stdout, cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = app.Run(ctx, cfg)

	stop()

	if err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}
