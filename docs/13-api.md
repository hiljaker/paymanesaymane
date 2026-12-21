# API

> Status: reviewed · Kontrak sumber: `api/openapi.yaml` (OpenAPI 3.1, coverage 55/55 route)

## Konvensi

- Base path `/api/v1`; health `GET /healthz`, `GET /readyz`, `GET /metrics`.
- Sukses: `{ "data": ... }`; error: `{ "error": { "code", "message", "requestId" } }`.
- Auth: cookie `pmsm_session` (HttpOnly); mutasi cookie-authenticated wajib Origin di allowlist bila header Origin ada.
- Tanggal `YYYY-MM-DD` (LocalDate), nominal integer Rupiah utuh (int64), timestamp ISO-8601.
- Mutasi offline mendukung header `Idempotency-Key` (payload sama → respons tersimpan; payload beda → `409 IDEMPOTENCY_KEY_REUSED`).
- Import commit dan goal contribution juga mendukung `Idempotency-Key`.
- `GET /export` mengembalikan JSON `exportedAt`, `user`, `budgets`, `expenses`, `dayClosures`, `plannedItems`, `goals`, `goalContributions`, `importBatches`, dan `notificationPreferences` tanpa field password/hash. `GET /auth/session` publik untuk cek sesi tamu tanpa 401.

## Kelompok endpoint

| Kelompok | Endpoint |
| --- | --- |
| Auth | `GET /auth/session`, `POST /auth/register`, `/auth/login`, `/auth/logout`, `/auth/change-password`, `/auth/password-reset/request`, `/auth/password-reset/confirm` |
| Akun | `GET /me`, `DELETE /me`, `GET /export`, `GET /budgets/{id}/export.csv` |
| Budget | `GET/POST /budgets`, `GET/PATCH/DELETE /budgets/{id}`, `POST /budgets/{id}/complete`, `GET /budgets/{id}/state`, `POST /budgets/{id}/preview` |
| Expense | `GET/POST /budgets/{id}/expenses`, `PATCH/DELETE /expenses/{id}` |
| Rhythm | `POST /day-closures`, `DELETE /day-closures/{date}`, `GET /progress` |
| Komitmen | `GET/POST /planned-items`, `PATCH/DELETE /planned-items/{id}`, `GET /planned-items/occurrences`, `POST .../occurrences/{date}/pay`, `POST/DELETE .../occurrences/{date}/skip` |
| Goals | `GET/POST /goals`, `PATCH/DELETE /goals/{id}`, `GET/POST /goals/{id}/contributions`, `DELETE /goals/{id}/contributions/{cid}` |
| Impor | `POST/GET /imports`, `POST /imports/{id}/preview`, `/commit`, `/undo`, `GET /imports/{id}` (lanjutkan batch), `DELETE /imports/{id}` (batch belum dicatat) |
| Notifikasi | `POST/DELETE /push/subscriptions[/{id}]`, `POST /push/test`, `GET /push/vapid-public-key`, `GET/PUT /notification-preferences` |

## Kode error penting

- Validasi: `INVALID_REQUEST`, `INVALID_PERIOD`, `NO_ELIGIBLE_DAYS`, `PERIOD_EXCLUDES_EXPENSES`, `EXPENSE_OUTSIDE_PERIOD`, `INVALID_IMPORT_MAPPING`, `NO_ROWS_SELECTED`, `INVALID_NOTIFICATION_PREFERENCES`.
- Konflik: `BUDGET_ALREADY_CLOSED`, `SCHEDULE_HAS_PAID_OCCURRENCES`, `OCCURRENCE_SKIPPED`, `OCCURRENCE_ALREADY_PAID`, `GOAL_ARCHIVED`, `IMPORT_NOT_COMMITTABLE`, `IMPORT_DUPLICATE_ROW`, `IDEMPOTENCY_KEY_REUSED`, `IMPORTED_EXPENSE_LOCKED`.
- Lain: `UNAUTHENTICATED`, `NOT_FOUND`, `UNSUPPORTED_IMPORT_FILE`, `IMPORT_TOO_MANY_ROWS`, `PAYLOAD_TOO_LARGE`, `PUSH_NOT_CONFIGURED`, `NO_PUSH_SUBSCRIPTION`.

Validasi mesin: `make openapi-lint`.
