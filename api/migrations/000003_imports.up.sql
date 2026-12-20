CREATE TABLE import_batches (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    budget_id uuid NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    filename text NOT NULL,
    status text NOT NULL CHECK (status IN ('uploaded', 'previewed', 'committed', 'undone')),
    columns text[] NOT NULL,
    row_count integer NOT NULL CHECK (row_count >= 0),
    commit_key text,
    commit_request_hash text,
    commit_response jsonb,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    committed_at timestamptz,
    undone_at timestamptz
);

CREATE INDEX idx_import_batches_user_id ON import_batches (user_id);
CREATE INDEX idx_import_batches_budget_id ON import_batches (budget_id);
CREATE UNIQUE INDEX uq_import_batches_user_commit_key ON import_batches (user_id, commit_key) WHERE commit_key IS NOT NULL;

CREATE TABLE import_rows (
    batch_id uuid NOT NULL REFERENCES import_batches (id) ON DELETE CASCADE,
    row_number integer NOT NULL CHECK (row_number >= 1),
    cells jsonb NOT NULL,
    PRIMARY KEY (batch_id, row_number)
);

ALTER TABLE expenses
    ADD COLUMN import_batch_id uuid REFERENCES import_batches (id) ON DELETE SET NULL,
    ADD COLUMN import_fingerprint text;

CREATE INDEX idx_expenses_import_batch_id ON expenses (import_batch_id);
CREATE UNIQUE INDEX uq_expenses_budget_import_fingerprint
    ON expenses (budget_id, import_fingerprint)
    WHERE import_fingerprint IS NOT NULL;
