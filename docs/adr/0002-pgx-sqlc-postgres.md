# ADR-0002 — PostgreSQL, pgx/v5, sqlc, dan golang-migrate

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Fakta keuangan membutuhkan constraint kuat, transaksi, row lock, dan query yang dapat diaudit. Jatahin memakai GORM dengan `AutoMigrate` opsional yang tercatat tidak mereproduksi seluruh `CHECK` dan index. Rebuild ingin query SQL eksplisit dan type-safe.

## Keputusan

- PostgreSQL 16 (Docker Compose lokal, Neon di produksi).
- Akses data memakai `pgx/v5` + query SQL di `api/internal/repository/queries` yang digenerate dengan `sqlc`.
- Schema dikelola migration SQL `api/migrations` via `golang-migrate` (embed di `cmd/migrate`); aplikasi tidak memakai AutoMigrate.
- Semua operasi DB menerima `context.Context`; transaksi multi-tabel dikelola service; ownership ditegakkan di query/repository.

## Konsekuensi

- Generated code `sqlc` di-commit; CI memeriksa `sqlc generate` tidak menghasilkan diff.
- Perubahan schema wajib migration up/down + integration test.
- Lebih banyak SQL ditulis manual dibanding ORM; sebagai gantinya query terlihat dan constraint teruji.

## Alternatif ditolak

- GORM: CRUD cepat, tetapi mudah menghasilkan N+1/implicit behavior dan AutoMigrate tidak cocok sebagai sumber schema produksi.
- Prisma/Drizzle di layer Next.js: memindahkan sumber kebenaran ke frontend/server JS.
