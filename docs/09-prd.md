# Product Requirements Document (PRD) — PayManeSayMane v1

> Status: reviewed · Depends on: BRD, domain docs

## 1. Product overview

PayManeSayMane mengubah budget statis menjadi batas belanja harian adaptif. Pengguna membuat budget (nominal, periode, hari aktif, mode alokasi), mencatat pengeluaran, dan dapat merencanakan tagihan berulang, target tabungan, serta meninjau ritme harian. Semua state turunan dihitung API dari fakta.

## 2. Target user & JTBD

**Periodic Spender** — punya uang terbatas yang harus cukup sampai tanggal tertentu.

> Saat saya punya uang terbatas yang harus cukup sampai tanggal tertentu, saya ingin tahu berapa yang aman dibelanjakan hari ini dan bagaimana komitmen/target memengaruhi sisanya, supaya saya tidak kehabisan sebelum periode selesai.

## 3. Positioning

Budget Engine adaptif deterministik dengan aturan yang bisa dijelaskan. Dua mode alokasi (`CARRY_FORWARD`, `REBALANCE`) di atas kalender hari aktif. Overspending valid sebagai input. Komitmen mendatang dan setoran goal mengurangi disposable pool sebelum dibagi. Tidak ada force-match, tidak ada nasihat keuangan, tidak ada integrasi bank.

## 4. Core loop

**DEFINE → ALLOCATE → UNDERSTAND → SPEND → RECORD → RECALCULATE → ADAPT**

Harian: **SEE → SPEND/PRATINJAU → RECORD → RECALCULATE → ADAPT → TUTUP BUKU**.

## 5. Functional requirements

Prioritas: **P0** wajib untuk core loop; **P1** fitur bernilai tambah v1.

### Akun & sesi

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-AUTH-01 | Registrasi dan login dengan email + kata sandi; sesi opaque disimpan di database, cookie `HttpOnly`, `SameSite=Lax`, `Secure` di produksi. | P0 |
| PRD-AUTH-02 | Logout, ganti kata sandi (sesi lain dicabut), dan reset kata sandi via email bila `RESEND_API_KEY` tersedia; di pengembangan tautan reset ditulis ke log; fitur dinonaktifkan jelas bila tidak tersedia. | P0 (reset opsional) |
| PRD-AUTH-03 | Ekspor seluruh data pengguna (CSV per budget + JSON cadangan) dan hapus akun dengan konfirmasi eksplisit. | P0 |

### Budget

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-BUD-01 | Buat/ubah/hapus budget: nama, nominal > 0, periode inklusif ≤ 366 hari, hari aktif, mode alokasi. Validasi kepemilikan & periode yang tidak boleh mengeluarkan expense tercatat (`PERIOD_EXCLUDES_EXPENSES`). | P0 |
| PRD-BUD-02 | Daftar budget, pilih budget aktif, riwayat siklus, preset/onboarding awal ≤ 3 langkah, modal aturan engine. | P0 |
| PRD-BUD-03 | Tutup periode eksplisit (`closedAt`) setelah periode berjalan; periode tertutup menolak mutasi budget/expense/komitmen terkait dengan `409`. | P0 |
| PRD-BUD-04 | Hapus budget cascade ke expense dengan konfirmasi eksplisit; riwayat tetap tidak dapat diubah setelah tutup. | P0 |

### Pengeluaran & engine

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-EXP-01 | Catat pengeluaran amount-first: nominal, tanggal, kategori, catatan opsional; draft tersimpan; respons berisi state + impact before/after + next active day. | P0 |
| PRD-EXP-02 | Edit dan hapus pengeluaran; tanggal di luar periode ditolak; pengeluaran pada hari tidak aktif tetap valid dan mengurangi budget. | P0 |
| PRD-EXP-03 | Dashboard menampilkan `safeToSpendToday` sebagai angka utama, alokasi hari ini, pengeluaran hari ini, sisa budget, defisit, status, timeline, dan penjelasan singkat. | P0 |
| PRD-EXP-04 | Pratinjau "Boleh Belanja?": masukkan nominal hipotetis → lihat before/after, dampak hari berikutnya, pace indicator; tanpa side effect sampai disimpan. | P1 |
| PRD-EXP-05 | Status periode: `NOT_STARTED`, `ACTIVE`, `ATTENTION`, `COMPLETED`; safe-to-spend tidak pernah negatif; Rebalance memakai snapshot sisa ÷ hari aktif tersisa. | P0 |

