-- name: CreatePlannedItem :exec
INSERT INTO planned_items (
    id, user_id, budget_id, direction, name, amount, category, note,
    frequency, interval, start_date, end_date, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetPlannedItemByIDAndUser :one
SELECT id, user_id, budget_id, direction, name, amount, category, note,
       frequency, interval, start_date, end_date, created_at, updated_at
FROM planned_items
WHERE id = $1 AND user_id = $2;

-- name: GetPlannedItemByIDAndUserForUpdate :one
SELECT id, user_id, budget_id, direction, name, amount, category, note,
       frequency, interval, start_date, end_date, created_at, updated_at
FROM planned_items
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: ListPlannedItemsByUser :many
SELECT id, user_id, budget_id, direction, name, amount, category, note,
       frequency, interval, start_date, end_date, created_at, updated_at
FROM planned_items
WHERE user_id = $1
ORDER BY created_at DESC, id;

-- name: ListPlannedItemsByBudgetAndUser :many
SELECT id, user_id, budget_id, direction, name, amount, category, note,
       frequency, interval, start_date, end_date, created_at, updated_at
FROM planned_items
WHERE budget_id = $1 AND user_id = $2
ORDER BY start_date, id;

-- name: UpdatePlannedItem :execrows
UPDATE planned_items
SET budget_id = $3,
    direction = $4,
    name = $5,
    amount = $6,
    category = $7,
    note = $8,
    frequency = $9,
    interval = $10,
    start_date = $11,
    end_date = $12,
    updated_at = $13
WHERE id = $1 AND user_id = $2;

-- name: DeletePlannedItem :execrows
DELETE FROM planned_items
WHERE id = $1 AND user_id = $2;

-- name: CountPaidOccurrencesByItem :one
SELECT count(*)
FROM planned_item_occurrences
WHERE planned_item_id = $1 AND status = 'paid';

-- name: CreatePlannedOccurrence :exec
INSERT INTO planned_item_occurrences (
    id, planned_item_id, occurrence_date, status, expense_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetPlannedOccurrence :one
SELECT id, planned_item_id, occurrence_date, status, expense_id, created_at
FROM planned_item_occurrences
WHERE planned_item_id = $1 AND occurrence_date = $2;

-- name: UpdatePlannedOccurrence :execrows
UPDATE planned_item_occurrences
SET status = $3, expense_id = $4
WHERE planned_item_id = $1 AND occurrence_date = $2;

-- name: DeletePlannedOccurrence :execrows
DELETE FROM planned_item_occurrences
WHERE planned_item_id = $1 AND occurrence_date = $2;

-- name: ListPlannedOccurrencesByItem :many
SELECT id, planned_item_id, occurrence_date, status, expense_id, created_at
FROM planned_item_occurrences
WHERE planned_item_id = $1
ORDER BY occurrence_date, id;

-- name: ListPlannedOccurrencesByBudget :many
SELECT o.id, o.planned_item_id, o.occurrence_date, o.status, o.expense_id, o.created_at
FROM planned_item_occurrences o
JOIN planned_items i ON i.id = o.planned_item_id
WHERE i.budget_id = $1 AND i.user_id = $2
ORDER BY o.occurrence_date, o.id;

-- name: ListPlannedOccurrencesByUser :many
SELECT o.id, o.planned_item_id, o.occurrence_date, o.status, o.expense_id, o.created_at
FROM planned_item_occurrences o
JOIN planned_items i ON i.id = o.planned_item_id
WHERE i.user_id = $1
ORDER BY o.occurrence_date, o.id;
