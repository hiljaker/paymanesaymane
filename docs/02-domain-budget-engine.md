# Domain — Budget Engine

> Status: reviewed · Depends on: [glossary](01-glossary.md) · Dipakai oleh: SRS-EXP-05, SRS-BUD-02, SRS-COM-04, SRS-GOAL-03

## 1. Peran

Budget Engine adalah fungsi murni (`api/internal/domain/engine`) yang menerima fakta dan mengembalikan state turunan. Engine:

- tidak melakukan I/O, tidak memakai database/HTTP, tidak membaca jam dinding;
- tidak memutasi input;
- deterministik dan idempoten: input sama → output identik;
- memvalidasi invariant sendiri (tidak percaya begitu saja pada pemanggil).

## 2. Input dan output

**Fakta input**

| Field | Aturan |
| --- | --- |
| `budget` | Budget valid: `amount > 0` dan `≤ MaxMoney` (`999.999.999.999.999` IDR), `startDate <= endDate`, span ≤ 366 hari inklusif, minimal 1 hari aktif, mode valid. |
| `expenses` | Daftar Expense valid: `amount > 0`, `occurredOn` di dalam periode budget. Urutan tidak bermakna. |
| `reserved` | Total reserve komitmen + setoran goal yang belum dibayar (≥ 0). Detail di dokumen 04/05. |
| `referenceDate` | `LocalDate` "hari ini" dari pemanggil (tanggal lokal pengguna). Boleh sebelum/sesudah periode. |

**Output `BudgetState`**

`totalBudget`, `reservedAmount`, `disposablePool`, `allocatablePool`, `totalSpent`, `remainingBudget`, `status`, `referenceDate`, `todayAllocation`, `todaySpent`, `safeToSpendToday`, `deficit`, `timeline[]`.

Setiap `AllocationDay`: `date`, `isEligible`, `baseAllocation`, `carryAdjustment`, `allocation`, `spent`, `remainingAfterDay`.

## 3. Disposable pool & reserve

```
disposablePool  = budget.amount - reserved          (boleh negatif)
allocatablePool = max(0, disposablePool)            (basis alokasi harian)
```

- Reserve hanya memengaruhi alokasi; `remainingBudget = budget.amount - totalSpent` tidak dikurangi reserve.
- Jika reserve melebihi budget, `disposablePool < 0`, `allocatablePool = 0`, `safeToSpendToday = 0`, dan status `ATTENTION` (shortfall terlihat dari `disposablePool`).
- Saat komitmen dibayar atau goal disetor, reserve turun dan expense/contribution tercatat dalam transaksi yang sama (dokumen 04/05), sehingga tidak terjadi double counting.

## 4. Algoritma

Agregasi expense per tanggal lebih dahulu (`spentByDate`), sehingga urutan input tidak berpengaruh. Timeline selalu berisi seluruh tanggal periode secara menaik (`startDate..endDate` inklusif).

### 4.1 Carry Forward

- `baseQuotient, baseRemainder = allocatablePool divmod eligibleDays`.
- Hari aktif ke-`i` (0-based, urut tanggal) mendapat `baseAllocation = baseQuotient + (1 jika i < baseRemainder)`. Jadi seluruh base berjumlah tepat `allocatablePool`; sisa pembagian diberikan ke hari aktif paling awal.
- `carryBalance` mulai 0.
- Hari aktif: `carryAdjustment = carryBalance`; `allocation = baseAllocation + carryAdjustment`; `carryBalance = allocation - spent`.
- Hari tidak aktif: `baseAllocation = 0`, `carryAdjustment = 0`, `allocation = 0`; `carryBalance = carryBalance - spent` (pengeluaran di hari libur tetap mengurangi carry berikutnya).
- `remainingAfterDay = budget.amount - totalSpent s.d. tanggal itu`.
- Pada `referenceDate`:
  - `todayAllocation = allocation` hari itu,
  - `todaySpent = spent` hari itu,
  - `safeToSpendToday = max(0, todayAllocation - todaySpent)`,
  - `deficit = max(0, -carryBalance)` setelah hari itu diproses.

### 4.2 Rebalance

- `remainingAllocatable` mulai `allocatablePool`.
- Untuk setiap hari: `remainingEligible` = jumlah hari aktif dari hari itu sampai `endDate` inklusif.
- Hari aktif: jika `remainingAllocatable > 0`, `allocation = ceil(remainingAllocatable / remainingEligible)` (pembagian integer, sisa > 0 menambah 1); selain itu `allocation = 0`. `baseAllocation = allocation`, `carryAdjustment = 0`.
- Hari tidak aktif: `allocation = 0`.
- Setelah hari diproses: `remainingAllocatable = remainingAllocatable - spent`; `remainingAfterDay = budget.amount - totalSpent s.d. tanggal itu`.
- Pada `referenceDate`:
  - `todayAllocation = allocation` hari itu,
  - `todaySpent = spent` hari itu,
  - `safeToSpendToday = max(0, todayAllocation - todaySpent)`,
  - `deficit = max(0, todaySpent - todayAllocation)`.

Rebalance adalah snapshot; jumlah alokasi harian tidak diharapkan sama dengan budget. Tidak ada reserve otomatis atas alokasi yang tidak dibelanjakan.

### 4.3 Status

