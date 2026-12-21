# Software Requirements Specification (SRS) — PayManeSayMane v1

> Status: reviewed · Depends on: PRD, domain docs, ADR

## 1. System scope

Sistem terdiri dari:

1. **Web client** (`web/`): Next.js App Router + TypeScript, PWA, tampilan The Sticker Ledger.
2. **API** (`api/`): Go + Gin, sumber kebenaran angka, autentikasi, orkestrasi use case.
3. **Budget Engine** (`api/internal/domain/...`): paket murni tanpa I/O dan tanpa wall-clock.
4. **PostgreSQL 16**: penyimpanan fakta, session, staging impor, idempotency, langganan push.
5. **Scheduler/worker** ringan: loop reminder di dalam proses API (`RUN_WORKER=true`) atau `cmd/worker` terpisah dengan Postgres advisory lock.
6. **Deploy**: Vercel web, Render API, Neon PostgreSQL. Lokal: Docker Compose Postgres.

Prinsip arsitektur: database menyimpan fakta; state turunan dihitung ulang; frontend tidak menghitung engine.

## 2. Functional requirements (SRS)

### Auth & akun

| ID | Requirement |
| --- | --- |
| SRS-AUTH-01 | `POST /api/v1/auth/register` membuat user dengan email unik + kata sandi (min 12 karakter, divalidasi) yang di-hash Argon2id. |
| SRS-AUTH-02 | `POST /api/v1/auth/login` membuat session opaque acak (disimpan sebagai hash di DB, TTL `SESSION_TTL`) dan menetapkan cookie `pmsm_session` (`HttpOnly`, `Secure` di produksi, `SameSite=Lax`, `Path=/`). Rotasi session saat login. |
| SRS-AUTH-03 | `POST /api/v1/auth/logout` mencabut session aktif; `GET /api/v1/me` mengembalikan profil; `GET /api/v1/auth/session` melaporkan status sesi tanpa 401 untuk tamu. |
| SRS-AUTH-04 | `POST /api/v1/auth/change-password` memverifikasi kata sandi lama, mengganti hash, dan mencabut seluruh session lain. |
| SRS-AUTH-05 | `POST /api/v1/auth/password-reset/request` + `POST /api/v1/auth/password-reset/confirm` memakai token sekali pakai ber-TTL; respons request selalu generik; pengiriman lewat Resend bila `RESEND_API_KEY` ada, selain itu tautan ditulis ke log hanya saat `ENV=development`. |
| SRS-AUTH-06 | `GET /api/v1/export` (JSON cadangan + CSV per budget) dan `DELETE /api/v1/me` (hapus cascade seluruh data user) memerlukan konfirmasi kata sandi. |
| SRS-AUTH-07 | Semua endpoint terautentikasi mengembalikan `401 UNAUTHENTICATED` bila session kosong/kedaluwarsa; resource milik user lain `404 NOT_FOUND` (anti-enumeration). |
| SRS-AUTH-08 | Mutasi cookie-authenticated wajib lolos pemeriksaan `Origin`/CSRF; rate limit login/register/reset per IP + email; body JSON maksimum 1 MiB. |

### Budget & urutan

| ID | Requirement |
| --- | --- |
| SRS-BUD-01 | `GET/POST /api/v1/budgets`, `GET/PATCH/DELETE /api/v1/budgets/{id}`, `POST /api/v1/budgets/{id}/complete`. |
| SRS-BUD-02 | Validasi: `amount > 0`, `startDate <= endDate`, span ≤ 366 hari, minimal 1 hari aktif, mode valid, nama 1–100 karakter. |
| SRS-BUD-03 | `PATCH` periode ditolak `400 PERIOD_EXCLUDES_EXPENSES` bila ada expense di luar periode baru; semua mutasi budget/expense setelah `closedAt` ditolak `409 BUDGET_ALREADY_CLOSED`. |
| SRS-BUD-04 | `POST /complete` hanya boleh saat periode berjalan (`400 BUDGET_NOT_STARTED`/`BUDGET_PERIOD_ELAPSED`); idempoten bila sudah tertutup. |
| SRS-BUD-05 | `GET /api/v1/budgets/{id}/state?date=YYYY-MM-DD` mengembalikan `BudgetState` pada reference date (fallback tanggal hari ini menurut zona klien tidak dilakukan; bila `date` kosong server memakai tanggal UTC saat ini dan mendokumentasikannya). |

