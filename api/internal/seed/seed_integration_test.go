//go:build integration

package seed_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/seed"
)

func TestSeedIdempotentIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; integration test dilewati")
	}
	if err := database.MigrateUp(databaseURL); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, databaseURL, 5)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(pool.Close)
	store := repository.NewStore(pool)

	cleanup := func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, seed.DemoEmail)
	}
	cleanup()
	t.Cleanup(cleanup)

	first, err := seed.Run(ctx, store, "pmsm-demo-12345")
	if err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if !first.CreatedUser || !first.CreatedBudget || first.CreatedExpenses != 3 || first.CreatedClosures != 3 {
		t.Fatalf("unexpected first summary: %+v", first)
	}

	second, err := seed.Run(ctx, store, "pmsm-demo-12345")
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if second.CreatedUser || second.CreatedBudget || second.CreatedExpenses != 0 || second.CreatedClosures != 0 {
		t.Fatalf("seed not idempotent: %+v", second)
	}
	if second.UserID != first.UserID || second.BudgetID != first.BudgetID || second.Email != seed.DemoEmail {
		t.Fatalf("identities changed between runs: first=%+v second=%+v", first, second)
	}

	user, err := store.GetUserByEmail(ctx, seed.DemoEmail)
	if err != nil {
		t.Fatalf("get demo user: %v", err)
	}
	budgets, err := store.ListBudgets(ctx, user.ID)
	if err != nil {
		t.Fatalf("list budgets: %v", err)
	}
	if len(budgets) != 1 {
		t.Fatalf("budgets count = %d, want 1", len(budgets))
	}
	expenses, err := store.ListExpensesByBudget(ctx, budgets[0].ID(), user.ID)
	if err != nil {
		t.Fatalf("list expenses: %v", err)
	}
	if len(expenses) != 3 {
		t.Fatalf("expenses count = %d, want 3", len(expenses))
	}
	closures, err := store.ListAllClosureDates(ctx, user.ID)
	if err != nil {
		t.Fatalf("list closures: %v", err)
	}
	if len(closures) != 3 {
		t.Fatalf("closures count = %d, want 3", len(closures))
	}
	now := time.Now().UTC()
	today, err := value.NewLocalDate(now.Year(), now.Month(), now.Day())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if !closures[len(closures)-1].IsEqual(today) {
		t.Fatalf("latest closure should be today")
	}
}
