# Visual QA — The Sticker Ledger

> Status: reviewed · Tanggal: 2026-12-27 · Browser: Chrome headless (viewport desktop 1280×900, mobile 390×844)

## Screenshot

Semua screenshot diambil dari aplikasi lokal (`make dev`, `http://localhost:3000`) dengan akun demo dan data sintetis:

| Halaman | Desktop terang | Desktop gelap | Mobile terang | Mobile gelap |
| --- | --- | --- | --- | --- |
| Landing (`/`) | `screenshots/landing-desktop-light.png` | `screenshots/landing-desktop-dark.png` | — | — |
| Dashboard (`/dashboard`) | `screenshots/dashboard-desktop-light.png` | `screenshots/dashboard-desktop-dark.png` | `screenshots/dashboard-mobile-light.png` | `screenshots/dashboard-mobile-dark.png` |
| Komitmen (`/commitments`) | `screenshots/commitments-desktop-light.png` | — | — | — |
| Goals (`/goals`) | `screenshots/goals-desktop-light.png` | — | — | — |
| Impor (`/import`) | `screenshots/import-desktop-light.png` | — | — | — |
| Pengaturan (`/settings`) | `screenshots/settings-desktop-light.png` | — | `screenshots/settings-mobile-light.png` | — |

Landing diambil sebagai full-page; halaman aplikasi memakai viewport 1280×900 (desktop) dan 390×844 (mobile).

## Checklist visual

- Kanvas datar (ivory `#FFFDF7` / obsidian `#121214`) tanpa gradient/glassmorphism/glow.
- Permukaan statis (kartu, panel, container) memakai border tinta 1.5px tanpa shadow. Border 2.5px + hard offset shadow tanpa blur hanya untuk kontrol, input, baris interaktif, penanda hari ini, hero, modal, dan menu.
- Kuning hanya untuk hero/CTA utama/wordmark/penanda hari ini; teks di atas kuning/mint/coral/biru selalu hitam.
- Tanpa eyebrow, nomor urut dekoratif, atau tripel kartu identik di landing; heading mengajukan pertanyaan nyata.
- Landing memuat 10 section berurutan dengan angka contoh yang diverifikasi (`sampleScenario.test.ts`): derivasi, demo pratinjau, perbandingan mode, cadangan, band Tutup Buku, pencatatan/impor/offline, kepemilikan data, FAQ, CTA.
- Dashboard di mobile menampilkan `Sisa aman hari ini` dan CTA utama sebelum pemilih anggaran; di `sm` ke atas pemilih anggaran berada di atas hero.
- Font self-hosted: Plus Jakarta Sans untuk UI, JetBrains Mono untuk nominal uang (tabular).
- Dark mode mempertahankan struktur dan palet stiker yang sama, bukan tema kedua.
- State kosong/loading/error konsisten (border dashed untuk empty, skeleton untuk loading, Alert untuk error).
- Navigasi header: wordmark, Beranda/Komitmen/Target/Impor/Setelan, toggle tema, profil/logout; nav aktif kuning; bottom nav 5 item di mobile.

## Audit otomatis terkait

- `pnpm audit:a11y` dengan akun demo: 40 scan (10 rute × 2 viewport × 2 tema), 0 violation, 0 critical/serious.
- Playwright + axe (`pnpm test:e2e`): 3 test lulus (halaman publik + axe, landing demo contoh, alur inti register→budget→catat→Tutup Buku + axe 5 halaman terautentikasi).
- `look.mjs` (1440/1024/768/390/320): tidak ada overflow horizontal pada 320 (tipe normal, 20px, dan 32px default type). Catatan advisory tersisa: headline landing 4 baris di 390/320, 11 kelompok teks kecil di hero mobile, dan label "Contoh perhitungan" di atas demo (disengaja sebagai penanda sampel).
- Bundle: belum diukur ulang setelah redesign; lihat `docs/performance-report.md` untuk baseline sebelumnya.
