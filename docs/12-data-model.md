# Data Model

> Status: reviewed · Schema aktual: `api/migrations/000001..000004` + query `api/internal/repository/queries/*.sql`

## Tabel fakta

| Tabel | Isi utama | Constraint penting |
| --- | --- | --- |
| `users` | id, email, password_hash, timestamps | email UNIQUE |
| `sessions` | token_hash, user_id, expires_at, revoked_at | token_hash UNIQUE, FK cascade |
| `password_reset_tokens` | token_hash, expires_at, used_at | token_hash UNIQUE, FK cascade |
| `budgets` | name, amount, start_date, end_date, active_days_type/custom, allocation_mode, closed_at | amount>0, start<=end, span<366, custom days valid |
| `expenses` | budget_id, amount, occurred_on, category, note, import_batch_id, import_fingerprint | amount>0, category enum; UNIQUE parsial `(budget_id, import_fingerprint)` |
| `day_closures` | user_id, local_date | UNIQUE `(user_id, local_date)` |
| `planned_items` | direction, budget_id nullable, name, amount, category, note, frequency, interval, start/end date | expense wajib budget, income budget NULL; interval 1..120; FIXED interval 1 |
| `planned_item_occurrences` | planned_item_id, occurrence_date, status paid/skipped, expense_id | UNIQUE `(item, date)`; paid wajib expense, skipped tanpa expense; FK expense cascade |
| `goals` | name, target_amount, target_date, contribution_per_period, budget_id nullable, status ACTIVE/ARCHIVED | target>0, contribution>=0, budget FK SET NULL |
| `goal_contributions` | goal_id, user_id, amount, occurred_on, note, idempotency_key | amount>0; UNIQUE parsial `(user_id, idempotency_key)` |
| `import_batches` | user_id, budget_id, filename, status, columns, row_count, commit_key/hash/response | UNIQUE parsial `(user_id, commit_key)` |
| `import_rows` | batch_id, row_number, cells jsonb | PK `(batch_id, row_number)` |
| `idempotency_records` | user_id, endpoint, idempotency_key, request_hash, response_status, response_body | PK `(user_id, endpoint, idempotency_key)` |
| `push_subscriptions` | user_id, endpoint, p256dh, auth, active | UNIQUE `(user_id, endpoint)` |
| `notification_preferences` | boolean reminder, jam, quiet hours, timezone, bill_reminder_days | PK user_id; bill_reminder_days 1..7 |
| `notification_log` | user_id, kind, occurrence_key, sent_at | UNIQUE `(user_id, kind, occurrence_key)` |

## Derived state (tidak disimpan)

`safeToSpendToday`, `todayAllocation`, `reservedAmount`, `disposablePool`, `timeline`, `status/deficit`, occurrence (diturunkan dari schedule + exception), goal progress/overdue, week strip/streak/badge, dan pace pratinjau selalu dihitung engine/domain saat request.

## Aturan integritas

- Semua resource milik user ditegakkan lewat query/filter ownership; resource user lain → 404.
- Cascade delete user menghapus seluruh data; budget cascade ke expenses/import; expense hapus meng-cascade exception paid (occurrence kembali planned).
- Expense hasil impor terkunci dari edit/hapus manual selama batch committed.
