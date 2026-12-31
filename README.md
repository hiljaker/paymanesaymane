# PayManeSayMane

Aplikasi web budgeting adaptif: satu angka jujur untuk dibelanjakan hari ini, dihitung ulang deterministik dari anggaran, komitmen berulang, goals, dan pengeluaran aktual.

> Database menyimpan fakta. Budget Engine murni menghitung konsekuensinya.

## Fitur

- Auth email + kata sandi (session cookie HttpOnly), reset password via Resend opsional.
- Budget dengan Carry Forward/Rebalance, hari aktif, timeline, hero safe-to-spend, quick-add + dampak before/after.
- Tutup Buku harian, ritme mingguan, rapor mingguan, stiker milestone.
- Komitmen berulang/tagihan & pemasukan terencana, goals/sinking funds + setoran, pratinjau "Boleh Belanja?" + pace indicator.
- Impor mutasi CSV/XLSX dengan mapping, preview, dedupe fingerprint, commit idempoten, dan undo batch.
- PWA installable + antrean mutasi offline IndexedDB dengan replay idempoten.
- Tema terang/gelap The Sticker Ledger, aksesibilitas WCAG 2.1 AA, ekspor CSV/JSON dan hapus akun.

## Struktur

```text
api/        Go 1.27 modular monolith (Gin, pgx/v5, sqlc, PostgreSQL 16, migrations, seed)
web/        Next.js 16 App Router + TypeScript strict + MUI 9 + TanStack Query + PWA
docs/       Spesifikasi produk/domain, arsitektur, laporan, ADR, screenshot
scripts/    E2E API, load test, E2E browser
observability/  Konfigurasi Prometheus
```

## Prasyarat

- Go 1.27+, Node.js 24+, pnpm 10+, Docker + Docker Compose
- Tool Go di `$(go env GOPATH)/bin`: `sqlc`, `golangci-lint`, `gitleaks`, `gosec`, `govulncheck`

## Quick start

```bash
cp .env.example .env       # isi SESSION_SECRET; opsional RESEND
make hooks
make dev                   # PostgreSQL + migrasi + API (:8080) + web (:3000)
```

Gunakan `SEED=1 make dev` untuk sekaligus mengisi data demo (`demo@paymanesaymane.test / pmsm-demo-12345`). Ctrl+C menghentikan API dan web; container database tetap hidup. Jika `web/node_modules` belum ada, dependency web dipasang otomatis.

Langkah manual tetap tersedia:

```bash
make db-up                 # PostgreSQL 16 lokal
make migrate-up
make seed                  # opsional: data demo
make api-run               # http://localhost:8080
make web-install
cd web && pnpm dev         # http://localhost:3000
```

Jika port Postgres 5432 terpakai, set `POSTGRES_PORT=5433` dan sesuaikan URL di `.env`.

## Perintah utama

```bash
make help
make verify                # format, vet, lint, test -race, build API + web
make test-integration      # integration Go dengan PostgreSQL test
make test-e2e              # E2E API live (4 skenario)
make test-load             # load test API (butuh server hidup)
make test-browser          # Playwright E2E + axe (butuh web/API hidup)
make security              # gitleaks + gosec + govulncheck
make openapi-lint          # validasi OpenAPI + coverage 51/51
make obs-up                # opsional: API + Prometheus via compose profile
```

## Dokumentasi

Mulai dari [docs/README.md](docs/README.md). Dokumen kunci:

- [Arsitektur](docs/11-architecture.md) · [Data model](docs/12-data-model.md) · [API](docs/13-api.md)
- [Strategi tes](docs/14-test-strategy.md) · [Acceptance](docs/15-acceptance.md) · [Runbook](docs/16-runbook.md)
- [Case study](docs/17-case-study.md) · [Laporan performa](docs/performance-report.md) · [Security review](docs/security-review.md)
- [Visual QA & screenshot](docs/visual-qa.md) · [Checklist aksesibilitas](docs/accessibility-checklist.md)

## Deploy publik

- Web: https://paymanesaymane.vercel.app
- API: https://paymanesaymane-api.onrender.com (`/healthz`, `/readyz`, `/metrics`)
- Database: Neon PostgreSQL; smoke test Playwright + axe terhadap URL produksi lulus 2/2.
- Self-hosted (home server `tabebuya`): https://paymanesaymane.hzr.web.id via Cloudflare Tunnel + Postgres 18 lokal; deploy otomatis dari GitHub Actions. Detail di [deploy/home-server/README.md](deploy/home-server/README.md).

Sprint 1–8 selesai.