### Review rhythm

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-RHY-01 | Tutup Buku satu aksi untuk tanggal lokal hari ini (atau hingga 7 hari ke belakang); idempoten; bisa dibuka lagi (undo) untuk tanggal yang diizinkan. | P0 |
| PRD-RHY-02 | Strip 7 hari (Senin–Minggu) menampilkan status tiap hari dengan label/teks, bukan warna saja; target `min(5, hari aktif dalam minggu)`. | P0 |
| PRD-RHY-03 | Rapor mingguan 3 baris yang bisa di-expand dan di-dismiss ("Nanti"); diturunkan dari closure + expense + budget. | P0 |
| PRD-RHY-04 | Stiker milestone (mis. `first_closure`, `rhythm_week`, `streak_3`, `streak_8`, `closed_50`) sebagai bukti review, bukan mata uang. | P1 |

### Komitmen berulang & pemasukan

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-COM-01 | CRUD item terencana/berulang: arah `expense` (terikat budget) atau `income` (user-level), nominal, jadwal `FIXED`/`WEEKLY`/`MONTHLY`/`YEARLY` + interval + anchor tanggal. | P1 |
| PRD-COM-02 | Occurrence diturunkan deterministik untuk rentang tanggal; tanggal 31 di bulan pendek di-clamp ke hari terakhir; tahun kabisat benar. | P1 |
| PRD-COM-03 | Tandai occurrence `expense` dibayar → membuat expense aktual + exception `paid` dalam satu transaksi (idempoten); lewati → exception `skipped`; overdue ditandai. Tidak ada auto-post di v1. | P1 |
| PRD-COM-04 | Reserve occurrence `expense` yang belum dibayar dalam periode mengurangi `disposablePool`; occurrence di luar periode tidak memengaruhi budget; pemasukan tidak mengubah aritmetika budget. | P1 |

### Goals / sinking funds

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-GOAL-01 | CRUD goal: nama, target nominal, tanggal target, setoran per periode, opsional tautan budget. | P1 |
| PRD-GOAL-02 | Setoran per periode pada goal tertaut mengurangi `disposablePool` budget sebagai reserve; mencatat setoran membuat fakta `GoalContribution` idempoten dan mengurangi reserve. | P1 |
| PRD-GOAL-03 | Progress goal = jumlah kontribusi; sisa target dan waktu tersisa ditampilkan; target terlewat bukan error (hanya shortfall). | P1 |

### Impor mutasi CSV/XLSX

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-IMP-01 | Unggah CSV/XLSX (batas 5 MB / 5.000 baris) mutasi bank, deteksi delimiter/encoding/format angka & tanggal Indonesia, tampilkan error per baris. | P1 |
| PRD-IMP-02 | Mapping kolom (tanggal, nominal debit/kredit atau nominal+tipe, deskripsi), pilih baris, kategori massal, preview termasuk baris dilewati karena duplikat. | P1 |
| PRD-IMP-03 | Commit atomik membuat expense dengan fingerprint dedupe; commit ganda dengan `Idempotency-Key` sama tidak menggandakan; undo hanya menghapus expense batch tersebut bila budget belum ditutup. | P1 |
| PRD-IMP-04 | PDF tidak didukung; file tidak valid ditolak dengan pesan jelas. | P1 |

### PWA offline & push reminder

| ID | Requirement | Prioritas |
| --- | --- | --- |
| PRD-PWA-01 | Aplikasi installable (manifest, ikon, service worker app-shell); tema terang/gelap tersimpan. | P0 |
| PRD-PWA-02 | Mutasi pengeluaran/Tutup Buku saat offline masuk antrean IndexedDB dan di-replay dengan `Idempotency-Key` tanpa duplikasi; konflik (mis. budget ditutup) ditampilkan jelas. | P1 |
| PRD-PUSH-01 | Pengguna dapat mengaktifkan Web Push setelah gesture eksplisit; preferensi: pengingat Tutup Buku harian, tagihan H-1/H, rapor mingguan, quiet hours, timezone; tombol kirim notifikasi uji. | P1 |
| PRD-PUSH-02 | Scheduler mengirim pengingat sesuai preferensi; log unik mencegah notifikasi ganda; panduan iOS home-screen dan state tidak didukung/ditolak ditampilkan jelas. | P1 |

### Konsistensi lintas fitur

- Semua respons sukses memakai envelope `{ "data": ... }`; error `{ "error": { "code", "message", "requestId" } }`.
- Sumber user lain mengembalikan `404`.
- UI berbahasa Indonesia, tidak menghitung engine di frontend, dan tidak memakai klaim/testimoni karangan.
- Aksesibilitas target WCAG 2.1 AA untuk semua halaman utama.

## 6. Open decisions (tidak dikunci di v1)

- Model harga/tier berbayar: belum diputuskan; tidak boleh ada klaim "gratis selamanya".
- Terjemahan UI Bahasa Inggris: belum dikerjakan.
- Auto-post occurrence komitmen: ditunda; v1 hanya konfirmasi manual.
- Custom domain: ditunda; memakai URL default Vercel/Render.
- Verifikasi email saat registrasi: tidak ada di v1; reset password tersedia bila email dikonfigurasi.
