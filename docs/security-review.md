# Security Review — PayManeSayMane v1

> Status: reviewed · Terakhir diverifikasi: 2026-12-20 · Cakupan: API Go, web Next.js, CI security gates

## Ringkasan kontrol

| Area | Implementasi | Bukti |
| --- | --- | --- |
| Kata sandi | Argon2id (19 MiB, t=2, p=1), validasi min 12 karakter huruf+angka | `internal/platform/password`, test handler/auth |
| Sesi | Token opaque acak, disimpan hash di DB, cookie `pmsm_session` HttpOnly + SameSite Lax (dev/test) / None+Secure (production), rotasi saat login, revoke saat logout/ganti password | `internal/service/auth_service.go`, integration test auth |
| CSRF/Origin | Mutasi cookie-authenticated wajib Origin di allowlist (bila dikirim) | `middleware.RequireAllowedOrigin`, integration test |
| Rate limit | Rate limiter in-memory per IP untuk register/login/reset | `middleware.RateLimit`, config |
| Otorisasi | Semua query resource memfilter `user_id`/ownership; resource user lain 404 | integration tests IDOR auth/planning/import |
| Input | Strict JSON decoder (`DisallowUnknownFields`), batas body 1 MiB, upload impor 5 MiB, batas baris 5.000, validasi Zod di web | `pkg/httpapi`, `importer`, test parser |
| Upload | Hanya CSV/XLSX; PDF/format lain ditolak; file diproses di memori, baris disimpan staging, tidak ada file mentah permanen | `internal/importer`, integration impor |
| Idempotency | `Idempotency-Key` per user+endpoint+key, hash payload, replay sama, payload beda 409 | `middleware.Idempotency`, integration test |
| Push | VAPID keys hanya di env; subscription endpoint divalidasi; 404/410 dinonaktifkan | `platform/push`, integration notifikasi |
| Secret | `.env` gitignored; gitleaks scan source tanpa git history; tidak ada token di localStorage | `.gitleaks.toml`, `.gitignore`, `make security` |
| Header | Security headers middleware, CORS allowlist, body limit | `middleware.SecurityHeaders` |
| Logging | slog JSON dengan request_id; tanpa email/nominal/catatan/token | `middleware.Logger` |

## Hasil scan (lokal, 2026-12-20)

- `gitleaks detect --no-git --redact --config .gitleaks.toml`: lihat log `make security` (0 leak).
- `gosec -quiet -exclude-dir=internal/repository/sqlcgen ./...`: 0 issue (exit 0).
- `govulncheck ./...`: `No vulnerabilities found` setelah upgrade `excelize v2.11.1` dan `webpush-go v1.4.0`.
- CI job **Security** hijau pada PR #3–#6.

## Batasan yang diketahui

- Rate limiter in-memory per instance API; untuk multi-instance penuh perlu Redis (di luar scope v1).
- Idempotency lock konkuren di dalam satu instance memakai mutex + unique DB; beban multi-instance paralel dengan key sama dapat menghasilkan salah satu 409 (tidak menggandakan efek).
- Belum ada uji penetrasi eksternal; fokus v1 adalah kontrol aplikasi dan dependency scanning.
