# Visual QA — The Sticker Ledger

> Status: reviewed · Tanggal: 2026-12-20 · Browser: Chrome headless (viewport desktop 1280×900, mobile 390×844)

## Screenshot

Semua screenshot diambil dari aplikasi produksi lokal (`next build && next start`) dengan data demo sintetis:

| Halaman | Desktop terang | Desktop gelap | Mobile terang | Mobile gelap |
| --- | --- | --- | --- | --- |
| Landing (`/`) | `screenshots/landing-desktop-light.png` | `screenshots/landing-desktop-dark.png` | — | — |
| Dashboard (`/dashboard`) | `screenshots/dashboard-desktop-light.png` | `screenshots/dashboard-desktop-dark.png` | `screenshots/dashboard-mobile-light.png` | `screenshots/dashboard-mobile-dark.png` |
| Komitmen (`/commitments`) | `screenshots/commitments-desktop-light.png` | — | — | — |
| Goals (`/goals`) | `screenshots/goals-desktop-light.png` | — | — | — |
| Impor (`/import`) | `screenshots/import-desktop-light.png` | — | — | — |
| Pengaturan (`/settings`) | `screenshots/settings-desktop-light.png` | — | `screenshots/settings-mobile-light.png` | — |

## Checklist visual

- Kanvas datar (ivory `#FFFDF7` / obsidian `#121214`) tanpa gradient/glassmorphism/glow.
- Kuning hanya untuk hero/CTA utama/wordmark; teks di atas kuning/mint/coral/biru selalu hitam.
- Border tinta 2.5px + hard offset shadow tanpa blur; radius kartu/modal 12–16px, pill hanya badge/progress track.
- Font self-hosted: Plus Jakarta Sans untuk UI, JetBrains Mono untuk semua nominal uang (tabular, rata kanan pada daftar/timeline).
- Dark mode mempertahankan struktur dan palet stiker yang sama, bukan tema kedua.
- State kosong/loading/error konsisten (border dashed untuk empty, skeleton untuk loading, Alert untuk error).
- Navigasi header: wordmark, Dashboard/Komitmen/Goals/Impor/Pengaturan, toggle tema, profil/logout; wrap di mobile.

## Audit otomatis terkait

- `pnpm audit:a11y`: 40 scan (10 rute × 2 viewport × 2 tema), 0 pelanggaran critical/serious.
- Playwright + axe: 2 test lulus (halaman publik dan alur inti + axe 5 halaman terautentikasi).
- Bundle: lihat `docs/performance-report.md` (total chunk 1.6 MB; 13 halaman statis).
