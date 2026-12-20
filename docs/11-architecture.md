# Arsitektur Sistem

> Status: reviewed · Depends on: SRS, ADR

## Ringkasan

PayManeSayMane adalah monorepo dengan dua aplikasi:

- `api/` — modular monolith Go 1.27 memakai Gin, pgx/v5, sqlc, dan golang-migrate. Berisi HTTP handler, service use-case, repository, domain murni, worker reminder, dan CLI seed/migrate/loadtest.
- `web/` — Next.js 16 App Router (React 19, TypeScript strict, MUI 9, TanStack Query 5, RHF + Zod, Zustand) sebagai PWA installable.

Prinsip inti: **database menyimpan fakta; Budget Engine murni menghitung state turunan**. Frontend tidak menghitung engine; semua angka berasal dari API.

## Alur data

```text
Browser/PWA -> Next.js (RSC + client pages) -> REST /api/v1 (cookie session)
                                                   |
                                                   v
                                      Gin middleware (request ID, log,
                                      security headers, CORS/Origin, body limit,
                                      rate limit, session auth, idempotency)
                                                   |
                                                   v
                          Handler -> Service -> Repository (sqlc/pgx) -> PostgreSQL 16
                                       |
                                       +-> domain/budget, expense, engine, progress,
                                           planned, goal, importer (murni, tanpa I/O)
                                       +-> platform/{password,securetoken,mailer,push,observability}
                                       +-> worker reminder (in-process RUN_WORKER atau cmd/worker)
```

## Modul domain murni

- `domain/value`: Money (IDR int64), LocalDate, BudgetPeriod, ActiveDays, AllocationMode, ExpenseCategory.
- `domain/budget`, `domain/expense`: entity + invariant.
- `domain/engine`: Carry Forward, Rebalance, impact before/after + next active day, preview/pace.
- `domain/progress`: Tutup Buku, strip minggu, streak, badge.
- `domain/planned`: recurrence FIXED/WEEKLY/MONTHLY/YEARLY + clamp tanggal + reserve komitmen.
- `domain/goal`: goal, kontribusi, progress turunan, reserve per periode.
- `importer`: parser CSV/XLSX, mapping, normalisasi locale Indonesia, fingerprint dedupe.

## Keamanan & operasional

- Cookie `pmsm_session` HttpOnly/SameSite Lax (dev/test) atau None+Secure (production); token opaque di-hash di DB; rotasi sesi login; Argon2id; CSRF/Origin allowlist; rate limit auth; body limit 1 MiB dan import 5 MiB; strict JSON decoder.
- Idempotency-Key disimpan per `(user_id, endpoint, key)` dengan hash payload.
- Observability: slog JSON dengan request_id tanpa PII, `/healthz`, `/readyz` (ping DB), `/metrics` Prometheus; OTel exporter belum diimplementasikan (opsional).
- Worker reminder memakai Postgres advisory lock agar satu leader; pengiriman Web Push via VAPID; Resend opsional untuk reset password.

## Topologi deploy target

- Web: Vercel (`NEXT_PUBLIC_API_URL` ke API publik).
- API + worker: Render (Docker `api/Dockerfile`, `AUTO_MIGRATE=true`, `RUN_WORKER=true` atau service worker terpisah `cmd/worker`).
- Database: Neon PostgreSQL (atau Postgres terkelola lain).
- Lokal/CI: Docker Compose PostgreSQL 16; opsional `docker-compose.observability.yml` untuk Prometheus.
