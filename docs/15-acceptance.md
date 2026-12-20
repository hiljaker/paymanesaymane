# Acceptance & Traceability

> Status: reviewed · Verifikasi lokal & produksi 2026-12-20

## Core loop & fitur v1

| Requirement | Status | Bukti |
| --- | --- | --- |
| PRD-AUTH-01..03 (auth, reset opsional, ekspor/hapus) | Terpenuhi | integration auth/account, E2E API, halaman auth/settings, test IDOR |
| PRD-BUD-01..04 (budget CRUD, siklus, tutup periode, riwayat) | Terpenuhi | integration budget, UI dashboard/BudgetSelector/History, unit budget/engine |
| PRD-EXP-01..05 (quick-add, edit/hapus, dashboard, pratinjau, status) | Terpenuhi | test form/hero/impact, E2E API planning/import, Playwright quick-add, preview endpoint + test |
| PRD-RHY-01..04 (Tutup Buku, strip, rapor, badge) | Terpenuhi | unit progress/engine + RTL RitmeStrip/TutupBuku/WeeklyRecap/StickerBoard |
| PRD-COM-01..04 (planned items, recurrence, pay/skip, reserve) | Terpenuhi | domain planned + integration planning + UI /commitments |
| PRD-GOAL-01..03 (goal, setoran, progress/reserve) | Terpenuhi | domain goal + integration + UI /goals |
| PRD-IMP-01..04 (CSV/XLS, mapping/preview, commit/undo, tanpa PDF) | Terpenuhi | importer tests, integration import, E2E API, wizard /import |
| PRD-PWA-01..02 (installable, app shell, offline queue) | Terpenuhi | Lighthouse PWA 1.0, SW cache, IndexedDB queue test + browser offline replay |
| PRD-PUSH-01..02 (subscription, preferensi, scheduler, iOS) | Terpenuhi (simulasi fake sender di test) | integration notification/scheduler, UI settings, VAPID/Resend env |
| Konsistensi (envelope, 404, UI Indonesia, tanpa hitung engine, WCAG AA) | Terpenuhi | OpenAPI 54/54, review kode, axe 40 scan 0 critical/serious |

## Non-functional

- Performa engine: 0,097 ms untuk 366 hari/1.000 expense (target <50 ms).
- Keamanan: security scan bersih; catatan multi-instance di `security-review.md`.
- Aksesibilitas: 2 rilis Playwright + axe hijau, audit 40 scan hijau.
- Docs: 00–17 + ADR + laporan pendukung tersedia.

## Belum terverifikasi / di luar scope

- Deploy publik terverifikasi: web https://paymanesaymane.vercel.app, API https://paymanesaymane-api.onrender.com, database Neon; `/healthz` & `/readyz` 200; Playwright E2E + axe terhadap URL produksi 2/2 lulus (register → budget → quick-add → impact → Tutup Buku → settings).
- Uji manual screen reader dan penetrasi eksternal.
- OTel exporter (opsional di SRS) belum diimplementasikan.
