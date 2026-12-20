CREATE TABLE users (
    id uuid PRIMARY KEY,
    email text NOT NULL,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT users_email_unique UNIQUE (email)
);

CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT sessions_token_hash_unique UNIQUE (token_hash)
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);

CREATE TABLE password_reset_tokens (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT password_reset_tokens_token_hash_unique UNIQUE (token_hash)
);

CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens (user_id);

CREATE TABLE budgets (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    start_date date NOT NULL,
    end_date date NOT NULL,
    active_days_type text NOT NULL CHECK (active_days_type IN ('EVERY_DAY', 'WEEKDAYS', 'WEEKENDS', 'CUSTOM')),
    active_days_custom integer[],
    allocation_mode text NOT NULL CHECK (allocation_mode IN ('CARRY_FORWARD', 'REBALANCE')),
    closed_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT chk_budget_dates CHECK (start_date <= end_date),
    CONSTRAINT chk_budget_span CHECK (end_date - start_date < 366),
    CONSTRAINT chk_budget_custom CHECK (
        (active_days_type = 'CUSTOM' AND active_days_custom IS NOT NULL AND array_length(active_days_custom, 1) > 0)
        OR (active_days_type <> 'CUSTOM' AND active_days_custom IS NULL)
    )
);

CREATE INDEX idx_budgets_user_id ON budgets (user_id);

CREATE TABLE expenses (
    id uuid PRIMARY KEY,
    budget_id uuid NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    amount bigint NOT NULL CHECK (amount > 0),
    occurred_on date NOT NULL,
    category text NOT NULL CHECK (category IN ('Food', 'Transport', 'Shopping', 'Entertainment', 'Bills', 'Health', 'Education', 'Other')),
    note text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX idx_expenses_budget_id ON expenses (budget_id);
CREATE INDEX idx_expenses_budget_occurred ON expenses (budget_id, occurred_on);

CREATE TABLE day_closures (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    local_date date NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT uq_day_closures_user_date UNIQUE (user_id, local_date)
);
