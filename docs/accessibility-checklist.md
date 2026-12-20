# Checklist Aksesibilitas — WCAG 2.1 AA

> Status: reviewed · Cakupan: halaman utama Sprint 3–5 (landing, auth, dashboard, komitmen, goals, impor, pengaturan, privasi) · Diperbarui: 2026-12-20

## Alat dan hasil audit

- **Alat:** `axe-core` 4.14.1 di Chrome headless (via `web/scripts/a11y-audit.mjs`), tag `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa`, `wcag22aa`.
- **Perintah:**
  ```sh
  cd web
  A11Y_EMAIL="demo@paymanesaymane.test" A11Y_PASSWORD="pmsm-demo-12345" pnpm audit:a11y
  ```
  Tanpa `A11Y_EMAIL`/`A11Y_PASSWORD`, skrip hanya memindai halaman publik.
- **Matriks:** 10 rute (`/`, `/auth/login`, `/auth/register`, `/auth/forgot-password`, `/privacy`, `/dashboard`, `/commitments`, `/goals`, `/import`, `/settings`) × 2 viewport (desktop 1280×900, mobile 390×844) × 2 tema (terang, gelap) = **40 scan**.
- **Hasil akhir (2026-12-20):** 40 scan, **0 pelanggaran**, **0 critical/serious**.
- **Temuan awal yang diperbaiki:** 1 pelanggaran `color-contrast` (serious) pada tombol danger di dashboard mode terang (selector tema MUI 9 diperbaiki ke `&.MuiButton-contained.MuiButton-colorError`), dan role ARIA grid kalender komitmen yang tidak lengkap (diganti tabel semantik `table/thead/tbody/th/td`).

## Checklist WCAG 2.1 AA

| Kriteria | Status | Bukti |
| --- | --- | --- |
| 1.1.1 Non-text content | ✓ | Tombol ikon memakai `aria-label`; ikon dekoratif berada di dalam tombol berlabel teks; tidak ada gambar konten tanpa alternatif. |
| 1.3.1 Info and relationships | ✓ | Landmark `header`, `nav`, `main#konten-utama`, `footer`; hierarki heading `h1 → h2 → h3`; daftar hari/timeline memakai `ol/li`; field memakai label MUI; dialog memakai `aria-labelledby`. |
| 1.3.2 Meaningful sequence | ✓ | Urutan DOM mengikuti urutan visual dashboard (hero → Tutup Buku/ritme → rapor → timeline/pengeluaran → stiker). |
| 1.3.5 Identify input purpose | ✓ | Email, kata sandi, dan kode reset memakai `autoComplete` yang sesuai (`email`, `current-password`, `new-password`). |
| 1.4.1 Use of color | ✓ | Status selalu berteks: badge status, label hari RitmeStrip (`Tutup`, `Belanja`, `Lewat`, `Libur`, `Hari ini`, `Nanti`), stiker `★/☆` + label. |
| 1.4.3 Contrast (minimum) | ✓ | Token `text.secondary`, teks di atas kuning/mint/coral/biru, dan tombol danger lolos axe di mode terang dan gelap. |
| 1.4.4 Resize text | ✓ | Ukuran memakai `rem`/`clamp`; viewport mobile 390px dipindai tanpa overflow horizontal pada konten utama. |
| 1.4.10 Reflow | ✓ | Grid dashboard turun ke satu kolom di bawah breakpoint `lg`; timeline dapat di-scroll horizontal. |
| 1.4.11 Non-text contrast | ✓ | Border ink 2.5px, focus ring 3px, dan ikon tombol memenuhi kontras non-teks. |
| 2.1.1 Keyboard | ✓ | Semua kontrol memakai elemen native (`button`, `a`, `input`, `select`); modal MUI dapat ditutup `Escape`; pintasan `N` membuka quick-add saat fokus tidak di field. |
| 2.1.2 No keyboard trap | ✓ | Fokus terjebak hanya di dalam dialog modal yang memang modal, dan dapat keluar dengan `Escape`/tombol Batal. |
| 2.2.1 Timing adjustable | ✓ | Tidak ada batas waktu UI; sesi login adalah kontrol server (30 hari) dan dapat diperpanjang dengan login ulang. |
| 2.4.1 Bypass blocks | ✓ | Skip link "Lewati ke konten utama" ke `#konten-utama` muncul saat fokus. |
| 2.4.2 Page titled | ✓ | Semua halaman memiliki `<title>` dari metadata root. |
| 2.4.3 Focus order | ✓ | Fokus mengikuti urutan DOM; saat dialog ditutup fokus kembali ke pemicu (perilaku bawaan MUI Dialog). |
| 2.4.4 Link purpose | ✓ | Label tautan deskriptif (mis. "Kebijakan Privasi", "Kembali ke Beranda"). |
| 2.4.6 Headings and labels | ✓ | Heading dashboard memakai `h1` lalu `h2` per kartu; label field menyertakan format dan batas karakter. |
| 2.4.7 Focus visible | ✓ | `*:focus-visible` dan `MuiButtonBase` memakai outline 3px offset 2px; input fokus memakai hard shadow 3px. |
| 2.5.5 Target size (praktik 44px) | ✓ | Tombol, tombol ikon, item menu, checkbox, dan field minimal 44px; tautan teks inline di paragraf dikecualikan. |
| 3.3.1 Error identification | ✓ | Error validasi Zod dan API tampil sebagai teks di `helperText`/`role="alert"`. |
| 3.3.2 Labels or instructions | ✓ | Semua field berlabel; instruksi kata sandi dan periode anggaran ditampilkan sebelum submit. |
| 3.3.3 Error suggestion | ✓ | Pesan menyebut penyebab dan perbaikan (mis. periode tidak mencakup pengeluaran, kata sandi minimal 12 karakter). |
| 3.3.4 Error prevention | ✓ | Konfirmasi eksplisit untuk hapus pengeluaran/anggaran/periode; hapus akun memerlukan kata sandi dan mengetik `HAPUS`. |
| 4.1.2 Name, role, value | ✓ | Kontrol native + `aria-label`, `aria-expanded`, `aria-current="page"`, `aria-keyshortcuts` pada pemicu quick-add. |
| 4.1.3 Status messages | ✓ | `aria-live="polite"` pada angka safe-to-spend dan region status Tutup Buku/pengeluaran; error memakai `role="alert"`. |

## Gerak dan preferensi pengguna

- `prefers-reduced-motion: reduce` mematikan durasi animasi/transisi dan smooth scroll di `globals.css` serta `MuiCssBaseline`; auto-scroll timeline memakai perilaku `auto` saat preferensi aktif.
- Fokus dan feedback status tetap berupa outline/teks, tidak dihapus saat reduced motion.
- Tidak ada konten yang berkedip lebih dari tiga kali per detik.

## Catatan batasan

- Audit otomatis tidak menggantikan uji manual screen reader; pembacaan dengan VoiceOver/NVDA tetap disarankan sebelum rilis publik.
- Audit ini mencakup halaman Sprint 3–5. Halaman preferensi push dan state offline akan ditambahkan ke skrip yang sama di sprint berikutnya.
