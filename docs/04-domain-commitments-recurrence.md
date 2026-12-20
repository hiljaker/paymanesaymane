# Domain — Komitmen Berulang & Pemasukan (Planned Items)

> Status: reviewed · Depends on: [Budget Engine](02-domain-budget-engine.md) · SRS-COM-01..04

## 1. Entitas

**PlannedItem** (user-level, opsional terikat budget):

| Field | Aturan |
| --- | --- |
| `id`, `userId` | UUID; milik satu user. |
| `direction` | `expense` atau `income`. |
| `budgetId` | Wajib untuk `expense`, harus `nil` untuk `income`; harus budget milik user yang sama. |
| `name` | 1–100 karakter setelah trim. |
| `amount` | `Money > 0`, `≤ MaxMoney`. |
| `category` | Wajib untuk `expense` (`ExpenseCategory`); diabaikan untuk `income`. |
| `note` | Opsional, ≤ 200 karakter (rune). |
| `schedule` | `frequency` (`FIXED`, `WEEKLY`, `MONTHLY`, `YEARLY`), `interval` (1–120; `FIXED` wajib 1), `startDate` (anchor), `endDate` opsional (`≥ startDate`). |
| `createdAt`, `updatedAt` | Timestamp pengguna. |

## 2. Penurunan occurrence

Occurrence **tidak disimpan**; ia diturunkan deterministik dari `schedule` untuk rentang `[from, to]` inklusif:

- Semua tanggal ≥ `startDate` dan (bila ada) ≤ `endDate`.
- `FIXED`: satu occurrence pada `startDate`.
- `WEEKLY`: setiap `interval` minggu pada hari yang sama dengan `startDate`, mulai `startDate`.
- `MONTHLY`: setiap `interval` bulan pada hari ke-`day(startDate)`, mulai bulan `startDate`. Jika hari itu tidak ada di bulan berjalan (mis. 31 di April, 29/30/31 di Februari), tanggal di-*clamp* ke hari terakhir bulan tersebut.
- `YEARLY`: setiap `interval` tahun pada bulan & hari `startDate`; 29 Februari di tahun non-kabisat di-clamp ke 28 Februari.
- Perhitungan memakai kalender Gregorian murni (`LocalDate`), tanpa jam dinding dan tanpa DST. Timezone pengguna hanya memengaruhi tanggal lokal yang dikirim/ditampilkan, bukan aritmetika tanggal.

## 3. Exception & status occurrence

Fakta exception disimpan di `planned_item_occurrences` dengan unique `(planned_item_id, occurrence_date)`:

- `status = paid` → wajib menyimpan `expense_id` (expense aktual yang dibuat).
- `status = skipped` → tanpa expense.

Status turunan occurrence terhadap `referenceDate`:

| Kondisi | Status |
| --- | --- |
| exception `paid` | `PAID` |
| exception `skipped` | `SKIPPED` |
| tanpa exception dan `occurrenceDate < referenceDate` | `OVERDUE` (hanya `expense`) |
| selain itu (termasuk hari ini) | `PLANNED` |

Occurrence `income` bersifat informasional (selalu `PLANNED`, tanpa exception, tanpa reserve) untuk kalender/forecast pengguna; ia tidak menambah `budget.amount` atau aritmetika engine.

## 4. Aksi

- **Pay** (`POST .../occurrences/{date}/pay`, idempoten):
  1. Validasi item `direction = expense`, tanggal adalah occurrence valid dari schedule, budget belum ditutup (`409 BUDGET_ALREADY_CLOSED`), dan `occurrenceDate` berada di dalam periode budget (`400 OCCURRENCE_OUTSIDE_BUDGET_PERIOD`).
  2. Jika sudah `paid` → kembalikan `200` dengan expense & state yang sama.
  3. Jika `skipped` → tolak `409 OCCURRENCE_SKIPPED` (harus unskip dulu).
  4. Dalam satu transaksi: buat Expense (`amount = item.amount`, `occurredOn = occurrenceDate`, `category = item.category`, `note = item.note`, relasi sumber item+tanggal) dan exception `paid` yang merujuk expense tersebut. Kembalikan `expense`, `state`, `impact` pada `referenceDate` (opsional di body; fallback perilaku sama seperti mutasi expense).
