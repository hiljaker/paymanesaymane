package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
	"github.com/hiljaker/paymanesaymane/api/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	if cfg.AutoMigrate {
		if err := database.MigrateUp(cfg.MigrationsDatabaseURL); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()
	store := repository.NewStore(pool)
	sender := push.NewWebPushSender(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
	reminders := service.NewReminderService(store, sender)
	logger.Info("worker reminder berjalan", "interval", "30s")
	worker.Run(ctx, store, reminders, logger, 30*time.Second)
	return nil
}
