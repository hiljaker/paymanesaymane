CREATE TABLE planned_items (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    budget_id uuid REFERENCES budgets (id) ON DELETE CASCADE,
    direction text NOT NULL CHECK (direction IN ('expense', 'income')),
    name text NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    category text NOT NULL CHECK (category IN ('Food', 'Transport', 'Shopping', 'Entertainment', 'Bills', 'Health', 'Education', 'Other')),
    note text NOT NULL DEFAULT '',
    frequency text NOT NULL CHECK (frequency IN ('FIXED', 'WEEKLY', 'MONTHLY', 'YEARLY')),
    interval integer NOT NULL CHECK (interval >= 1 AND interval <= 120),
    start_date date NOT NULL,
    end_date date,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT chk_planned_item_budget CHECK (
        (direction = 'expense' AND budget_id IS NOT NULL)
        OR (direction = 'income' AND budget_id IS NULL)
    ),
    CONSTRAINT chk_planned_item_fixed CHECK (frequency <> 'FIXED' OR interval = 1),
    CONSTRAINT chk_planned_item_end CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX idx_planned_items_user_id ON planned_items (user_id);
CREATE INDEX idx_planned_items_budget_id ON planned_items (budget_id);

CREATE TABLE planned_item_occurrences (
    id uuid PRIMARY KEY,
    planned_item_id uuid NOT NULL REFERENCES planned_items (id) ON DELETE CASCADE,
    occurrence_date date NOT NULL,
    status text NOT NULL CHECK (status IN ('paid', 'skipped')),
    expense_id uuid REFERENCES expenses (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    CONSTRAINT uq_planned_item_occurrence UNIQUE (planned_item_id, occurrence_date),
    CONSTRAINT chk_planned_occurrence_expense CHECK (
        (status = 'paid' AND expense_id IS NOT NULL)
        OR (status = 'skipped' AND expense_id IS NULL)
    )
);

CREATE INDEX idx_planned_occurrences_expense_id ON planned_item_occurrences (expense_id);

CREATE TABLE goals (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    target_amount bigint NOT NULL CHECK (target_amount > 0),
    target_date date NOT NULL,
    contribution_per_period bigint NOT NULL DEFAULT 0 CHECK (contribution_per_period >= 0),
    budget_id uuid REFERENCES budgets (id) ON DELETE SET NULL,
    status text NOT NULL CHECK (status IN ('ACTIVE', 'ARCHIVED')),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX idx_goals_user_id ON goals (user_id);
CREATE INDEX idx_goals_budget_id ON goals (budget_id);

CREATE TABLE goal_contributions (
    id uuid PRIMARY KEY,
    goal_id uuid NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    amount bigint NOT NULL CHECK (amount > 0),
    occurred_on date NOT NULL,
    note text NOT NULL DEFAULT '',
    idempotency_key text,
    created_at timestamptz NOT NULL
);

CREATE INDEX idx_goal_contributions_goal_occurred ON goal_contributions (goal_id, occurred_on);
CREATE UNIQUE INDEX uq_goal_contributions_user_idem ON goal_contributions (user_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