- **Skip / unskip**: `skip` membuat/mengganti exception `skipped` (idempoten; `paid` ditolak `409 OCCURRENCE_ALREADY_PAID`); `unskip` menghapus exception `skipped` (idempoten).
- **Hapus expense hasil pay**: service menghapus expense dan exception `paid` terkait dalam transaksi yang sama; occurrence kembali `PLANNED`/`OVERDUE`.
- **Ubah item**: field non-jadwal (nama, nominal, kategori, catatan) boleh diubah selama budget belum ditutup. Perubahan jadwal (`frequency`, `interval`, `startDate`, `endDate`) ditolak `409 SCHEDULE_HAS_PAID_OCCURRENCES` bila sudah ada exception `paid`, agar sejarah tidak berubah; exception `skipped` tetap disimpan dan diabaikan bila tanggalnya tidak lagi dihasilkan.
- **Hapus item**: exception milik item ikut terhapus; expense yang sudah pernah dibuat tetap menjadi fakta pengeluaran.
- Setelah budget ditutup, semua mutasi item `expense` yang tertaut dan pay/skip/unskip ditolak `409 BUDGET_ALREADY_CLOSED`.

## 5. Reserve pada engine

`commitmentReserve(budget, items, exceptions)` = jumlah `item.amount` untuk occurrence `direction = expense` yang:

- tanggalnya berada di dalam `[budget.startDate, budget.endDate]`, dan
- tidak memiliki exception `paid` maupun `skipped` (yaitu status turunan `PLANNED` atau `OVERDUE`).

Total reserve komitmen ditambahkan ke `reserved` yang diberikan ke Budget Engine. Konsekuensi:

- Komitmen yang belum dibayar mengurangi `allocatablePool` sejak awal periode.
- Saat dibayar, reserve turun dan expense aktual tercatat pada transaksi yang sama; tidak ada double counting.
- Mengubah nominal item mengubah reserve periode berjalan secara langsung (jika belum ada exception pada occurrence tersebut).
- Reserve bisa melebihi budget; engine menangani lewat `disposablePool` negatif (status `ATTENTION`).

## 6. Edge cases

| Kasus | Perilaku |
| --- | --- |
| Tanggal 31 di bulan 30 hari | Clamp ke hari terakhir bulan (30). |
| 31 Januari + interval 1 bulan | 28/29 Feb, 31 Mar, 30 Apr, ... |
| 29 Februari + YEARLY | 28 Februari di tahun non-kabisat. |
| Interval 2 minggu mulai Rabu | Rabu setiap 2 minggu; tanggal sebelum start tidak dihasilkan. |
| `endDate` sebelum occurrence berikutnya | Tidak ada occurrence setelah `endDate`. |
| Pay ganda pada tanggal sama | Idempoten; satu expense, satu exception. |
| Pay lalu expense-nya dihapus | Exception `paid` hilang; occurrence kembali `PLANNED`/`OVERDUE` dan reserve dihitung lagi. |
| Pay occurrence di luar periode budget | Ditolak `400 OCCURRENCE_OUTSIDE_BUDGET_PERIOD`. |
| Skip lalu pay | Ditolak `409 OCCURRENCE_SKIPPED` sampai `unskip`. |
| Ubah jadwal setelah ada yang dibayar | Ditolak `409 SCHEDULE_HAS_PAID_OCCURRENCES`. |
| Budget periode diubah | Occurrence yang kini di luar periode tidak di-reserve; expense hasil pay yang di luar periode baru memicu `PERIOD_EXCLUDES_EXPENSES`. |
| Budget ditutup | Mutasi item/pay/skip ditolak `409 BUDGET_ALREADY_CLOSED`. |
| Item `income` | Tidak pernah di-reserve, tidak mengubah angka budget; hanya tampil di kalender. |
| Dua item berbeda dengan jadwal sama | Independen; masing-masing di-reserve. |
