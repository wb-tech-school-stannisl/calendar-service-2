package main

import (
	"calendar-service/config"
	"calendar-service/internal/app"
	"calendar-service/internal/logger"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg := config.Load()

	ctx := context.Background()
	asyncLogger, err := logger.NewAsyncLogger(ctx, log, 100)
	if err != nil {
		panic(err)
	}

	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	application := app.NewApp(ctx, cfg, asyncLogger)

	if err := application.Run(ctx); err != nil {
		asyncLogger.Error("error while running server", "error", err)
	}

}
