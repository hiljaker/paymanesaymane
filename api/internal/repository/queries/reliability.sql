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

-- name: UpsertPushSubscription :exec
INSERT INTO push_subscriptions (
    id, user_id, endpoint, p256dh, auth, user_agent, active, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, true, $7, $7)
ON CONFLICT (user_id, endpoint) DO UPDATE
SET p256dh = EXCLUDED.p256dh,
    auth = EXCLUDED.auth,
    user_agent = EXCLUDED.user_agent,
    active = true,
    updated_at = EXCLUDED.updated_at;

-- name: GetPushSubscriptionByEndpoint :one
SELECT id, user_id, endpoint, p256dh, auth, user_agent, active, created_at, updated_at
FROM push_subscriptions
WHERE user_id = $1 AND endpoint = $2;

-- name: ListActivePushSubscriptionsByUser :many
SELECT id, user_id, endpoint, p256dh, auth, user_agent, active, created_at, updated_at
FROM push_subscriptions
WHERE user_id = $1 AND active = true
ORDER BY created_at, id;

-- name: DeactivatePushSubscription :execrows
UPDATE push_subscriptions
SET active = false, updated_at = $3
WHERE id = $1 AND user_id = $2;

-- name: DeactivatePushSubscriptionByID :execrows
UPDATE push_subscriptions
SET active = false, updated_at = $2
WHERE id = $1;

-- name: GetNotificationPreferences :one
SELECT user_id, daily_close_enabled, daily_close_time, bill_reminder_enabled, bill_reminder_days,
       weekly_recap_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at
FROM notification_preferences
WHERE user_id = $1;

-- name: UpsertNotificationPreferences :exec
INSERT INTO notification_preferences (
    user_id, daily_close_enabled, daily_close_time, bill_reminder_enabled, bill_reminder_days,
    weekly_recap_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (user_id) DO UPDATE
SET daily_close_enabled = EXCLUDED.daily_close_enabled,
    daily_close_time = EXCLUDED.daily_close_time,
    bill_reminder_enabled = EXCLUDED.bill_reminder_enabled,
    bill_reminder_days = EXCLUDED.bill_reminder_days,
    weekly_recap_enabled = EXCLUDED.weekly_recap_enabled,
    quiet_hours_start = EXCLUDED.quiet_hours_start,
    quiet_hours_end = EXCLUDED.quiet_hours_end,
    timezone = EXCLUDED.timezone,
    updated_at = EXCLUDED.updated_at;

-- name: ListNotificationPreferences :many
SELECT user_id, daily_close_enabled, daily_close_time, bill_reminder_enabled, bill_reminder_days,
       weekly_recap_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at
FROM notification_preferences
ORDER BY user_id;

-- name: CreateNotificationLog :execrows
INSERT INTO notification_log (id, user_id, kind, occurrence_key, sent_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, kind, occurrence_key) DO NOTHING;
