package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

const advisoryLockKey int64 = 0x706d736d

// Run menjalankan tick reminder berulang dengan advisory lock Postgres (satu leader).
func Run(ctx context.Context, store *repository.Store, reminders *service.ReminderService, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}
	runTick := func() {
		locked, err := store.WithAdvisoryLock(ctx, advisoryLockKey, func() error {
			sent, err := reminders.RunOnce(ctx, time.Now())
			if err != nil {
				return err
			}
			if sent > 0 {
				logger.InfoContext(ctx, "reminder terkirim", "count", sent)
			}
			return nil
		})
		if err != nil {
			logger.WarnContext(ctx, "worker reminder gagal", "error", err)
			return
		}
		if !locked {
			logger.DebugContext(ctx, "worker lain sedang memegang advisory lock")
		}
	}
	runTick()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runTick()
		}
	}
}
