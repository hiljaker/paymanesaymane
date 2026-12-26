-- name: GetIdempotencyRecord :one
SELECT user_id, endpoint, idempotency_key, request_hash, response_status, response_body, created_at
FROM idempotency_records
WHERE user_id = $1 AND endpoint = $2 AND idempotency_key = $3;

-- name: CreateIdempotencyRecord :execrows
INSERT INTO idempotency_records (
    user_id, endpoint, idempotency_key, request_hash, response_status, response_body, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, endpoint, idempotency_key) DO NOTHING;
