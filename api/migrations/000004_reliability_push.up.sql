CREATE TABLE idempotency_records (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint text NOT NULL,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    response_status integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, endpoint, idempotency_key)
);

CREATE TABLE push_subscriptions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint text NOT NULL,
    p256dh text NOT NULL,
    auth text NOT NULL,
    user_agent text NOT NULL DEFAULT '',
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT uq_push_subscriptions_user_endpoint UNIQUE (user_id, endpoint)
);

CREATE INDEX idx_push_subscriptions_user_id ON push_subscriptions (user_id);

CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    daily_close_enabled boolean NOT NULL DEFAULT true,
    daily_close_time text NOT NULL DEFAULT '20:00',
    bill_reminder_enabled boolean NOT NULL DEFAULT true,
    bill_reminder_days integer NOT NULL DEFAULT 1 CHECK (bill_reminder_days BETWEEN 1 AND 7),
    weekly_recap_enabled boolean NOT NULL DEFAULT true,
    quiet_hours_start text NOT NULL DEFAULT '22:00',
    quiet_hours_end text NOT NULL DEFAULT '07:00',
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE notification_log (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('daily_close', 'bill_reminder', 'weekly_recap')),
    occurrence_key text NOT NULL,
    sent_at timestamptz NOT NULL,
    CONSTRAINT uq_notification_log_user_kind_key UNIQUE (user_id, kind, occurrence_key)
);
