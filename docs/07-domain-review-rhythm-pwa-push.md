# Domain — Review Rhythm, PWA Offline & Push Reminder

> Status: reviewed (bagian rhythm) · PWA/push dilengkapi di PMSM-11 · Depends on: Budget Engine, Expense

## 1. Review rhythm

### 1.1 DayClosure (Tutup Buku)

- Fakta eksplisit milik user: `(userId, localDate, createdAt)`, unik per `(userId, localDate)`.
- **Idempoten**: membuat closure yang sudah ada mengembalikan `200` dengan fakta yang sama; membuat baru `201`.
- Tanggal boleh hari tanpa pengeluaran; unitnya "hari yang ditinjau", bukan "hari ada pengeluaran".
- Jendela penulisan: `referenceDate - 7 hari ≤ localDate ≤ referenceDate` (tanggal lokal pengguna yang dikirim klien). Di luar itu ditolak `400 INVALID_CLOSURE_DATE`.
- Menghapus closure (undo "Buka lagi") menghapus fakta; `404 CLOSURE_NOT_FOUND` bila tidak ada.
- `referenceDate` selalu dari pemanggil; server tidak memakai jam dinding untuk derivasi.

### 1.2 Minggu dan target

- Minggu = Senin–Minggu. Minggu berjalan = minggu yang memuat `referenceDate`.
- Sebuah hari dalam minggu dianggap **eligible** bila ada budget yang periodenya memuat tanggal itu dan `ActiveDays.IsEligible(date)` untuk budget tersebut (gabungan beberapa budget).
- `eligibleDaysInWeek` = jumlah hari eligible Senin–Minggu.
- `applicable = eligibleDaysInWeek > 0`.
- `target = applicable ? min(5, eligibleDaysInWeek) : 0`.
- `closedCount` = jumlah closure unik pada minggu itu dengan tanggal ≤ `referenceDate`.
- `achieved = applicable && closedCount >= target`.
- Closure di masa depan relatif `referenceDate` diabaikan.

### 1.3 Streak

- Minggu tidak applicable tidak memutus streak.
- Untuk setiap minggu applicable yang sudah selesai (sebelum minggu berjalan): `achieved` menambah streak, tidak `achieved` mereset streak.
- Minggu berjalan: jika `achieved` dihitung menambah `currentWeeklyStreak`; jika belum, tidak memutus (masih berjalan).
- `longestWeeklyStreak` = streak terpanjang dari seluruh minggu applicable sampai `referenceDate`.
- Perhitungan dimulai dari minggu paling awal yang memuat budget atau closure (mana yang lebih awal); minggu tanpa budget/closure sebelum itu tidak applicable.

### 1.4 Progress & badge

`Progress` (semua turunan, tidak dipersistensi):

- `referenceDate`
- `week`: `startDate`, `endDate`, `days[7]` (`date`, `closed`, `hasExpense`, `isEligible`), `eligibleDays`, `targetDays`, `closedCount`, `achieved`, `applicable`
- `currentWeeklyStreak`, `longestWeeklyStreak`
- `lastClosureDate` (opsional)
- `totalClosedDays` (closure unik ≤ referenceDate)
- `totalNoSpendDays` (closure unik ≤ referenceDate yang tanggalnya tidak punya expense)
- `badges`: daftar tetap `Badge { code, earned }` dengan urutan:
  1. `first_closure` — `totalClosedDays ≥ 1`
  2. `rhythm_week` — minimal satu minggu applicable `achieved`
  3. `streak_3` — `longestWeeklyStreak ≥ 3`
  4. `streak_8` — `longestWeeklyStreak ≥ 8`
  5. `closed_50` — `totalClosedDays ≥ 50`
- `hasActiveBudget`: ada budget `closedAt == nil` dengan `startDate ≤ referenceDate ≤ endDate`.

Badge tidak pernah memberi hadiah karena pengeluaran rendah; hanya karena perilaku meninjau.

### 1.5 Edge cases rhythm

| Kasus | Perilaku |
| --- | --- |
| Budget belum mulai | `hasActiveBudget = false`; minggu belum applicable (kecuali budget mulai di minggu itu → hari eligible dihitung) |
| Budget selesai/ditutup | Hari dalam periode tetap dihitung eligible; `hasActiveBudget` hanya budget terbuka yang memuat referenceDate |
| Minggu tanpa budget beririsan | `applicable = false`, `target = 0`, tidak memutus streak |
| Closure tanggal tanpa pengeluaran | Sah, dihitung `closedCount`; menambah `totalNoSpendDays` |
| Closure di hari tidak aktif | Sah dan dihitung `closedCount`; tidak menambah `eligibleDays` |
| Budget weekend-only (2 hari) | `target = min(5, 2) = 2` |
| Dua closure tanggal sama (input ganda) | Dianggap satu (unique/set) |
| Closure setelah `referenceDate` | Diabaikan dalam progress |
| `referenceDate` tahun kabisat / pergantian tahun | Minggu dihitung dengan tanggal kalender biasa; 29 Feb valid |
| `referenceDate` nol | Tolak `ErrInvalidReferenceDate` |

## 2. PWA installable & offline queue

*(Ringkas; detail perilaku dan edge case dilengkapi PMSM-11 bersama ADR-0007.)*

- PWA installable: manifest, ikon 192/512/maskable/apple, service worker app shell, shortcut "Catat".
- Mutasi offline (catat/edit/hapus expense, Tutup Buku) disimpan di IndexedDB sebagai antrean berisi `Idempotency-Key` buatan klien; dikirim berurutan saat online.
- Replay idempoten: API menyimpan `(userId, key, endpoint)` + hash request + response; replay sama mengembalikan response tersimpan; payload berbeda dengan key sama → `409 IDEMPOTENCY_KEY_REUSED`.
- Konflik (budget ditutup, 404, validasi) tidak menghapus antrean diam-diam; UI menjelaskan dan meminta keputusan pengguna.
- Draft form dan antrean tidak memuat data sensitif di luar fakta yang dimasukkan pengguna.

## 3. Web push reminder

*(Ringkas; detail dilengkapi PMSM-11.)*

- Preferensi pengguna: `dailyCloseEnabled` + `dailyCloseTime`, `billReminderEnabled` + `billReminderDays` (H-1/H), `weeklyRecapEnabled`, `quietHoursStart/End`, `timezone` (default `Asia/Jakarta`).
- Langganan push disimpan (endpoint + keys); izin diminta setelah gesture eksplisit; iOS hanya untuk PWA yang ditambahkan ke Home Screen.
- Scheduler berjalan tiap 30–60 detik (in-process dengan `RUN_WORKER=true` atau `cmd/worker`) dan mengambil advisory lock agar hanya satu leader.
- `notification_log` unik per `(userId, kind, occurrenceKey)` mencegah notifikasi ganda; subscription yang gagal permanen (404/410) dinonaktifkan.
- Keterbatasan Render free (instance tidur) berarti pengiriman reminder dapat tertunda sampai instance bangun; dicatat di runbook.
