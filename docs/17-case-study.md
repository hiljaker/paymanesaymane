# Case Study — PayManeSayMane

> Status: reviewed · Semua angka adalah hasil pengukuran lokal yang dapat direproduksi (bukan klaim produksi).

## Masalah

Anggaran bulanan statis mudah rusak oleh pengeluaran yang tidak merata. PayManeSayMane membalik pertanyaannya menjadi satu angka harian: **berapa yang aman dibelanjakan hari ini**, dihitung ulang deterministik dari anggaran, komitmen, goals, dan pengeluaran aktual.

## Keputusan teknis utama

1. **Database menyimpan fakta, engine murni menghitung turunan** — tidak ada kolom/tabel derived state; invariant diuji property-based dengan rapid.
2. **Go modular monolith + PostgreSQL + sqlc** — query eksplisit, transaksi atomik untuk pembayaran komitmen/impor, mudah diuji integrasi.
3. **Next.js + MUI dengan design system "The Sticker Ledger"** — visual neo-brutalist yang konsisten terang/gelap, font self-hosted, aksesibilitas diukur otomatis.
4. **Offline-first & push** — antrean mutasi IndexedDB + `Idempotency-Key`, Web Push VAPID + scheduler ber-advisory lock.
5. **Impor mutasi yang jujur** — parser locale Indonesia (CSV/XLSX), clamp tanggal, dedupe fingerprint beraudit, undo batch.

## Bukti terukur

- **Engine**: benchmark Go 366 hari + 1.000 expense = **97.246 ns/op**, 20 allocs/op (target <50 ms).
- **Load test lokal** (Postgres Docker satu mesin, 300 expense, 150 request, concurrency 8): GET state **p95 64.5 ms / 223 rps**, POST expense **p95 228.5 ms / 53 rps**.
- **Pengujian**: 47 unit/component web test, integration Go penuh -race, 4 E2E API live, 2 Playwright+axe E2E; semua lulus.
- **Aksesibilitas**: 40 scan axe (10 rute × desktop/mobile × terang/gelap) = **0 pelanggaran** critical/serious; WCAG checklist di `accessibility-checklist.md`.
- **Keamanan**: gitleaks 0 leak, gosec 0 issue, govulncheck 0 vulnerability; Argon2id, cookie HttpOnly, CSRF/Origin, rate limit, IDOR 404.
- **Web**: bundle chunk total **1,6 MB**; 13 halaman statis; Lighthouse PWA **1.0**; 11 screenshot di `docs/screenshots/`.

## Pembelajaran

- Memisahkan engine murni dari service/repository membuat reserve komitmen/goals dan pratinjau bisa diuji cepat dan dipakai ulang; bug utama yang ditemukan di review adalah mapping error klien dan role ARIA pada kalender, keduanya tertangkap test/axe.
- Idempotency butuh perhatian pada konkurensi: unique DB saja tidak cukup untuk mencegah dua handler paralel; lock per-key + recheck respons menyelesaikannya (dan keterbatasan multi-instance dicatat).
- Upaya awal memakai excelize v2.10.0 ditolak govulncheck (10 CVE); upgrade ke v2.11.1 menyelesaikan tanpa mengubah kode parser.
- Pengukuran nyata lebih dipercaya daripada asumsi: Playwright/axe menemukan isu yang lolos dari unit test, dan benchmark menunjukkan target performa terlampaui jauh.

## Deploy publik

- Web: https://paymanesaymane.vercel.app
- API: https://paymanesaymane-api.onrender.com (`/healthz`, `/readyz`, `/metrics`)
- Database: Neon PostgreSQL (migrasi otomatis saat startup API).

## Keterbatasan

- Deploy publik aktif: Vercel (web), Render (API + worker embedded), Neon (PostgreSQL); smoke test Playwright + axe lulus terhadap URL produksi.
- Rate limiter & idempotency lock multi-instance memakai mekanisme per-proses; skala besar perlu Redis/DB lock transaksional.
- OTel exporter opsional belum diaktifkan; uji screen reader manual dan penetrasi eksternal belum dilakukan.
