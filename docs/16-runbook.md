# Runbook Operasi

> Status: reviewed · Target: lokal, CI, Render/Vercel/Neon (langkah deploy membutuhkan akun pengguna)

## Prasyarat tools

Go 1.27+, Node 24+, pnpm 10+, Docker; tool Go di `$(go env GOPATH)/bin`: `sqlc`, `golangci-lint`, `gitleaks`, `gosec`, `govuchk` (govulncheck), `golang-migrate` (opsional karena ada `cmd/api` AUTO_MIGRATE).

## Setup lokal

```bash
cp .env.example .env
# isi SESSION_SECRET (min 32 byte), ALLOWED_ORIGINS, opsional RESEND_API_KEY
make hooks
make dev              # PostgreSQL + migrasi + API (:8080) + web (:3000)
# SEED=1 make dev     # sekaligus isi data demo (demo@paymanesaymane.test / pmsm-demo-12345)
```

`make dev` menyalakan container Postgres (sesuaikan `POSTGRES_PORT` di `.env`, mis. 5433), menunggu healthy, menjalankan migrasi, build dan menjalankan API, lalu `next dev` di :3000. Ctrl+C menghentikan API dan web; container database tetap hidup. Jika `web/node_modules` belum ada, dependency web dipasang otomatis.

Langkah manual tetap bisa dijalankan terpisah:

```bash
make db-up            # PostgreSQL 16
make migrate-up
make seed             # opsional: akun demo
make api-run          # :8080
cd web && pnpm install && pnpm dev   # :3000
```

Jika port Postgres bentrok, set `POSTGRES_PORT=5433` di `.env` dan sesuaikan `DATABASE_URL`/`TEST_DATABASE_URL`.

## Environment penting

`ENV`, `PORT`, `DATABASE_URL`, `MIGRATIONS_DATABASE_URL`, `SESSION_SECRET`, `SESSION_TTL`, `ALLOWED_ORIGINS` (wajib production), `APP_BASE_URL`, `RESEND_API_KEY` (opsional; fallback log reset di development), `EMAIL_FROM`, `IMPORT_MAX_BYTES`, `BODY_LIMIT_BYTES`, `API_RATE_LIMIT_PER_MINUTE`, `AUTH_RATE_LIMIT_PER_MINUTE`, `LOG_LEVEL`, `AUTO_MIGRATE`.

Jangan commit `.env` atau secret production.

## Deploy publik (sudah aktif)

- Web: https://paymanesaymane.vercel.app (Vercel, root directory `web`).
- API: https://paymanesaymane-api.onrender.com (Render Docker service, `AUTO_MIGRATE=true`).
- Database: Neon PostgreSQL.
- `ALLOWED_ORIGINS`/`APP_BASE_URL` = `https://paymanesaymane.vercel.app`; `NEXT_PUBLIC_API_URL` = `https://paymanesaymane-api.onrender.com`.

## Langkah deploy (referensi / redeploy)

1. **Neon**: buat project/database, ambil connection string `DATABASE_URL` + `MIGRATIONS_DATABASE_URL`; migrasi berjalan otomatis via `AUTO_MIGRATE=true` atau jalankan binary `/usr/local/bin/migrate up`. Backup database sebelum migration `000005_remove_push_reminders` yang menghapus tabel notifikasi.
2. **Render**: deploy Docker service dari `api/Dockerfile`, set env production (`ENV=production`, `SESSION_SECRET` acak 32+ byte, `ALLOWED_ORIGINS=https://<domain-vercel>`, `DATABASE_URL`, Resend opsional, `APP_BASE_URL`). Health check `/healthz`; siapkan `/readyz` untuk DB.
3. **Vercel**: project root `web`, env `NEXT_PUBLIC_API_URL=https://<domain-render>`, build `pnpm build`; pastikan `ALLOWED_ORIGINS` Render memuat domain Vercel dan cookie `Secure; SameSite=None` di production (`ENV=production`).
4. **Smoke test publik**: register/login demo, buat budget, catat expense, Tutup Buku, buka dashboard, cek `/healthz` `/readyz`, jalankan `pnpm audit:a11y`/Playwright terhadap URL publik bila diizinkan.

## Monitoring & troubleshooting

- Log JSON per request berisi `request_id`, method, route, status, durasi (tanpa PII).
- `/metrics` Prometheus (request count/latency, DB pool); scrape via `observability/prometheus.yml`.
- `govulncheck` dan `pnpm audit` saat upgrade dependency; jangan menaikkan versi tanpa menjalankan `make verify` + integration.
- Render free instance bisa tidur setelah idle; request pertama setelah tidur mengalami cold start. Tidak ada worker atau reminder terjadwal (ADR-0009).
- Jika migrasi gagal: cek `MigrateStatus` (`make migrate-status`) dan perbaiki sebelum menjalankan API.
