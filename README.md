# PayManeSayMane

Aplikasi web budgeting adaptif: satu angka yang jujur untuk dibelanjakan hari ini,
dihitung ulang dari fakta setiap kali pengeluaran, komitmen, atau setoran berubah.

> Database menyimpan fakta. Budget Engine murni menghitung konsekuensinya.

Status: **Sprint 1 (M0–M1) sedang berjalan** — spesifikasi, scaffold, dan Budget Engine.
Dokumentasi lengkap akan diisi di `docs/` mengikuti milestone.

## Struktur

```text
api/    Go API (Gin + pgx/sqlc + PostgreSQL)
web/    Next.js App Router + TypeScript
docs/   Spesifikasi produk, domain, arsitektur, dan bukti
```

## Prasyarat

- Go 1.27+
- Node.js 24+ dan pnpm 10+
- Docker + Docker Compose (PostgreSQL lokal)
- Tool Go di `$(go env GOPATH)/bin`: `sqlc`, `golang-migrate`, `golangci-lint`, `gitleaks`, `gosec`, `govulncheck`

## Quick start

```bash
cp .env.example .env
make hooks
make db-up
make api-run      # http://localhost:8080/healthz
make web-install
cd web && pnpm dev  # http://localhost:3000
```

## Perintah

```bash
make help
make verify        # format, vet, lint, test -race, build API + web
make test-integration
make security
make openapi-lint
```

## Dokumentasi

- [docs/](docs/) — indeks dokumen (sedang disusun)
