-- name: CreateGoal :exec
INSERT INTO goals (
    id, user_id, name, target_amount, target_date, contribution_per_period,
    budget_id, status, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetGoalByIDAndUser :one
SELECT id, user_id, name, target_amount, target_date, contribution_per_period,
       budget_id, status, created_at, updated_at
FROM goals
WHERE id = $1 AND user_id = $2;

-- name: GetGoalByIDAndUserForUpdate :one
SELECT id, user_id, name, target_amount, target_date, contribution_per_period,
       budget_id, status, created_at, updated_at
FROM goals
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: ListGoalsByUser :many
SELECT id, user_id, name, target_amount, target_date, contribution_per_period,
       budget_id, status, created_at, updated_at
FROM goals
WHERE user_id = $1
ORDER BY created_at DESC, id;

-- name: ListGoalsByBudgetAndUser :many
SELECT id, user_id, name, target_amount, target_date, contribution_per_period,
       budget_id, status, created_at, updated_at
FROM goals
WHERE budget_id = $1 AND user_id = $2 AND status = 'ACTIVE'
ORDER BY created_at DESC, id;

-- name: UpdateGoal :execrows
UPDATE goals
SET name = $3,
    target_amount = $4,
    target_date = $5,
    contribution_per_period = $6,
    budget_id = $7,
    status = $8,
    updated_at = $9
WHERE id = $1 AND user_id = $2;

-- name: DeleteGoal :execrows
DELETE FROM goals
WHERE id = $1 AND user_id = $2;

-- name: CreateGoalContribution :exec
INSERT INTO goal_contributions (
    id, goal_id, user_id, amount, occurred_on, note, idempotency_key, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetGoalContributionByIDAndUser :one
SELECT id, goal_id, user_id, amount, occurred_on, note, idempotency_key, created_at
FROM goal_contributions
WHERE id = $1 AND user_id = $2;

-- name: GetGoalContributionByIdempotencyKey :one
SELECT id, goal_id, user_id, amount, occurred_on, note, idempotency_key, created_at
FROM goal_contributions
WHERE user_id = $1 AND idempotency_key = $2;

-- name: ListGoalContributionsByGoal :many
SELECT id, goal_id, user_id, amount, occurred_on, note, idempotency_key, created_at
FROM goal_contributions
WHERE goal_id = $1 AND user_id = $2
ORDER BY occurred_on DESC, id;

-- name: ListGoalContributionsByUser :many
SELECT id, goal_id, user_id, amount, occurred_on, note, idempotency_key, created_at
FROM goal_contributions
WHERE user_id = $1
ORDER BY occurred_on DESC, id;

-- name: DeleteGoalContribution :execrows
DELETE FROM goal_contributions
WHERE id = $1 AND goal_id = $2 AND user_id = $3;
