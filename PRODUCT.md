# Product — PayManeSayMane

## Platform

web (installable PWA, web-only; tidak ada aplikasi mobile native)

## Stack

Next.js App Router + TypeScript di `web/` (MUI dengan tema The Sticker Ledger, TanStack Query, Axios, React Hook Form + Zod, Zustand), Go API + Gin + pgx/sqlc + PostgreSQL di `api/`. Backend Go adalah sumber kebenaran semua angka; frontend tidak menghitung engine.

## Users

**Periodic Spender** — individu yang punya sejumlah uang terbatas dan harus membuatnya cukup sampai tanggal tertentu: uang bulanan, uang jajan mingguan, budget perjalanan, alokasi penghasilan freelance, atau anggaran proyek pribadi.

Job to be done: *"Saat saya punya uang terbatas yang harus cukup sampai tanggal tertentu, saya ingin tahu berapa yang aman saya belanjakan hari ini dan bagaimana komitmen atau target tabungan memengaruhi sisanya, supaya saya tidak kehabisan sebelum periode selesai."*

## Product Purpose

PayManeSayMane mengubah anggaran statis menjadi batas belanja harian adaptif. Produk menjawab satu pertanyaan utama (berapa yang aman dibelanjakan hari ini), menghitung konsekuensinya untuk hari berikutnya setiap kali pengeluaran, komitmen, atau setoran berubah, dan membantu pengguna meninjau keuangan harian/mingguan tanpa spreadsheet manual.

Sukses berarti: pengguna membuat budget pertamanya, mencatat pengeluaran berulang dalam periode yang sama, memahami dampak sebelum/sesudah, dan kembali memeriksa safe-to-spend; angka selalu dapat dijelaskan dan konsisten dengan fakta tersimpan.

## Positioning

Budget Engine adaptif deterministik, bukan sekadar pencatat pengeluaran. Dua mode alokasi (`CARRY_FORWARD`, `REBALANCE`) di atas kalender hari aktif yang dapat dikonfigurasi. Komitmen mendatang (tagihan berulang/terencana) dan setoran goal dikurangkan lebih dulu dari disposable pool sebelum dana dibagi. Overspending adalah input valid yang mengubah state, bukan error. Tidak ada integrasi bank/e-wallet, tidak ada nasihat keuangan.

Klaim mekanisme yang tidak bisa ditiru tracker biasa:

- Pada Carry Forward, jumlah base allocation seluruh hari aktif sama persis dengan allocatable pool (tidak ada uang hilang karena pembulatan); safe-to-spend tidak pernah negatif sementara defisit tetap tercatat untuk memengaruhi hari berikutnya.
- Pada Rebalance, jatah harian adalah snapshot `ceil(sisa/alokasi hari aktif tersisa)` dan tidak dijumlahkan menjadi total budget.
- Menandai komitmen dibayar atau mencatat setoran goal tidak pernah menghitung ganda.

## Operating Context

- Sistem tiga bagian: API Go (`api/`), web client Next.js (`web/`), dan dokumentasi (`docs/`). Web tidak pernah menjadi sumber kebenaran angka.
- Pemakaian harian berulang: dashboard dibuka untuk melihat jatah hari ini, mencatat pengeluaran cepat atau melihat pratinjau, lalu memeriksa dampaknya. Dipakai di ponsel dan desktop.
- Benda kerja: budget (periode inklusif, hari aktif, mode alokasi, status, tutup periode), timeline alokasi harian, daftar pengeluaran, rencana tagihan/pemasukan berulang, goals, batch impor mutasi, tutup buku harian, preferensi pengingat.
- Mata uang IDR dengan aritmetika integer-safe. Tanggal dan angka diformat untuk pembaca Indonesia (`id-ID`).
- Bahasa UI: **Indonesia**; kode/dokumen teknis memakai istilah Inggris untuk identifier.
- Kanal masuk: pengguna datang ke web publik, mendaftar dengan email + kata sandi, lalu membuat budget pertama.
- Offline: PWA dapat mencatat mutasi saat offline dan mengirim ulang secara idempoten saat online.
- Pengingat: web push (Tutup Buku harian, tagihan H-1/H, rapor mingguan) menghormati preferensi, quiet hours, dan timezone; iOS hanya untuk PWA yang ditambahkan ke Home Screen.

## Capabilities and Constraints

**Sudah harus ada di v1**

- Autentikasi email + kata sandi (Argon2id, session cookie httpOnly, rotasi saat login, CSRF/Origin), ganti kata sandi, reset via email bila dikonfigurasi, ekspor CSV/JSON, hapus akun.
- Budget: buat, ubah, hapus (konfirmasi eksplisit), tutup periode, riwayat siklus, beberapa budget independen, preset/onboarding.
- Pengeluaran: catat/ubah/hapus, kategori tetap (`Food`, `Transport`, `Shopping`, `Entertainment`, `Bills`, `Health`, `Education`, `Other`), catatan ≤ 200 karakter, dampak before/after + hari aktif berikutnya.
- Metrik turunan: safe-to-spend hari ini, alokasi hari ini, pengeluaran hari ini, sisa budget, defisit, timeline, status, pace.
- Pratinjau "Boleh Belanja?" tanpa side effect.
- Review rhythm: Tutup Buku harian (termasuk hari tanpa pengeluaran), strip 7 hari, target mingguan `min(5, hari aktif)`, rapor mingguan, stiker milestone.
- Komitmen berulang & terencana: arah expense (terikat budget) / income (user-level), jadwal `FIXED/WEEKLY/MONTHLY/YEARLY` + interval, occurrence turunan (clamp tanggal 31/Feb), tandai dibayar (membuat expense) / lewati / undo lewat hapus expense; reserve mengurangi disposable pool.
- Goals/sinking funds: target, tanggal target, setoran per periode, tautan budget opsional, catat setoran idempoten, progress turunan; reserve periode dihitung dari fakta sebelum periode.
- Impor mutasi CSV/XLSX menjadi pengeluaran: max 5 MB / 5.000 baris, mapping kolom + format tanggal/angka Indonesia atau internasional, preview, kategori massal, fingerprint dedupe + undo; PDF ditolak.
- PWA installable, tema terang/gelap, offline queue (IndexedDB + `Idempotency-Key`), push reminder (VAPID) dengan preferensi, quiet hours, timezone, log unik.
- Halaman: landing, auth, dashboard, komitmen/kalender, goals, impor, pengaturan/profil.

