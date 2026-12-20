# Strategi Pengujian

> Status: reviewed · Bukti aktual per 2026-12-20

## Piramida

1. **Unit & property test domain Go** (`go test -race ./...`): value object, budget/expense, engine Carry Forward/Rebalance/impact/preview/pace, property rapid (konservasi pool, safe-to-spend ≥0, order independence, reversibility), recurrence clamp/kabisat, reserve komitmen/goal, parser/importer normalize + fingerprint.
2. **Contract & handler test**: error envelope, strict JSON, Origin/CSRF, rate limit, ownership anti-enumeration, auth cookie.
3. **Integration test PostgreSQL** (`go test -race -tags=integration -p 1 ./...`): constraint, transaksi atomik pay/skip/unskip, goal idempotency, import commit/undo/konkurensi, migrasi up/down/up versi terbaru, idempotency middleware, scheduler reminder + dedupe + quiet hours, ownership 404.
4. **E2E API live** (`make test-e2e`): core flow, planning, import, reliability (idempotency + notifikasi); 4 test lulus terhadap binary API hidup + Postgres.
5. **Component/unit web** (`pnpm test`, Vitest + RTL + MSW + fake-indexeddb): 14 file test, 47 test lulus.
6. **Browser E2E + axe** (`cd web && pnpm exec playwright test`): 2 test lulus memakai Chrome lokal (register → budget → quick-add → impact → Tutup Buku → settings + axe halaman publik/terautentikasi).
7. **Audit aksesibilitas** (`pnpm audit:a11y`): 40 scan (10 rute × desktop/mobile × terang/gelap), 0 pelanggaran critical/serious.
8. **Keamanan** (`make security`): gitleaks 0 leak, gosec 0 issue, govulncheck no vulnerabilities.
9. **Benchmark & load test**: benchmark engine 97 µs/op (366 hari, 1.000 expense); load test lokal 300 expense (state read p95 64.5 ms, write p95 228.5 ms).

## Gate lokal & CI

- Pre-commit: gofmt + go vet (Go), eslint + typecheck (web). Commit message wajib `type(PMSM-xx): ...`.
- Pre-push: `make verify`.
- CI 5 checks wajib: Backend (lint/vet/test/build + integration Postgres), Frontend (install/lint/typecheck/test/build), Security, OpenAPI, SQLC.

## Batasan

- Load test adalah pengukuran lokal satu mesin, bukan SLA produksi.
- Playwright belum dijalankan di CI (hanya lokal/produksi) karena kebutuhan browser/service; smoke test produksi 2026-12-20 lulus 2/2 terhadap https://paymanesaymane.vercel.app.
