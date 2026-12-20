package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/seed"
)

const defaultSeedPassword = "pmsm-demo-12345" // #nosec G101 -- kredensial demo sintetis; seed ditolak di production kecuali ALLOW_DEMO_SEED=true

func main() {
	if err := run(); err != nil {
		slog.Error("seed gagal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.IsProduction() && os.Getenv("ALLOW_DEMO_SEED") != "true" {
		return fmt.Errorf("seed demo ditolak di production kecuali ALLOW_DEMO_SEED=true")
	}
	if cfg.AutoMigrate {
		if err := database.MigrateUp(cfg.MigrationsDatabaseURL); err != nil {
			return fmt.Errorf("migrasi sebelum seed: %w", err)
		}
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	store := repository.NewStore(pool)
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = defaultSeedPassword
	}
	summary, err := seed.Run(ctx, store, password)
	if err != nil {
		return err
	}
	slog.Info("seed demo selesai",
		"email", summary.Email,
		"userId", summary.UserID.String(),
		"budgetId", summary.BudgetID.String(),
		"createdUser", summary.CreatedUser,
		"createdBudget", summary.CreatedBudget,
		"createdExpenses", summary.CreatedExpenses,
		"createdClosures", summary.CreatedClosures,
	)
	return nil
}