| Kondisi (dievaluasi berurutan) | Status | Nilai hari ini |
| --- | --- | --- |
| `budget.closedAt != nil` | `COMPLETED` | `todayAllocation = todaySpent = safeToSpendToday = deficit = 0` |
| `referenceDate < startDate` | `NOT_STARTED` | idem nol |
| `referenceDate > endDate` | `COMPLETED` | idem nol |
| selain itu, jika `deficit > 0` atau `remainingBudget < 0` atau `disposablePool < 0` | `ATTENTION` | nilai hasil perhitungan |
| selain itu | `ACTIVE` | nilai hasil perhitungan |

`totalSpent` dan `remainingBudget` tetap dihitung untuk semua status. Timeline tetap dikembalikan.

## 5. Invariant

| ID | Invariant |
| --- | --- |
| INV-BE-01 | Money selalu integer `int64` IDR; `budget.amount`, `expense.amount` ∈ `(0, MaxMoney]`; `reserved ≥ 0`. |
| INV-BE-02 | `len(timeline) == jumlah hari periode`; urut menaik; `isEligible` sama dengan hitungan `ActiveDays`; minimal 1 hari aktif. |
| INV-BE-03 | Carry Forward: `Σ baseAllocation == allocatablePool`; selisih base antar hari aktif ≤ 1; sisa pembagian diberikan ke hari aktif paling awal. |
| INV-BE-04 | Rebalance: untuk hari aktif dengan `remainingAllocatable > 0`, `allocation == ceil(remainingAllocatable / remainingEligible)`; hari tidak aktif selalu 0. |
| INV-BE-05 | `remainingAfterDay` setiap hari == `budget.amount - Σ spent s.d. hari itu`; `remainingBudget == totalBudget - totalSpent`; nilai boleh negatif. |
| INV-BE-06 | `safeToSpendToday == max(0, todayAllocation - todaySpent)`; tidak pernah negatif. |
| INV-BE-07 | Expense pada hari tidak aktif valid dan mengurangi `remainingBudget` serta carry/alokasi hari berikutnya. |
| INV-BE-08 | Determinisme & idempotence: dua pemanggilan dengan input sama menghasilkan `BudgetState` identik; input tidak berubah. |
| INV-BE-09 | Order independence: permutasi daftar expense tidak mengubah output. |
| INV-BE-10 | Reversibility: menambah lalu menghapus satu expense mengembalikan state ke state semula (dengan referenceDate sama). |
| INV-BE-11 | Isolasi: perhitungan satu budget hanya bergantung pada fakta budget itu. |
| INV-BE-12 | `disposablePool == totalBudget - reservedAmount`; `allocatablePool == max(0, disposablePool)`; reserve tidak mengubah `remainingBudget`. |
| INV-BE-13 | Status koheren dengan aturan §4.3; periode tertutup/di luar periode selalu menolkan nilai hari ini. |

## 6. Edge case matrix

| Kasus | Perilaku yang diwajibkan |
| --- | --- |
| `amount <= 0` atau `> MaxMoney` | Tolak (`ErrInvalidBudgetAmount`). |
| Expense `amount <= 0` atau `> MaxMoney` | Tolak (`ErrInvalidExpenseAmount`). |
| `startDate > endDate` | Tolak (`ErrInvalidBudgetPeriod`). |
| Span > 366 hari inklusif | Tolak (`ErrBudgetPeriodTooLong`). |
| 0 hari aktif | Tolak (`ErrNoEligibleDays`). |
| Mode tidak dikenal | Tolak (`ErrInvalidAllocationMode`). |
| `reserved < 0` | Tolak (`ErrInvalidReservedAmount`). |
| Expense di luar periode budget | Tolak (`ErrExpenseOutsidePeriod`). |
| Expense pada hari tidak aktif | Terima; kurangi carry/remaining. |
| Total expense > budget | Terima; `remainingBudget` negatif; `safeToSpendToday` tetap ≥ 0; status `ATTENTION`. |
| Reserve > budget | `disposablePool` negatif; `allocatablePool` 0; alokasi 0; `safeToSpendToday` 0; status `ATTENTION`. |
| `referenceDate` sebelum periode | `NOT_STARTED`; nilai hari ini 0; timeline tetap terisi. |
| `referenceDate` sesudah periode | `COMPLETED`; nilai hari ini 0; timeline tetap terisi. |
| Budget ditutup (`closedAt != nil`) | `COMPLETED`; nilai hari ini 0; mutasi ditolak service. |
| Pembagian tidak habis (mis. 100.000 / 3 hari) | Base 33.334, 33.333, 33.333. |
| Budget 1 hari | Base = allocatable pool, carry 0. |
| Expense ganda tanggal sama | Dijumlahkan; tidak ada urutan yang berarti. |
| Expense pada `referenceDate` hari libur | Valid; `todaySpent > 0`, `todayAllocation = 0`, `safe = 0`, defisit mencatat kekurangan. |
| Referensi tanggal setelah periode tapi budget belum ditutup | `COMPLETED` (derived), bukan `ACTIVE`. |
| Dua budget berbeda | Independen; tidak ada state bersama. |
| `referenceDate` nol | Tolak (`ErrInvalidReferenceDate`). |

## 7. Rencana pengujian

- Unit table-driven: semua edge case di atas, contoh Carry Forward/ Rebalance manual, status.
- Property test (`pgregory.net/rapid`): INV-BE-02..13 untuk kombinasi acak periode ≤ 366 hari, hari aktif, mode, reserve, expense acak.
- Bench benchmark engine untuk timeline panjang.