### Expense, impact, preview

| ID | Requirement |
| --- | --- |
| SRS-EXP-01 | `GET/POST /api/v1/budgets/{id}/expenses`, `PATCH/DELETE /api/v1/expenses/{id}`; POST/PATCH menerima `referenceDate` opsional; DELETE menerima `?date=`. |
| SRS-EXP-02 | Validasi expense: amount > 0, `occurredOn` di dalam periode budget, kategori valid, catatan ≤ 200 karakter; tanggal di luar periode `400 EXPENSE_OUTSIDE_PERIOD`. |
| SRS-EXP-03 | Respons mutasi expense berisi `expense`, `state`, dan `impact` (`before`, `after`, `nextActiveDay`); `PATCH` kosong mengembalikan state tanpa impact. |
| SRS-EXP-04 | `POST /api/v1/budgets/{id}/preview` menerima nominal hipotetis + `date` dan mengembalikan before/after, `nextActiveDay`, `pace` tanpa menulis DB. |
| SRS-EXP-05 | Engine mengembalikan `safeToSpendToday >= 0`, `remainingBudget` boleh negatif, `status` dan `deficit` sesuai mode alokasi; input tidak dimutasi dan urutan expense tidak memengaruhi hasil. |

### Review rhythm

| ID | Requirement |
| --- | --- |
| SRS-RHY-01 | `POST /api/v1/day-closures` body `{ "date": "YYYY-MM-DD" }` idempoten: `201` saat dibuat, `200` bila sudah ada; tanggal > `referenceDate` atau lebih dari 7 hari ke belakang ditolak (`400 INVALID_CLOSURE_DATE`). |
| SRS-RHY-02 | `DELETE /api/v1/day-closures/{date}` mengembalikan `204`, atau `404 CLOSURE_NOT_FOUND`. |
| SRS-RHY-03 | `GET /api/v1/progress?date=YYYY-MM-DD` mengembalikan week (7 hari, target, closedCount, achieved, applicable), streak, total closure, badge, `hasActiveBudget`. |
| SRS-RHY-04 | Progress dihitung dari fakta saat request; tidak ada tabel progress/streak/badge. |

### Komitmen & recurrence

| ID | Requirement |
| --- | --- |
| SRS-COM-01 | `GET/POST /api/v1/planned-items`, `PATCH/DELETE /api/v1/planned-items/{id}`; item expense wajib menyertakan `budgetId` milik user; item income user-level. |
| SRS-COM-02 | `GET /api/v1/planned-items/occurrences?from=&to=` menurunkan occurrence dari schedule + exception; tiap occurrence berisi tanggal, nominal, status (`PLANNED`/`PAID`/`SKIPPED`/`OVERDUE`), `expenseId` bila paid. |
| SRS-COM-03 | `POST /api/v1/planned-items/{id}/occurrences/{date}/pay` idempoten dalam satu transaksi: membuat expense (atau memakai `expenseId` yang diberikan) + exception `paid`; mengembalikan state/impact budget. `skip` dan `unskip` mengelola exception `skipped`. |
| SRS-COM-04 | Reserve = total occurrence expense belum dibayar dalam periode budget; engine mengurangi reserve dari `disposablePool`. |

### Goals

