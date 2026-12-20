# Business Requirements Document (BRD) — PayManeSayMane v1

> Status: reviewed · Depends on: project brief, glossary

## 1. Konteks bisnis

PayManeSayMane adalah produk web untuk individu yang mengelola uang terbatas per periode. Nilai bisnisnya bukan otomasi pencatatan, melainkan keputusan belanja harian yang jujur: pengguna tahu berapa yang aman dibelanjakan hari ini setelah memperhitungkan pengeluaran aktual, tagihan mendatang, dan target tabungan.

Produk ini juga menjadi proyek portofolio yang menunjukkan correctness, determinisme, keamanan, observability, dan pengalaman pengguna yang terukur.

## 2. Business requirements

| ID | Requirement | Ukuran keberhasilan |
| --- | --- | --- |
| BR-01 | Pengguna mendapat jawaban deterministik "berapa aman dibelanjakan hari ini" dari fakta yang tersimpan. | Property test invariant engine lulus; hasil sama untuk input sama. |
| BR-02 | Komitmen mendatang (tagihan berulang/terencana) dan setoran target mengurangi batas belanja sebelum dana dibagi. | `safeToSpendToday` mencerminkan reserve; membayar komitmen tidak menghitung ganda. |
| BR-03 | Setiap mutasi pengeluaran/komitmen/goal menunjukkan konsekuensi sebelum/sesudah dan dapat dijelaskan. | Response impact + pratinjau tanpa side effect; UI menampilkan perubahan. |
| BR-04 | Pengguna dapat menjaga ritme meninjau keuangan harian/mingguan tanpa mekanisme yang mendorong pengeluaran rendah. | Tutup Buku, strip 7 hari, target mingguan, rapor, stiker review; tidak ada poin/leaderboard. |
| BR-05 | Data pengguna aman, dapat diekspor, dan dapat dihapus; tidak ada integrasi rekening bank/e-wallet. | Ekspor CSV/JSON, hapus akun cascade, IDOR test, tanpa klaim/izin pihak ketiga. |
| BR-06 | Produk berjalan publik dan didukung bukti engineering yang dapat diaudit. | URL publik aktif; CI, E2E + axe, security scan, load test, case study berisi angka terukur. |
| BR-07 | Pengguna dapat memindahkan mutasi dari file CSV/XLS menjadi pengeluaran tanpa risiko duplikasi. | Preview, dedupe fingerprint, commit idempoten, undo; file PDF tidak didukung. |
| BR-08 | Pengguna dapat mencatat pengeluaran meski koneksi buruk dan menerima pengingat pada waktu yang dipilih. | Offline queue replay tanpa duplikasi; push reminder menghormati preferensi & quiet hours. |

## 3. Stakeholder

| Peran | Kepentingan |
| --- | --- |
| Periodic Spender | Angka aman yang jujur, pencatatan cepat, review singkat, privasi. |
| Pemilik proyek / engineer | Correctness, bukti engineering, portofolio yang dapat dipertanggungjawabkan. |
| Reviewer portofolio | Bukti terukur: test, coverage, security, performa, keputusan desain (ADR), case study. |

## 4. Success metrics

**Produk (kualitatif, tanpa klaim angka pengguna fiktif)**

- Pengguna dapat membuat budget pertama dan melihat `safeToSpendToday` dalam satu alur < 3 langkah utama.
- Mencatat pengeluaran dari dashboard dimulai dari nominal (amount-first).
- Pengguna melihat dampak sebelum menyimpan (pratinjau) atau sesudah menyimpan (impact dialog).
- Pengguna dapat menutup buku harian dengan satu aksi dan memahami mengapa target mingguan tercapai/tidak.

**Engineering (terukur di M6/M7)**

- Invariant engine lulus property test; coverage domain ≥ 90%.
- E2E alur utama + axe scan 0 pelanggaran critical/serious.
- Security scan bersih: gitleaks, gosec, govulncheck.
- Load test dataset sintetis: p50/p95/p99 dan error rate dilaporkan aktual.
- Tidak ada double expense/reserve pada test konkurensi & replay idempoten.

## 5. Scope dan non-goals

Scope v1 sama dengan daftar di [project brief](00-project-brief.md#scope-v1). Non-goals utama: mobile native, integrasi bank/e-wallet/QRIS, AI/OCR, multi-currency, household/share, envelope per kategori, nasihat keuangan. Alasan penolakan integrasi keuangan: memerlukan izin/lisensi (OJK PAJK, BI PJP/SNAP) dan berada di luar tujuan proyek.

## 6. Risiko bisnis & mitiga

| Risiko | Mitigasi |
| --- | --- |
| Scope creep enam fitur baru | Milestone per sprint, non-goals tertulis, definisi selesai per task. |
| Angka terasa berubah tidak wajar saat komitmen dibayar | Rulebook eksplisit + property test konsistensi safe-to-spend sebelum/sesudah pembayaran pada tanggal jatuh tempo. |
| Dedupe impor salah menghapus pengeluaran sah | Fingerprint + ordinal duplikat dalam file; preview menampilkan baris dilewati; undo batch. |
| Notifikasi dianggap spam | Preferensi eksplisit, quiet hours, dedupe log, hanya reminder yang diminta. |
| Klaim berlebihan di portofolio | Case study hanya memuat angka hasil run dengan tanggal & environment. |
