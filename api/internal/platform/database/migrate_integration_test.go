//go:build integration

package database_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hiljaker/paymanesaymane/api/internal/platform/database"
)

func testDatabaseURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; integration test dilewati")
	}
	return url
}

func openTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := database.Open(ctx, testDatabaseURL(t), 5)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrationsUpDownUp(t *testing.T) {
	url := testDatabaseURL(t)
	if err := database.MigrateUp(url); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	status, err := database.MigrateStatus(url)
	if err != nil {
		t.Fatalf("migrate status: %v", err)
	}
	if !status.Applied || status.Dirty || status.Version != 3 {
		t.Fatalf("unexpected status after up: %+v", status)
	}

	if err := database.MigrateDown(url, 3); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	afterDown, err := database.MigrateStatus(url)
	if err != nil {
		t.Fatalf("migrate status after down: %v", err)
	}
	if afterDown.Applied {
		t.Fatalf("expected no applied migration after down, got %+v", afterDown)
	}

	// Kembalikan schema ke kondisi migrated untuk test lain.
	if err := database.MigrateUp(url); err != nil {
		t.Fatalf("migrate up again: %v", err)
	}
}

func TestCoreSchemaConstraintsAndCascade(t *testing.T) {
	url := testDatabaseURL(t)
	if err := database.MigrateUp(url); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool := openTestPool(t)
	ctx := context.Background()
	now := time.Now().UTC()

	userID := uuid.New()
	email := "schema-" + userID.String() + "@example.test"
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, updated_at) VALUES ($1,$2,$3,$4,$5)`,
		userID, email, "hash", now, now,
	); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})

	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, updated_at) VALUES ($1,$2,$3,$4,$5)`,
		uuid.New(), email, "hash", now, now,
	); err == nil {
		t.Fatalf("duplicate email should fail unique constraint")
	}

	budgetID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO budgets (id, user_id, name, amount, start_date, end_date,
			active_days_type, active_days_custom, allocation_mode, created_at, updated_at)
		VALUES ($1,$2,'Gaji','100000','2026-12-21','2026-12-27','CUSTOM',ARRAY[1,3,5],'CARRY_FORWARD',$3,$3)`,
		budgetID, userID, now,
	); err != nil {
		t.Fatalf("insert budget: %v", err)
	}

	badBudgetID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO budgets (id, user_id, name, amount, start_date, end_date,
			active_days_type, active_days_custom, allocation_mode, created_at, updated_at)
		VALUES ($1,$2,'Rusak','-5','2026-12-21','2026-12-27','CUSTOM',ARRAY[]::integer[],'CARRY_FORWARD',$3,$3)`,
		badBudgetID, userID, now,
	); err == nil {
		t.Fatalf("invalid budget should violate amount/custom constraints")
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budgets (id, user_id, name, amount, start_date, end_date,
			active_days_type, active_days_custom, allocation_mode, created_at, updated_at)
		VALUES ($1,$2,'Terbalik','1000','2026-12-27','2026-12-21','EVERY_DAY',NULL,'CARRY_FORWARD',$3,$3)`,
		uuid.New(), userID, now,
	); err == nil {
		t.Fatalf("inverted period should violate check constraint")
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budgets (id, user_id, name, amount, start_date, end_date,
			active_days_type, active_days_custom, allocation_mode, created_at, updated_at)
		VALUES ($1,$2,'Terlalu Panjang','1000','2024-01-01','2025-01-01','EVERY_DAY',NULL,'CARRY_FORWARD',$3,$3)`,
		uuid.New(), userID, now,
	); err == nil {
		t.Fatalf("more than 366 days should violate span constraint")
	}

	expenseID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO expenses (id, budget_id, amount, occurred_on, category, note, created_at, updated_at)
		VALUES ($1,$2,'50000','2026-12-21','Food','siang',$3,$3)`,
		expenseID, budgetID, now,
	); err != nil {
		t.Fatalf("insert expense: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO expenses (id, budget_id, amount, occurred_on, category, note, created_at, updated_at)
		VALUES ($1,$2,'0','2026-12-21','Food','',$3,$3)`,
		uuid.New(), budgetID, now,
	); err == nil {
		t.Fatalf("zero expense should violate check constraint")
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO expenses (id, budget_id, amount, occurred_on, category, note, created_at, updated_at)
		VALUES ($1,$2,'1000','2026-12-21','InvalidCategory','',$3,$3)`,
		uuid.New(), budgetID, now,
	); err == nil {
		t.Fatalf("invalid category should violate check constraint")
	}

	closureDate := time.Date(2026, time.December, 21, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, `INSERT INTO day_closures (id, user_id, local_date, created_at) VALUES ($1,$2,$3,$4)`, uuid.New(), userID, closureDate, now); err != nil {
		t.Fatalf("insert closure: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO day_closures (id, user_id, local_date, created_at) VALUES ($1,$2,$3,$4)`, uuid.New(), userID, closureDate, now); err == nil {
		t.Fatalf("duplicate closure should violate unique constraint")
	}

	// Hapus user harus cascade ke semua fakta miliknya.
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	var remainingBudgets, remainingExpenses, remainingClosures int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM budgets WHERE user_id = $1`, userID).Scan(&remainingBudgets); err != nil {
		t.Fatalf("count budgets: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM expenses WHERE budget_id = $1`, budgetID).Scan(&remainingExpenses); err != nil {
		t.Fatalf("count expenses: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM day_closures WHERE user_id = $1`, userID).Scan(&remainingClosures); err != nil {
		t.Fatalf("count closures: %v", err)
	}
	if remainingBudgets != 0 || remainingExpenses != 0 || remainingClosures != 0 {
		t.Fatalf("cascade failed: budgets=%d expenses=%d closures=%d", remainingBudgets, remainingExpenses, remainingClosures)
	}
}
