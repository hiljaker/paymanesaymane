-- name: CreateExpense :exec
INSERT INTO expenses (id, budget_id, amount, occurred_on, category, note, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetExpenseByIDForUser :one
SELECT e.id, e.budget_id, e.amount, e.occurred_on, e.category, e.note, e.created_at, e.updated_at
FROM expenses e
JOIN budgets b ON b.id = e.budget_id
WHERE e.id = $1 AND b.user_id = $2;

-- name: ListExpensesByBudgetForUser :many
SELECT e.id, e.budget_id, e.amount, e.occurred_on, e.category, e.note, e.created_at, e.updated_at
FROM expenses e
JOIN budgets b ON b.id = e.budget_id
WHERE e.budget_id = $1 AND b.user_id = $2
ORDER BY e.occurred_on, e.created_at, e.id;

-- name: ListAllExpensesByUser :many
SELECT e.id, e.budget_id, e.amount, e.occurred_on, e.category, e.note, e.created_at, e.updated_at
FROM expenses e
JOIN budgets b ON b.id = e.budget_id
WHERE b.user_id = $1
ORDER BY e.occurred_on, e.created_at, e.id;

-- name: UpdateExpense :execrows
UPDATE expenses
SET amount = $3, occurred_on = $4, category = $5, note = $6, updated_at = $7
WHERE id = $1 AND budget_id = $2;

-- name: DeleteExpense :execrows
DELETE FROM expenses
WHERE id = $1 AND budget_id = $2;