| ID | Requirement |
| --- | --- |
| SRS-GOAL-01 | `GET/POST /api/v1/goals`, `PATCH/DELETE /api/v1/goals/{id}`; field: nama, targetAmount > 0, targetDate, contributionPerPeriod ≥ 0, budgetId opsional milik user, status aktif/terarsip. |
| SRS-GOAL-02 | `POST /api/v1/goals/{id}/contributions` mencatat setoran (amount > 0, occurredOn, `Idempotency-Key` didukung) dan mengembalikan progress terbaru; `GET /api/v1/goals/{id}/contributions` menampilkan riwayat. |
| SRS-GOAL-03 | Reserve setoran goal tertaut = `contributionPerPeriod` yang belum disetor untuk periode budget berjalan; mengurangi `disposablePool`. |

### Impor mutasi

| ID | Requirement |
| --- | --- |
| SRS-IMP-01 | `POST /api/v1/imports` (multipart `file`, `budgetId`) menerima CSV/XLSX ≤ 5 MB dan ≤ 5.000 baris; file tidak didukung → `400 UNSUPPORTED_IMPORT_FILE`; melebihi batas → `413`. |
| SRS-IMP-02 | `POST /api/v1/imports/{id}/preview` menerima mapping kolom dan mengembalikan baris ternormalisasi, error per baris, dan penanda duplikat (fingerprint sudah ada di impor sebelumnya). |
| SRS-IMP-03 | `POST /api/v1/imports/{id}/commit` menerima baris terpilih + kategori massal, membuat expense dalam satu transaksi dengan `importBatchId` + fingerprint, dan idempoten per `Idempotency-Key`. |
| SRS-IMP-04 | `POST /api/v1/imports/{id}/undo` menghapus hanya expense milik batch tersebut; ditolak `409 BUDGET_ALREADY_CLOSED` bila budget sudah ditutup; `GET /api/v1/imports` menampilkan riwayat. |

### PWA & offline

| ID | Requirement |
| --- | --- |
| SRS-PWA-01 | Service worker menyimpan app shell dan mendukung antrean mutasi expense/closure di IndexedDB dengan `Idempotency-Key` yang dibuat klien. |
| SRS-PWA-02 | API menyimpan idempotency record per `(userId, key, endpoint)` berisi hash request + response; replay request sama mengembalikan response tersimpan; payload berbeda dengan key sama → `409 IDEMPOTENCY_KEY_REUSED`. |
| SRS-PWA-03 | Setelah reconnect, antrean dikirim berurutan; konflik (budget ditutup/404/validasi) menampilkan pesan dan tidak menghapus draft tanpa persetujuan pengguna. |

### Push reminders

| ID | Requirement |
| --- | --- |
| SRS-PUSH-01 | `POST /api/v1/push/subscriptions` menyimpan langganan (endpoint, keys, userAgent); `DELETE /api/v1/push/subscriptions/{id}` menonaktifkan; `POST /api/v1/push/test` mengirim notifikasi uji. |
| SRS-PUSH-02 | `GET/PUT /api/v1/notification-preferences` mengatur `dailyCloseEnabled`, `dailyCloseTime`, `billReminderEnabled`, `billReminderDays` (H-1/H), `weeklyRecapEnabled`, `quietHoursStart/End`, `timezone`. |
| SRS-PUSH-03 | Scheduler (tick 30–60 detik) menentukan notifikasi jatuh tempo menurut timezone pengguna, menghormati quiet hours dan preferensi, mencatat `notification_log` unik per `(userId, kind, occurrenceKey)`, lalu mengirim Web Push dengan VAPID. |
| SRS-PUSH-04 | Subscription yang mengembalikan 404/410 dinonaktifkan otomatis. Scheduler aman berjalan dengan advisory lock sehingga satu leader per waktu. |

## 3. Data requirements

- Semua tabel milik user memiliki `user_id`/relasi kepemilikan yang ditegakkan query; FK mendukung cascade untuk hapus akun.
- Money disimpan `BIGINT` (IDR utuh); tanggal kalender `DATE`; timestamp `TIMESTAMPTZ`.
- Constraint penting: `amount > 0`, `CHECK (start_date <= end_date)`, unique `(user_id, local_date)` untuk closure, unique `(schedule_id, occurrence_date)` untuk exception, unique fingerprint per batch/target, unique `(user_id, key, endpoint)` untuk idempotency, unique `(user_id, kind, occurrence_key)` untuk notification log.
- Derived state tidak punya kolom/tabel: alokasi, safe-to-spend, timeline, status, progress, streak, badge, goal progress.

