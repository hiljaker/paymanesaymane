# Domain — Import Mutasi CSV/XLSX

> Status: reviewed · Depends on: [Expense](03-domain-expense-impact.md) · SRS-IMP-01..04

## 1. Tujuan & batasan

Pengguna mengunggah file mutasi (CSV atau XLSX) dari rekening bank/e-wallet, memetakan kolom, memilih baris pengeluaran, dan meng-commit-nya menjadi Expense di satu budget. Tidak ada integrasi bank, tidak ada parsing PDF, tidak ada penyimpanan file mentah permanen di object storage.

Batasan file:

- Ukuran maksimum `IMPORT_MAX_BYTES` (default 5 MB), divalidasi sebelum parsing.
- Maksimum 5.000 baris data (di luar header). Baris berlebih → seluruh file ditolak `413 IMPORT_TOO_MANY_ROWS` (atau dipotong? **ditolak**, agar tidak ada data hilang diam-diam).
- Format didukung: `.csv` (delimiter `,` `;` atau tab; UTF-8 dengan/tanpa BOM; fallback Windows-1252 untuk byte non-UTF-8) dan `.xlsx` (sheet pertama; nilai sel cached). Ekstensi/format lain, termasuk `.pdf`, ditolak `400 UNSUPPORTED_IMPORT_FILE`.
- File hanya diproses di memori/DB sementara; `file_bytes` tidak disimpan setelah parsing selesai. Baris terparse disimpan sebagai staging untuk preview & audit.

## 2. Pipeline

1. **Upload** `POST /api/v1/imports` (multipart `file`, `budgetId`): validasi owner & budget belum ditutup (`409 BUDGET_ALREADY_CLOSED` bila tertutup), baca header + baris ke staging (`import_batches`, `import_rows`), status `uploaded`. Respons: `id`, daftar kolom, jumlah baris, contoh 5 baris.
2. **Mapping & preview** `POST /api/v1/imports/{id}/preview`:
   - `dateColumn`, `descriptionColumn`, `amountMode` (`SINGLE_AMOUNT` atau `DEBIT_CREDIT`), `amountColumn`/`debitColumn`/`creditColumn` sesuai mode.
   - `dateFormat`: `DD/MM/YYYY` (default), `DD-MM-YYYY`, `YYYY-MM-DD`, atau `MM/DD/YYYY`.
   - `numberFormat`: `id` (default; `.` ribuan, `,` desimal) atau `en` (`,` ribuan, `.` desimal).
   - Mengembalikan tiap baris: nomor baris, tanggal ternormalisasi, nominal (hanya baris pengeluaran), deskripsi ternormalisasi, status (`valid`, `error`, `duplicate`), alasan error, fingerprint.
3. **Commit** `POST /api/v1/imports/{id}/commit`:
   - Body: `mapping` (sama dengan preview), `rowNumbers` (baris terpilih), `category` (kategori massal) atau `categoryByRow`, `referenceDate` opsional.
   - Validasi ulang mapping + baris; hanya baris valid & bukan duplikat yang dibuatkan Expense dalam satu transaksi.
   - Wajib/dukung `Idempotency-Key`; key sama → respons tersimpan; key sama dengan payload berbeda → `409 IDEMPOTENCY_KEY_REUSED`.
   - Batch berstatus `committed`; menyimpan jumlah dibuat/dilewati.
4. **Undo** `POST /api/v1/imports/{id}/undo`: menghapus hanya expense dengan `import_batch_id` tersebut; ditolak `409 BUDGET_ALREADY_CLOSED` bila budget sudah ditutup; batch berstatus `undone` dan tidak dapat di-commit ulang (unggah batch baru). `undo` pada batch yang sudah `undone` idempoten.
5. **Riwayat** `GET /api/v1/imports?budgetId=&limit=&cursor=`.

## 3. Parsing & normalisasi

- **Tanggal**: sesuai `dateFormat`; hasil harus tanggal Gregorian valid; tanggal di luar periode budget menjadi error baris (bukan disimpan). Nilai kosong/tidak valid → `error`.
- **Nominal**: hanya Rupiah utuh. Setelah membuang prefix `Rp`, spasi, dan pemisah ribuan sesuai `numberFormat`:
  - desimal nol (`.00`/`,00`) diterima;
  - desimal non-nol (sen) ditolak sebagai error baris (`AMOUNT_NOT_INTEGER`);
  - nominal ≤ 0 atau > `MaxMoney` ditolak.
- **Mode nominal**:
  - `SINGLE_AMOUNT`: nominal negatif = pengeluaran (nilai absolut); nominal positif = bukan pengeluaran (baris diabaikan, bukan error).
  - `DEBIT_CREDIT`: nilai di kolom debit = pengeluaran; kolom kredit = bukan pengeluaran (diabaikan); keduanya terisi → error baris.
