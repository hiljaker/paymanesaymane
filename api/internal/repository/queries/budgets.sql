-- name: CreateBudget :exec
INSERT INTO budgets (
    id, user_id, name, amount, start_date, end_date,
    active_days_type, active_days_custom, allocation_mode, closed_at, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: GetBudgetByIDAndUser :one
SELECT id, user_id, name, amount, start_date, end_date,
       active_days_type, active_days_custom, allocation_mode, closed_at, created_at, updated_at
FROM budgets
WHERE id = $1 AND user_id = $2;

-- name: GetBudgetByIDAndUserForUpdate :one
SELECT id, user_id, name, amount, start_date, end_date,
       active_days_type, active_days_custom, allocation_mode, closed_at, created_at, updated_at
FROM budgets
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: ListBudgetsByUser :many
SELECT id, user_id, name, amount, start_date, end_date,
       active_days_type, active_days_custom, allocation_mode, closed_at, created_at, updated_at
FROM budgets
WHERE user_id = $1
ORDER BY created_at DESC, id;

-- name: UpdateBudget :execrows
UPDATE budgets
SET name = $3,
    amount = $4,
    start_date = $5,
    end_date = $6,
    active_days_type = $7,
    active_days_custom = $8,
    allocation_mode = $9,
    updated_at = $10
WHERE id = $1 AND user_id = $2 AND closed_at IS NULL;

-- name: CloseBudget :execrows
UPDATE budgets
SET closed_at = $3, updated_at = $3
WHERE id = $1 AND user_id = $2 AND closed_at IS NULL;

-- name: DeleteBudget :execrows
DELETE FROM budgets
WHERE id = $1 AND user_id = $2;

-- name: CountExpensesOutsidePeriod :one
SELECT count(*)
FROM expenses
WHERE budget_id = $1 AND (occurred_on < $2 OR occurred_on > $3);