**Aturan domain yang mengikat**

- Periode inklusif; `startDate <= endDate`; maksimum 366 hari; minimal satu hari aktif.
- Pengeluaran di luar periode ditolak; pengeluaran di hari tidak aktif valid dan mengurangi budget.
- Sisa budget boleh negatif; safe-to-spend di-clamp ke 0; defisit memengaruhi hari berikutnya.
- Perubahan periode ditolak (`400 PERIOD_EXCLUDES_EXPENSES`) bila periode baru mengeluarkan expense yang sudah tercatat.
- Periode tertutup menolak mutasi budget, expense, dan komitmen terkait (`409 BUDGET_ALREADY_CLOSED`).
- Derived state tidak pernah dipersistensi; input sama menghasilkan output sama; urutan expense tidak mengubah hasil.
- Resource milik user lain mengembalikan `404`.

**Di luar cakupan (jangan ditambahkan tanpa keputusan produk baru)**

Mobile native, integrasi bank/e-wallet/QRIS/open banking, memproses atau memindahkan uang, AI categorization/insight, OCR struk, parsing PDF, multi-currency/FX, investasi/kripto, utang, pajak, net worth, credit score, financial advisor, shared/household budgets, envelope per kategori, weighted allocation, auto-post occurrence, what-if simulator penuh, savings challenges, nasihat keuangan berlisensi.

**Keputusan yang masih terbuka**

- Tier berbayar belum diputuskan; produk gratis saat ini; jangan membuat klaim harga atau "gratis selamanya".
- Terjemahan penuh ke Bahasa Inggris belum dikerjakan.
- Custom domain ditunda; memakai URL default Vercel/Render.
- Verifikasi email registrasi belum ada.

## Brand Commitments

- Nama produk **PayManeSayMane**, ditampilkan sebagai wordmark stiker `PAYMANESAYMANE.` tanpa pemotongan; di layar sempit ukuran menyesuaikan, ejaan tidak berubah.
- Positioning: *"Atur uangmu. Kami hitungkan batas aman untuk setiap hari."*
- Voice: Bahasa Indonesia yang langsung, kering, sedikit nyeleneh, bukan bahasa korporat. Contoh yang hidup di produk: "Anggaran Harian Anti-Boncos", "Defisit / Boncos", "Boleh Belanja?", "Tutup Buku", "Hari Libur".
- Identitas visual Neo-Brutalism "The Sticker Ledger" terdokumentasi di [`DESIGN.md`](DESIGN.md): border tinta tebal, hard offset shadow tanpa blur, kanvas ivory hangat/obsidian, stiker kuning/mint/coral/biru, Plus Jakarta Sans + JetBrains Mono. Warna dan komponen harus konsisten dengan komitmen ini.

## Evidence on Hand

- Spesifikasi produk & domain di `docs/`: project brief, glossary, rulebook engine, expense/impact, komitmen, goals, impor, rhythm/PWA/push, BRD, PRD, SRS, ADR 0001–0008, referensi riset.
- Kontrak API di `api/openapi.yaml` dan implementasi Go di `api/`.
- Test domain properti (`rapid`) dan unit di `api/`; test komponen di `web/`; E2E/axe, security scan, benchmark, dan load test akan dilaporkan setelah dijalankan pada milestone terkait.
- **Tidak tersedia — jangan dikarang:** testimoni, ulasan pengguna, studi kasus pelanggan, liputan pers, logo pelanggan, angka jumlah pengguna, atau metrik penggunaan. Permukaan publik tidak boleh menampilkan bukti sosial, benchmark, atau klaim pertumbuhan sampai data nyata disediakan dan diukur.

## Product Principles

1. **Database menyimpan fakta, engine menghitung konsekuensi.** Derived state tidak pernah menjadi sumber kebenaran.
2. **Overspending adalah input, bukan error.** Produk menjelaskan konsekuensinya, bukan mencegahnya.
3. **Jawaban yang bisa ditindaklanjuti lebih dulu.** Safe-to-spend mengalahkan riwayat akuntansi di setiap keputusan tampilan.
4. **Komitmen dan target dihormati sebelum belanja.** Reserve dihitung deterministik dan tidak pernah double count.
5. **Angka harus bisa dijelaskan.** Pengguna harus memahami mengapa jatahnya berubah.
6. **Scope guard core loop.** Fitur hanya masuk kalau memperkuat See → Spend/Preview → Record → Recalculate → Adapt → Review.

## Accessibility & Inclusion

Target **WCAG 2.1 AA** untuk semua permukaan web: kontras teks dan kontrol memenuhi AA di mode terang dan gelap, semua aksi dapat dioperasikan keyboard dengan focus ring terlihat, kontrol punya label aksesibel, status tidak disampaikan hanya lewat warna (selalu ada label/teks), target sentuh mobile minimal 44px, `prefers-reduced-motion` dihormati, dan `aria-live` dipakai untuk perubahan angka penting. Pelanggaran critical/serious pada axe scan ditargetkan nol dan diverifikasi lewat Playwright.
