# Project Brief — PayManeSayMane

## Ringkasan

PayManeSayMane adalah aplikasi web budgeting adaptif untuk individu yang punya sejumlah uang terbatas dan harus membuatnya cukup sampai tanggal tertentu. Produk menjawab satu pertanyaan utama:

> Berapa yang aman saya belanjakan hari ini tanpa kehabisan sebelum periode selesai?

PayManeSayMane adalah **Jatahin 2.0**: konsep yang sama dengan Jatahin, dibangun ulang dari nol sebagai proyek web-only dengan eksekusi, dokumentasi, dan bukti engineering yang lebih matang.

## Masalah

Pencatat pengeluaran biasa memberi tahu apa yang sudah dibelanjakan. Pertanyaan yang lebih sulit adalah berapa yang masih aman dibelanjakan sekarang. Angka itu tidak jujur bila:

- tagihan dan komitmen mendatang belum dikurangkan,
- uang yang disisihkan untuk target tabungan tercampur dengan uang belanja,
- aturan pembagian tidak transparan atau berubah karena pembulatan,
- pengguna tidak tahu konsekuensi sebuah pengeluaran sebelum mencatatnya.

## Thesis produk

> **Database menyimpan fakta. Budget Engine murni dan deterministik menghitung konsekuensi fakta tersebut.**

- Fakta: konfigurasi budget, pengeluaran, tutup buku, aturan komitmen, occurrence yang sudah dibayar/dilewati, goal, setoran, batch impor.
- Turunan (tidak pernah dipersistensi sebagai kebenaran): alokasi harian, carry, defisit, `safeToSpendToday`, timeline, status, progress/streak, badge.

## Prinsip

1. **Correctness dan determinisme di atas otomasi.** Overspending adalah input valid yang mengubah state, bukan error.
2. **Satu angka yang bisa dijelaskan.** Setiap perubahan angka dapat dilacak ke fakta dan aturan.
3. **Komitmen dihormati lebih dulu.** Tagihan mendatang dan setoran goal mengurangi `disposable pool` sebelum dibagi.
4. **Tidak ada double counting.** Membayar komitmen atau menyetor goal mengubah reserve menjadi fakta aktual dalam satu transaksi.
5. **Review rhythm, bukan gamifikasi belanja.** Streak dan stiker menghargai kebiasaan meninjau, bukan jumlah pengeluaran rendah.
6. **Data milik pengguna.** Ekspor dan hapus akun tersedia; tidak ada integrasi bank/e-wallet.

## Pengguna utama

**Periodic Spender**: individu dengan uang bulanan, uang jajan mingguan, budget perjalanan, atau alokasi penghasilan yang harus cukup sampai tanggal tertentu. Dipakai di ponsel setelah membayar dan di desktop saat meninjau hari.

## Scope v1

**Inti**

- Budget: periode inklusif, hari aktif (`EVERY_DAY`, `WEEKDAYS`, `WEEKENDS`, `CUSTOM`), mode alokasi (`CARRY_FORWARD`, `REBALANCE`), tutup periode eksplisit, riwayat.
- Pengeluaran: catat cepat (amount-first), kategori tetap, catatan opsional, edit/hapus, dampak sebelum/sesudah, timeline.
- Review rhythm: Tutup Buku harian (termasuk hari tanpa pengeluaran), strip 7 hari, target mingguan `min(5, hari aktif)`, rapor mingguan, stiker milestone.
- Akun: email + kata sandi, sesi aman, ganti kata sandi, reset via email (opsional/Resend), ekspor CSV/JSON, hapus akun.
- PWA installable, tema terang/gelap, UI Bahasa Indonesia, WCAG 2.1 AA.

**Fitur bernilai tambah (hasil riset)**

- Tagihan terencana & berulang plus pemasukan berulang (pemasukan user-level, tidak mengubah aritmetika budget).
- Pratinjau **"Boleh Belanja?"** dan indikasi laju sebelum mencatat.
- Goals / sinking funds dengan setoran per periode dan tautan ke budget.
- Impor mutasi CSV/XLSX menjadi pengeluaran: mapping kolom, preview, kategori massal, dedupe fingerprint, commit atomik, undo.
- Offline queue untuk mutasi (replay idempoten dengan `Idempotency-Key`).
- Web push reminder: Tutup Buku harian, tagihan jatuh tempo H-1/H, rapor mingguan, quiet hours, timezone.

## Non-goals v1

- Aplikasi mobile native (Flutter/React Native).
- Integrasi bank, e-wallet, QRIS, open banking, atau memproses/memindahkan uang.
- AI categorization, OCR struk, atau parsing PDF mutasi.
- Multi-currency/FX, investasi, kripto, utang, pajak, net worth, credit score.
- Shared/household budget, envelope per kategori, weighted allocation, what-if simulator penuh.
- Nasihat keuangan atau klaim lisensi/izin.

## Batasan

- Proyek solo untuk produk publik dan portofolio; data demo sintetis, tanpa PII nyata.
- Web-only; API Go adalah sumber kebenaran angka, frontend tidak menghitung engine.
- Bahasa UI Indonesia; kode dan identifier berbahasa Inggris.
- Deploy: Vercel (web), Render (API + embedded worker), Neon (PostgreSQL). Custom domain menyusul.
- Kepatuhan dasar UU PDP: minimalisasi data, ekspor, hapus akun, tanpa PII di log.

## Kriteria sukses

- Semua invariant engine terbukti lewat unit + property test (konservasi, non-negatif, reversibility, order independence, tanpa double count).
- `safeToSpendToday` mencerminkan pengeluaran, komitmen belum dibayar, dan setoran goal belum dibayar secara konsisten.
- Seluruh gate otomatis hijau: lint, test, integration, E2E + axe, security scan, OpenAPI, load test.
- Aplikasi berjalan di URL publik dengan alur utama end-to-end.
- Case study hanya memuat angka yang diukur, dengan tanggal dan environment.
