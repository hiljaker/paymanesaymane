# PayManeSayMane — Dokumentasi

PayManeSayMane adalah aplikasi web budgeting adaptif (Jatahin 2.0, dibangun ulang dari nol):
satu angka jujur untuk dibelanjakan hari ini, dihitung deterministik dari fakta yang tersimpan.

> **Database menyimpan fakta. Budget Engine murni menghitung konsekuensinya.**

## Urutan baca

1. [Project brief](00-project-brief.md)
2. [Glossary](01-glossary.md)
3. [Domain — Budget Engine](02-domain-budget-engine.md)
4. [Domain — Expense & Impact](03-domain-expense-impact.md)
5. [Domain — Komitmen & Recurrence](04-domain-commitments-recurrence.md)
6. [Domain — Goals / Sinking Funds](05-domain-goals.md)
7. [Domain — Import Mutasi](06-domain-import.md)
8. [Domain — Review Rhythm, PWA & Push](07-domain-review-rhythm-pwa-push.md)
9. [BRD](08-brd.md), [PRD](09-prd.md), [SRS](10-srs.md)
10. [Arsitektur](11-architecture.md), [Data model](12-data-model.md), [API](13-api.md)
11. [Test strategy](14-test-strategy.md), [Acceptance](15-acceptance.md), [Runbook](16-runbook.md)
12. [Case study](17-case-study.md), [Laporan performa](performance-report.md), [Security review](security-review.md), [Visual QA](visual-qa.md), [ADR](adr/), [Referensi](99-references.md)

## Status dokumen

| File | Isi | Status |
| --- | --- | --- |
| `00-project-brief.md` | Masalah, tujuan, scope, non-goals | reviewed |
| `01-glossary.md` | Istilah domain | reviewed |
| `02-domain-budget-engine.md` | Carry Forward, Rebalance, invariant, edge case | reviewed |
| `03-domain-expense-impact.md` | Expense, impact, pratinjau Boleh Belanja? | reviewed |
| `04-domain-commitments-recurrence.md` | Tagihan/pemasukan berulang & reservasi | reviewed |
| `05-domain-goals.md` | Goals, setoran, progress | reviewed |
| `06-domain-import.md` | Impor mutasi CSV/XLS, dedupe, undo | reviewed |
| `07-domain-review-rhythm-pwa-push.md` | Tutup buku, ritme, offline, push | reviewed |
| `08-brd.md` | Business requirements | reviewed |
| `09-prd.md` | Product requirements | reviewed |
| `10-srs.md` | System requirements | reviewed |
| `11-architecture.md` | Arsitektur sistem | reviewed |
| `12-data-model.md` | Schema dan relasi | reviewed |
| `13-api.md` | Kontrak API | reviewed |
| `14-test-strategy.md` | Strategi tes | reviewed |
| `15-acceptance.md` | Skenario acceptance | reviewed |
| `16-runbook.md` | Operasi & insiden | reviewed |
| `17-case-study.md` | Cerita portofolio berbasis bukti | reviewed |
| `accessibility-checklist.md` | Checklist WCAG 2.1 AA & hasil axe | reviewed |
| `performance-report.md` | Benchmark engine, load test, audit bundle | reviewed |
| `security-review.md` | Kontrol keamanan & hasil scan | reviewed |
| `visual-qa.md` | Screenshot & checklist visual | reviewed |
| `adr/` | Keputusan teknis | accepted/proposed |
| `99-references.md` | Sumber riset | reviewed |

## Aturan dokumen

1. Istilah hanya didefinisikan di `01-glossary.md`.
2. Keputusan teknis dicatat di `adr/`.
3. Requirement punya ID dan dirujuk oleh test/acceptance.
4. Semua angka dataset bersifat sintetis; klaim publik harus punya bukti yang diukur.
5. Dokumen tidak boleh menyatakan fitur sudah ada sebelum kode dan test membuktikannya.

## Konteks proyek

- Nama produk: **PayManeSayMane**.
- Kategori: adaptive daily budgeting (web-only).
- Pengguna utama: Periodic Spender (individu dengan uang terbatas untuk periode tertentu).
- Mata uang v1: IDR, integer-safe (`int64`).
- Deploy target: Vercel (web), Render (API + embedded worker), Neon (PostgreSQL).
- Tujuan: produk publik nyata sekaligus proyek portofolio dengan bukti engineering terukur.