## 4. API conventions

- Base path `/api/v1`; health `GET /healthz`, readiness `GET /readyz`, metrics `GET /metrics`.
- Sukses: `{ "data": ... }`. Error: `{ "error": { "code": "...", "message": "...", "requestId": "..." } }`.
- `X-Request-ID` dipakai ulang bila valid; jika tidak, dibuat baru.
- List endpoint mendukung pagination (`limit`, `cursor`) dan filter yang dibutuhkan; batas `limit` ≤ 100.
- Kontrak sumber: `api/openapi.yaml`.

## 5. Security requirements

- Hash kata sandi Argon2id dengan parameter terdokumentasi; token session/reset/idempotency disimpan sebagai hash atau data yang tidak sensitif bila sesuai desain.
- Cookie session tidak dapat dibaca JavaScript; token tidak disimpan di `localStorage`.
- Validasi input di batas HTTP + domain; ukuran body/import dibatasi.
- Tidak mencatat email, nominal, catatan, token, atau isi file di log produksi.
- Header keamanan dasar (CSP yang kompatibel dengan Next.js, X-Content-Type-Options, Referrer-Policy, frame-ancestors).
- Rate limit untuk endpoint auth dan batas global per user/API key walaupun v1 hanya user session.
- Dependensi dipindai (`govulncheck`, `gosec`, `gitleaks`) dan di-upgrade bila rentan.

## 6. Privacy

- Data minimal: email, hash kata sandi, fakta keuangan yang dimasukkan pengguna.
- Ekspor & hapus akun tersedia; penghapusan cascade dan tidak menyisakan data pribadi di tabel fakta.
- Data demo/sintetis untuk screenshot dan load test; tidak memuat PII nyata.

## 7. Observability & operations

- Structured log JSON (`slog`) dengan `requestId`, `method`, `path`, `status`, durasi; tanpa PII.
- `/healthz` (liveness), `/readyz` (cek DB), `/metrics` (Prometheus: request count/latency by route/status, DB pool).
- OTel tracing opsional via env (`OTEL_EXPORTER_OTLP_ENDPOINT`), tidak wajib untuk v1.
- Graceful shutdown dengan timeout; mode worker dapat dijalankan in-process (`RUN_WORKER=true`) atau terpisah (`cmd/worker`).
- Keterbatasan Render free (instance tidur) dicatat di runbook: reminder bisa tertunda sampai instance bangun.

## 8. Performance targets (untuk diukur di M6/M7)

- Perhitungan engine tipikal (≤ 1 tahun timeline, ribuan expense) < 50 ms di server; benchmark Go dilaporkan.
- GET state dan POST expense p95 < 300 ms pada dataset load test sintetis (target yang diukur aktual, bukan klaim).
- Frontend: bundle route utama diukur dan dilaporkan; font self-hosted.

## 9. Testing requirements

- Unit + table-driven test untuk value object, entity, engine, progress, recurrence, parser impor.
- Property-based test (`rapid`) untuk invariant engine (konservasi, non-negatif, reversibility, order independence, idempotence, isolasi).
- Integration test dengan PostgreSQL (`TEST_DATABASE_URL`) untuk constraint, transaksi, ownership, konkurensi.
- Contract/handler test HTTP; E2E API; Playwright E2E + axe.
- Security test: IDOR lintas user, session, CSRF/Origin, rate limit, XSS, PII log.
- Load test/benchmark dengan dataset sintetis.

## 10. Out of scope

Mengikuti non-goals project brief (mobile native, bank/e-wallet, AI/OCR, multi-currency, household, envelope per kategori, nasihat keuangan).
