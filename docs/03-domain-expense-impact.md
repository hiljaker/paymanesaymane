# Domain — Expense, Impact & Pratinjau "Boleh Belanja?"

> Status: reviewed · Depends on: [Budget Engine](02-domain-budget-engine.md)

## 1. Expense

Fakta pengeluaran aktual milik satu budget.

| Field | Aturan |
| --- | --- |
| `id` | UUID dibuat aplikasi (bukan default database). |
| `budgetId` | Budget milik user yang sama; ownership ditegakkan repository/service. |
| `amount` | `Money > 0`, `≤ MaxMoney`. |
| `occurredOn` | `LocalDate` di dalam periode budget (`startDate..endDate` inklusif). |
| `category` | Salah satu `Food`, `Transport`, `Shopping`, `Entertainment`, `Bills`, `Health`, `Education`, `Other`. |
| `note` | Opsional; setelah trim maksimal 200 karakter (rune). |
| `createdAt`/`updatedAt` | Timestamp pengguna; konstruktor domain tidak membaca jam dinding. |

### Aturan mutasi

- **Buat/edit** divalidasi terhadap budget (amount, tanggal dalam periode, kategori, catatan). Jika budget sudah ditutup (`closedAt != nil`) → ditolak `409 BUDGET_ALREADY_CLOSED`.
- **Hapus** mengikuti aturan yang sama; menghapus expense merespons state + impact.
- **Edit tanggal** yang keluar dari periode baru ditolak (`ErrExpenseOutsidePeriod`).
- Expense pada hari tidak aktif tetap valid dan memengaruhi budget (INV-BE-07).
- Overspending adalah state valid, bukan error.

## 2. Impact (before/after)

Setiap mutasi expense mengembalikan `ExpenseImpact` yang dihitung dari `referenceDate` yang sama dengan state:

```
ExpenseImpact {
  referenceDate,
  before: StateSnapshot,  // tanpa efek mutasi
  after:  StateSnapshot,  // dengan efek mutasi
  nextActiveDay?: { date, allocationBefore, allocationAfter }
}
```

`StateSnapshot = { safeToSpendToday, todayAllocation, todaySpent, remainingBudget, deficit }` (tanpa timeline).

- `before` dihitung dari fakta sebelum mutasi; `after` dari fakta sesudah mutasi (untuk delete: sebelum/sesudah dibalik secara faktual, `before` = state dengan expense, `after` = tanpa expense).
- `nextActiveDay` adalah hari aktif pertama yang **setelah** `referenceDate`; dihilangkan bila tidak ada. `allocationBefore` diambil dari timeline `before`, `allocationAfter` dari timeline `after`.
- `PATCH` tanpa field (payload kosong) mengembalikan state saja tanpa `impact`.
- Jika mutasi tidak mengubah angka (mis. expense di luar periode ditolak; bukan no-op), tidak ada impact palsu.

## 3. Pratinjau "Boleh Belanja?"

Pratinjau adalah simulasi murni tanpa side effect: engine dijalankan pada fakta saat ini ditambah satu expense hipotetis (nominal > 0, `occurredOn = referenceDate`, kategori diabaikan untuk aritmetika) lalu dibuang.

**Output `PreviewResult`**

- `referenceDate`
- `before`: `StateSnapshot` fakta saat ini
- `after`: `StateSnapshot` bila nominal hipotetis dicatat pada `referenceDate`
- `nextActiveDay`: opsional seperti impact
- `pace`: `ON_TRACK | AT_RISK | OVER`

**Aturan validasi**

- Ditolak `409 BUDGET_ALREADY_CLOSED` bila budget sudah ditutup.
- Ditolak `400 PREVIEW_OUTSIDE_PERIOD` bila `referenceDate` di luar periode budget.
- Nominal ≤ 0 atau > `MaxMoney` ditolak validasi.

**Definisi Pace** (integer, tanpa floating point)

```
spentAfter      = totalSpent + nominalHipotetis
elapsedEligible = jumlah hari aktif dari startDate s.d. referenceDate (inklusif)
totalEligible   = jumlah hari aktif seluruh periode
pool            = allocatablePool (setelah reserve)

ON_TRACK  jika spentAfter * totalEligible <= pool * elapsedEligible
AT_RISK   jika tidak ON_TRACK dan spentAfter <= pool
OVER      jika spentAfter > pool
```

Konsekuensi: pengeluaran yang masih di bawah budget tetapi lebih cepat dari laju linear ditandai `AT_RISK`; melebihi pool ditandai `OVER`. Bila `elapsedEligible == 0` dan belum ada pengeluaran → `ON_TRACK`; jika ada pengeluaran → `AT_RISK` atau `OVER`.

## 4. Edge cases

| Kasus | Perilaku |
| --- | --- |
| Nominal 0 / negatif | Ditolak validasi. |
| Tanggal di luar periode | Ditolak `ErrExpenseOutsidePeriod` (impact tidak dibuat). |
| Budget tertutup | Mutasi dan pratinjau ditolak `409 BUDGET_ALREADY_CLOSED`. |
| Expense pada hari tidak aktif | Diterima; impact menunjukkan perubahan carry/alokasi berikutnya. |
| Expense di tanggal `referenceDate` | `todaySpent` naik; `safeToSpendToday` turun (di-clamp 0). |
| Expense di tanggal setelah `referenceDate` (backfill masa depan dalam periode) | Diterima sebagai fakta; memengaruhi `remainingBudget`, tapi tidak `todaySpent`; `nextActiveDay` menangkap dampaknya bila tanggal itu hari aktif berikutnya. |
| Hapus expense terakhir | `after` kembali ke state tanpa expense; reversibility diuji properti. |
| Dua expense identik pada tanggal sama | Keduanya fakta sah; dijumlahkan; tidak ada dedupe diam-diam. |
| `referenceDate` di luar periode | State `NOT_STARTED`/`COMPLETED`; impact tetap bisa dihitung untuk mutasi yang valid, `nextActiveDay` null. |

## 5. Invariant tambahan

- `before` pada create = state tanpa expense baru; `after` = state dengan expense baru.
- `after.remainingBudget == before.remainingBudget - amount` untuk create; kebalikannya untuk delete.
- `safeToSpendToday ≥ 0` pada before dan after.
- Pratinjau tidak pernah menulis/mengubah fakta dan identik dengan hasil impact bila hipotetis benar-benar disimpan pada tanggal sama.
