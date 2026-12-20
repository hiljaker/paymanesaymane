DROP INDEX IF EXISTS uq_expenses_budget_import_fingerprint;
DROP INDEX IF EXISTS idx_expenses_import_batch_id;
ALTER TABLE expenses DROP COLUMN IF EXISTS import_fingerprint;
ALTER TABLE expenses DROP COLUMN IF EXISTS import_batch_id;
DROP TABLE IF EXISTS import_rows;
DROP TABLE IF EXISTS import_batches;
