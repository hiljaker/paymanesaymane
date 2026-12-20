# Domain — Goals / Sinking Funds

> Status: reviewed · Depends on: [Budget Engine](02-domain-budget-engine.md) · SRS-GOAL-01..03

## 1. Entitas

**Goal** (user-level):

| Field | Aturan |
| --- | --- |
| `id`, `userId` | UUID; milik satu user. |
| `name` | 1–100 karakter setelah trim. |
| `targetAmount` | `Money > 0`, `≤ MaxMoney`. |
| `targetDate` | `LocalDate` valid. |
| `contributionPerPeriod` | `Money ≥ 0`, `≤ MaxMoney`; 0 berarti tanpa reserve otomatis. |
| `budgetId` | Opsional; bila ada harus budget milik user yang sama. |
| `status` | `ACTIVE` atau `ARCHIVED`. |
| `createdAt`, `updatedAt` | Timestamp pengguna. |

**GoalContribution** (fakta setoran):

| Field | Aturan |
| --- | --- |
| `id`, `goalId`, `userId` | UUID; goal harus milik user yang sama. |
| `amount` | `Money > 0`, `≤ MaxMoney`. |
| `occurredOn` | `LocalDate` valid; tidak boleh di masa depan relatif `referenceDate` yang dikirim pemanggil. |
| `note` | Opsional, ≤ 200 karakter. |
| `createdAt` | Timestamp pengguna. |

Setoran tidak membuat Expense; uang yang disisihkan bukan pengeluaran dan tidak muncul di daftar expense.

## 2. Progress (turunan, tidak disimpan)

- `savedAmount = Σ contributions.amount`
- `remainingAmount = max(0, targetAmount - savedAmount)`
- `progressBps = min(10000, floor(savedAmount * 10000 / targetAmount))` (basis points, integer)
- `achieved = savedAmount >= targetAmount`
- Bila `referenceDate` diberikan dan `targetDate < referenceDate` dan belum `achieved`: `overdue = true`, `shortfallAmount = remainingAmount`.

Kontribusi melebihi target tetap dicatat (progress 100%).

## 3. Reserve pada engine

Goal hanya menambah reserve bila seluruh syarat berikut terpenuhi:

1. `status = ACTIVE`, `budgetId` terisi dan menunjuk budget yang sedang dihitung;
2. `contributionPerPeriod > 0`;
3. `remainingAtStart > 0`;
4. `targetDate >= budget.startDate`.

Perhitungan deterministik per budget memakai fakta sebelum periode:

```
savedBeforePeriod = Σ contributions dengan occurredOn < budget.startDate
remainingAtStart  = max(0, targetAmount - savedBeforePeriod)

jika targetDate <= budget.endDate:
    plannedForPeriod = remainingAtStart            # target jatuh tempo di periode ini
selain itu:
    plannedForPeriod = min(contributionPerPeriod, remainingAtStart)

goalReserve = plannedForPeriod
```

**Aturan kunci:** kontribusi yang terjadi **di dalam** periode berjalan tidak menurunkan reserve periode itu. Uang yang sudah dijadwalkan untuk disisihkan tetap bukan uang belanja sampai periode berakhir. Kontribusi tersebut baru memengaruhi reserve periode berikutnya lewat `savedBeforePeriod`. Dengan begitu mencatat setoran tidak membuat `safeToSpendToday` melompat naik secara tidak wajar.

`goalReserve` untuk semua goal aktif yang tertaut ke budget dijumlahkan dengan reserve komitmen dan diberikan sebagai `reserved` ke Budget Engine.

## 4. Mutasi & aturan

- **Buat/ubah goal**: validasi field; bila `status` diubah ke `ARCHIVED`, reserve berhenti dihitung; mengaktifkan kembali (`ACTIVE`) menghitung reserve lagi. Mengubah `budgetId` memindahkan reserve ke budget baru.
- **Catat kontribusi** (`POST /goals/{id}/contributions`): `amount > 0`, `occurredOn ≤ referenceDate`, goal boleh aktif atau diarsipkan? Kontribusi ditolak `409 GOAL_ARCHIVED` bila goal diarsipkan; boleh kapan pun untuk goal aktif tanpa terikat status tutup budget (kontribusi bukan mutasi budget). Mendukung `Idempotency-Key`; key sama mengembalikan kontribusi & progress yang sama.
- **Hapus kontribusi** (`DELETE /goals/{id}/contributions/{contributionId}`): menghapus fakta; progress dan reserve periode berikutnya menyesuaikan (reserve periode berjalan tidak berubah karena dihitung dari `occurredOn < budget.startDate`).
- **Hapus goal**: konfirmasi eksplisit di UI; seluruh kontribusi goal ikut terhapus (cascade). Bila budget yang tertaut dihapus, goal tetap ada dengan `budgetId = null`.
- Target terlewat bukan error; hanya `overdue` dan `shortfallAmount`.

## 5. Edge cases

| Kasus | Perilaku |
| --- | --- |
| `targetAmount <= 0` | Ditolak validasi. |
| `contributionPerPeriod > targetAmount` | Reserve dibatasi `remainingAtStart`. |
| `contributionPerPeriod = 0` | Goal tanpa reserve; progress tetap dihitung. |
| `targetDate` sebelum `budget.startDate` | Tidak ada reserve untuk budget itu; goal dapat berstatus `overdue` saat referenceDate lewat. |
| `targetDate` di dalam periode budget | Reserve = seluruh `remainingAtStart` pada periode itu. |
| Setoran di dalam periode berjalan | Progress naik; reserve periode berjalan tidak berubah. |
| Setoran sebelum periode dimulai | Mengurangi `remainingAtStart` periode berikutnya. |
| Setoran melebihi target | Diizinkan; progress 100%; reserve periode berikutnya 0. |
| Goal diarsipkan | Reserve 0; progress tersimpan; kontribusi baru ditolak. |
| Budget ditutup | Goal & kontribusi tetap dapat dikelola; reserve tidak memengaruhi mutasi budget (yang memang ditolak). |
| Kontribusi di masa depan | Ditolak `400 CONTRIBUTION_IN_FUTURE`. |
| Dua setoran `Idempotency-Key` sama | Satu fakta; response sama. |
| Hapus goal | Goal + kontribusi hilang; tidak ada perubahan pada expense/budget facts. |
