package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/mailer"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/router"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
	"github.com/hiljaker/paymanesaymane/api/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	if cfg.AutoMigrate {
		if err := database.MigrateUp(cfg.MigrationsDatabaseURL); err != nil {
			return fmt.Errorf("migrasi startup: %w", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	store := repository.NewStore(pool)
	var notifier mailer.Sender
	if cfg.ResendAPIKey != "" {
		notifier = mailer.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
	}
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.TestMode)
	}
	engine, err := router.New(cfg, store, notifier, logger)
	if err != nil {
		return fmt.Errorf("build router: %w", err)
	}

	if cfg.RunWorker {
		sender := push.NewWebPushSender(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
		reminders := service.NewReminderService(store, sender)
		go worker.Run(ctx, store, reminders, logger, 30*time.Second)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", "port", cfg.Port, "env", cfg.Env)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
