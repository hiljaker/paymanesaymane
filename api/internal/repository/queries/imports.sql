-- name: CreateImportBatch :exec
INSERT INTO import_batches (
    id, user_id, budget_id, filename, status, columns, row_count,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetImportBatch :one
SELECT id, user_id, budget_id, filename, status, columns, row_count,
       commit_key, commit_request_hash, commit_response,
       created_at, updated_at, committed_at, undone_at
FROM import_batches
WHERE id = $1 AND user_id = $2;

-- name: GetImportBatchForUpdate :one
SELECT id, user_id, budget_id, filename, status, columns, row_count,
       commit_key, commit_request_hash, commit_response,
       created_at, updated_at, committed_at, undone_at
FROM import_batches
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: GetImportBatchByCommitKey :one
SELECT id, user_id, budget_id, filename, status, columns, row_count,
       commit_key, commit_request_hash, commit_response,
       created_at, updated_at, committed_at, undone_at
FROM import_batches
WHERE user_id = $1 AND commit_key = $2;

-- name: ListImportBatchesByUser :many
SELECT id, user_id, budget_id, filename, status, columns, row_count,
       commit_key, commit_request_hash, commit_response,
       created_at, updated_at, committed_at, undone_at
FROM import_batches
WHERE user_id = $1
  AND (sqlc.narg('budget_id')::uuid IS NULL OR budget_id = sqlc.narg('budget_id')::uuid)
ORDER BY created_at DESC, id
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: MarkImportBatchPreviewed :execrows
UPDATE import_batches
SET status = 'previewed', updated_at = $3
WHERE id = $1 AND user_id = $2 AND status IN ('uploaded', 'previewed');

-- name: MarkImportBatchCommitted :execrows
UPDATE import_batches
SET status = 'committed',
    commit_key = $3,
    commit_request_hash = $4,
    commit_response = $5,
    committed_at = $6,
    updated_at = $6
WHERE id = $1 AND user_id = $2 AND status IN ('uploaded', 'previewed');

-- name: MarkImportBatchUndone :execrows
UPDATE import_batches
SET status = 'undone',
    undone_at = $3,
    updated_at = $3
WHERE id = $1 AND user_id = $2 AND status = 'committed';

-- name: CreateImportRow :exec
INSERT INTO import_rows (batch_id, row_number, cells)
VALUES ($1, $2, $3);

-- name: ListImportRowsByBatch :many
SELECT batch_id, row_number, cells
FROM import_rows
WHERE batch_id = $1
ORDER BY row_number;

-- name: ListImportFingerprintsByBudget :many
SELECT import_fingerprint
FROM expenses
WHERE budget_id = $1 AND import_fingerprint IS NOT NULL;

-- name: CreateImportedExpense :exec
INSERT INTO expenses (
    id, budget_id, amount, occurred_on, category, note, created_at, updated_at,
    import_batch_id, import_fingerprint
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: DeleteImportedExpensesByBatch :execrows
DELETE FROM expenses
WHERE import_batch_id = $1;

-- name: GetExpenseImportBatchStatus :one
SELECT b.status
FROM expenses e
JOIN import_batches b ON b.id = e.import_batch_id
WHERE e.id = $1;

-- name: DeleteUncommittedImportBatch :execrows
DELETE FROM import_batches
WHERE id = $1 AND user_id = $2 AND status IN ('uploaded', 'previewed');
