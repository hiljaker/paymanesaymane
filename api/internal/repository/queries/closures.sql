-- name: CreateDayClosure :execrows
INSERT INTO day_closures (id, user_id, local_date, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, local_date) DO NOTHING;

-- name: GetDayClosureByUserAndDate :one
SELECT id, user_id, local_date, created_at
FROM day_closures
WHERE user_id = $1 AND local_date = $2;

-- name: DeleteDayClosureByUserAndDate :execrows
DELETE FROM day_closures
WHERE user_id = $1 AND local_date = $2;

-- name: ListDayClosuresByUserUpTo :many
SELECT id, user_id, local_date, created_at
FROM day_closures
WHERE user_id = $1 AND local_date <= $2
ORDER BY local_date;

-- name: ListDayClosuresByUser :many
SELECT id, user_id, local_date, created_at
FROM day_closures
WHERE user_id = $1
ORDER BY local_date;