- **Deskripsi**: trim, kolaps spasi berurutan menjadi satu spasi; untuk fingerprint di-casefold.
- **Header**: baris pertama file selalu dianggap header; nama kolom harus unik setelah trim (tidak unik → ditolak saat upload `400 INVALID_IMPORT_HEADER`). Kolom tanpa nama diberi nama `column_N`.

## 4. Fingerprint & dedupe

```
normalizedDescription = lower(collapseWhitespace(trim(description)))
ordinal = jumlah baris sebelumnya DALAM FILE YANG SAMA dengan
          (budgetId, occurredOn, amount, normalizedDescription) yang identik
fingerprint = sha256hex(budgetId + "|" + occurredOn + "|" + amount +
                        "|" + normalizedDescription + "|" + ordinal)
```

- Dua baris identik yang sah dalam satu file (mis. dua kopi di hari sama) mendapat ordinal 0 dan 1 sehingga fingerprint berbeda dan keduanya bisa diimpor. Jika impor sebelumnya sudah memasukkan ordinal 0, maka pada impor berikutnya ordinal 0 ditandai `duplicate` dan ordinal 1 dianggap baru.
- Fingerprint dicatat pada Expense hasil impor (`import_batch_id`, `import_fingerprint`); unique parsial `(budgetId, import_fingerprint)` mencegah duplikasi lintas batch pada level database.
- Dedupe **hanya** terhadap fingerprint hasil impor sebelumnya (bukan terhadap expense manual), agar pengeluaran manual yang kebetulan mirip tidak memblokir impor. Baris yang terdeteksi duplikat ditampilkan di preview dan tidak dibuat.
- Batch yang sudah di-undo menghapus fingerprint-nya bersama expense, sehingga impor ulang setelah undo dimungkinkan lewat batch baru.

## 5. Error & status batch

| Kode | HTTP | Kapan |
| --- | --- | --- |
| `UNSUPPORTED_IMPORT_FILE` | 400 | Ekstensi/MIME bukan CSV/XLSX atau file rusak. |
| `INVALID_IMPORT_HEADER` | 400 | Header kosong/duplikat/tidak terbaca. |
| `IMPORT_TOO_MANY_ROWS` | 413 | > 5.000 baris data. |
| `PAYLOAD_TOO_LARGE` | 413 | File > `IMPORT_MAX_BYTES`. |
| `INVALID_IMPORT_MAPPING` | 400 | Kolom tidak ada / format tidak dikenal. |
| `IMPORT_NOT_COMMITTABLE` | 409 | Batch sudah `committed`/`undone` atau status tidak sesuai. |
| `BUDGET_ALREADY_CLOSED` | 409 | Budget sudah ditutup saat commit/undo. |

Error per baris tidak menggagalkan seluruh preview; commit hanya memproses baris valid terpilih. Jika tidak ada baris valid terpilih → `400 NO_ROWS_SELECTED`.

## 6. Edge cases

| Kasus | Perilaku |
| --- | --- |
| File CSV dengan BOM UTF-8 | Header pertama dibersihkan dari BOM. |
| Delimiter `;` dengan desimal `,` | Didukung; mapping `numberFormat=id`. |
| Baris kosong di akhir/ tengah | Diabaikan (tidak dihitung baris data). |
| Baris dengan kolom kurang/lebih | Error baris sesuai mapping; tidak crash. |
| Tanggal `31/02/2026` | Error baris, bukan rollover ke Maret. |
| Nominal `1.234,56` (ID) | Ditolak `AMOUNT_NOT_INTEGER` (sen bukan Rupiah utuh). |
| Nominal `Rp 1.234.000` | Diterima 1.234.000. |
| Sel XLSX berisi formula | Nilai cached yang dipakai; formula tidak dieksekusi. |
| File XLSX sangat kompleks / zip bomb | Dibatasi ukuran file, jumlah baris, dan timeout parsing; kegagalan → `UNSUPPORTED_IMPORT_FILE`. |
| Upload dua kali file sama (batch berbeda) | Baris identik terdeteksi `duplicate` pada batch kedua; tidak ada expense baru. |
| Commit ganda dengan key sama | Respons sama; tidak ada expense baru. |
| Commit dengan key sama, payload berbeda | `409 IDEMPOTENCY_KEY_REUSED`. |
| Undo setelah budget ditutup | Ditolak `409 BUDGET_ALREADY_CLOSED`. |
| Undo batch yang punya expense sudah diedit manual? | Expense hasil impor tetap milik batch; undo menghapusnya; UI memperingatkan. Edit manual tidak didukung untuk expense hasil impor sebelum undo (ditolak `409 IMPORTED_EXPENSE_LOCKED` atau diizinkan? **Keputusan:** edit/hapus manual expense hasil impor ditolak selama batch berstatus `committed`; gunakan undo batch). |
| Baris tanggal di luar periode budget | Error baris, tidak diimpor. |
| Dua budget berbeda, file sama | Fingerprint memuat `budgetId`; dianggap baru untuk budget lain. |
