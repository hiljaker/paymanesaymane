# ADR-0006 — Impor mutasi: pipeline, fingerprint dedupe, dan idempotensi

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Pengguna memiliki file mutasi CSV/XLSX dari bank/e-wallet dan ingin memasukkannya sebagai pengeluaran tanpa duplikasi. Integrasi bank langsung berada di luar scope karena regulasi dan lisensi.

## Keputusan

- Hanya CSV dan XLSX; PDF ditolak. Batas 5 MB dan 5.000 baris; file tidak disimpan permanen (byte dibuang setelah parsing).
- Pipeline dua tahap: upload + staging (`import_batches`, `import_rows`) → preview dengan mapping eksplisit (`dateFormat`, `numberFormat` id/en, `amountMode` `SINGLE_AMOUNT`/`DEBIT_CREDIT`) → commit → undo.
- Fingerprint SHA-256 atas `budgetId|tanggal|nominal|deskripsi ternormalisasi|ordinal duplikat dalam file`; unique parsial di Expense (`budgetId`, `importFingerprint`) mencegah duplikasi lintas batch. Ordinal membuat dua baris identik yang sah dalam satu file tetap bisa diimpor.
- Commit berjalan dalam satu transaksi DB; `Idempotency-Key` menyimpan hash request + respons (`idempotency_keys`). Replay key sama → respons tersimpan; payload berbeda → `409`.
- Undo hanya menghapus expense milik batch dan ditolak jika budget sudah ditutup. Expense hasil impor terkunci dari edit manual sampai batch di-undo.
- Parsing di API memakai batas ukuran/baris; tidak ada eksekusi formula XLSX; hanya nilai cached yang dibaca.

## Konsekuensi

- Butuh dependency parser XLSX (`excelize`) di backend; dibatasi pada sheet pertama.
- Format angka/tanggal ditentukan pengguna lewat mapping, mengurangi ambiguitas locale.
- Tidak ada object storage untuk file mentah.

## Alternatif ditolak

- S3/object storage untuk file mentah: belum diperlukan; menambah infrastruktur.
- Parsing PDF: akurasi rendah dan rapuh.
- Auto-dedupe terhadap semua expense manual: risiko memblokir pengeluaran sah yang mirip.
