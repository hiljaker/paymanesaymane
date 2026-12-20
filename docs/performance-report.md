# Performance Report — Budget Engine & API

> Status: measured · Tanggal: 2026-12-20 · Lingkungan: Apple M1 (arm64), Go 1.24+ toolchain image, PostgreSQL 16 lokal via Docker (port host 5433), API lokal port 8080.

## 1. Benchmark Budget Engine (Go)

Perintah:

```sh
cd api && go test -run '^$' -bench BenchmarkCalculateBudgetStateLongTimeline -benchmem ./internal/domain/engine
```

Dataset benchmark: budget 366 hari (setiap hari aktif, Carry Forward), 1.000 expense, reserve Rp 12.000.000, reference date hari ke-181.

Hasil terukur:

```
BenchmarkCalculateBudgetStateLongTimeline-8   11937   97246 ns/op   113208 B/op   20 allocs/op
```

Interpretasi: satu perhitungan state penuh untuk timeline 366 hari + 1.000 expense memerlukan ~0,097 ms (jauh di bawah target SRS < 50 ms) dengan 20 alokasi.

## 2. Load Test API (dataset sintetis 300 expense)

Perintah (API hidup di `http://localhost:8080`, migrasi terbaru):

```sh
./scripts/load-test.sh -seed 300 -requests 150 -concurrency 8
```

Hasil terukur (JSON mentah):

```json
{
  "dataset_expenses": 300,
  "seed_seconds": 4.239216041,
  "state_read": {
    "concurrency": 8,
    "elapsed_s": 0.671373583,
    "p50_ms": 33.675917,
    "p95_ms": 64.508542,
    "p99_ms": 66.70825,
    "requests": 150,
    "rps": 223.42255310334423
  },
  "expense_write": {
    "concurrency": 8,
    "elapsed_s": 2.809682291,
    "p50_ms": 134.640292,
    "p95_ms": 228.527166,
    "p99_ms": 252.141417,
    "requests": 150,
    "rps": 53.38681902949717
  }
}
```

Catatan: angka di atas adalah pengukuran lokal satu mesin (termasuk overhead TLS-less HTTP dan Postgres Docker di mesin yang sama), bukan klaim produksi. Target SRS p95 GET state dan POST expense < 300 ms terpenuhi pada pengukuran ini.

## 3. Bundle web (audit)

Perintah: `cd web && pnpm build`, lalu ukur `.next/static/chunks`.

- Total `.next/static/chunks`: **1,6 MB** (17 file JS/CSS chunk; font TTF self-hosted berada di `.next/static/media`).
- Chunk JS terbesar: **420 KB** (`mi` MUI/React shared chunk), **224 KB**, **156 KB**, **120 KB**, **112 KB**.
- Semua halaman dirender statis (13 route app + manifest); tidak ada font Google Fonts (Plus Jakarta Sans & JetBrains Mono lokal).
- Rekomendasi lanjutan (bukan blocker): pertimbangkan `next/dynamic` untuk halaman `/import` dan dialog berat bila bundle budget mengetat; ukur ulang setelah perubahan.
