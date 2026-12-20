# Runbook Operasi

> Status: reviewed · Target: lokal, CI, Render/Vercel/Neon (langkah deploy membutuhkan akun pengguna)

## Prasyarat tools

Go 1.27+, Node 24+, pnpm 10+, Docker; tool Go di `$(go env GOPATH)/bin`: `sqlc`, `golangci-lint`, `gitleaks`, `gosec`, `govuchk` (govulncheck), `golang-migrate` (opsional karena ada `cmd/api` AUTO_MIGRATE).

## Setup lokal

```bash
cp .env.example .env
# isi SESSION_SECRET (min 32 byte), ALLOWED_ORIGINS, opsional RESEND_API_KEY & VAPID keys
make hooks
make db-up            # PostgreSQL 16; sesuaikan POSTGRES_PORT di .env (mis. 5433)
make migrate-up
make seed             # akun demo@paymanesaymane.test / pmsm-demo-12345
make api-run          # :8080
cd web && pnpm install && pnpm dev   # :3000
```

Jika port Postgres bentrok, set `POSTGRES_PORT=5433` di `.env` dan sesuaikan `DATABASE_URL`/`TEST_DATABASE_URL`.

## Environment penting

`ENV`, `PORT`, `DATABASE_URL`, `MIGRATIONS_DATABASE_URL`, `SESSION_SECRET`, `SESSION_TTL`, `ALLOWED_ORIGINS` (wajib production), `APP_BASE_URL`, `RESEND_API_KEY` (opsional; fallback log reset di development), `EMAIL_FROM`, `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT`, `RUN_WORKER`, `IMPORT_MAX_BYTES`, `BODY_LIMIT_BYTES`, `API_RATE_LIMIT_PER_MINUTE`, `AUTH_RATE_LIMIT_PER_MINUTE`, `LOG_LEVEL`, `AUTO_MIGRATE`.

Generate VAPID keypair (base64url) sebelum deploy, misalnya via `web-push`/Go helper; jangan commit `.env`.

## Worker reminder

- In-process: set `RUN_WORKER=true` pada service API (satu instance leader dijamin advisory lock Postgres).
- Terpisah: jalankan image API dengan command `/usr/local/bin/worker`.
- Worker tick 30 detik; daily close mengikuti `dailyCloseTime` pengguna, bill reminder H-N pada 09:00 lokal, weekly recap Senin 08:00 lokal; quiet hours dihormati; log unik mencegah kirim ganda.

## Deploy publik (sudah aktif)

- Web: https://paymanesaymane.vercel.app (Vercel, root directory `web`).
- API + worker: https://paymanesaymane-api.onrender.com (Render Docker service, `AUTO_MIGRATE=true`, `RUN_WORKER=true`).
- Database: Neon PostgreSQL.
- `ALLOWED_ORIGINS`/`APP_BASE_URL` = `https://paymanesaymane.vercel.app`; `NEXT_PUBLIC_API_URL` = `https://paymanesaymane-api.onrender.com`.

## Langkah deploy (referensi / redeploy)

1. **Neon**: buat project/database, ambil connection string `DATABASE_URL` + `MIGRATIONS_DATABASE_URL`; migrasi berjalan otomatis via `AUTO_MIGRATE=true` atau jalankan binary `/usr/local/bin/migrate up`.
2. **Render**: deploy Docker service dari `api/Dockerfile`, set env production (`ENV=production`, `SESSION_SECRET` acak 32+ byte, `ALLOWED_ORIGINS=https://<domain-vercel>`, `DATABASE_URL`, `RUN_WORKER=true`, VAPID, Resend opsional, `APP_BASE_URL`). Health check `/healthz`; siapkan `/readyz` untuk DB.
3. **Vercel**: project root `web`, env `NEXT_PUBLIC_API_URL=https://<domain-render>`, build `pnpm build`; pastikan `ALLOWED_ORIGINS` Render memuat domain Vercel dan cookie `Secure; SameSite=None` di production (`ENV=production`).
4. **Smoke test publik**: register/login demo, buat budget, catat expense, Tutup Buku, buka dashboard, cek `/healthz` `/readyz`, jalankan `pnpm audit:a11y`/Playwright terhadap URL publik bila diizinkan.

## Monitoring & troubleshooting

- Log JSON per request berisi `request_id`, method, route, status, durasi (tanpa PII).
- `/metrics` Prometheus (request count/latency, DB pool); scrape via `observability/prometheus.yml`.
- `govulncheck` dan `pnpm audit` saat upgrade dependency; jangan menaikkan versi tanpa menjalankan `make verify` + integration.
- Render free instance bisa tidur: reminder dapat tertunda sampai instance bangun; ini batasan infrastruktur, bukan kehilangan data karena log unik.
- Jika migrasi gagal: cek `MigrateStatus` (`make migrate-status`), jangan jalankan worker sebelum migrasi sukses.
