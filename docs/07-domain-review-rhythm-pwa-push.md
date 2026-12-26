# Domain — Review Rhythm & PWA Offline

> Status: reviewed · Depends on: Budget Engine, Expense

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

### 2.1 Installability

- Manifest (`/manifest.webmanifest`), ikon 192/512/maskable/apple, `display: standalone`, nama PayManeSayMane, theme color mengikuti The Sticker Ledger.
- Service worker (`/sw.js`, `Cache-Control: no-cache, no-store, must-revalidate`) meng-cache app shell & aset statis; API GET tidak di-cache sebagai sumber kebenaran. Saat offline, UI menampilkan data terakhir di memori + banner status offline.
- Shortcut "Catat" membuka quick-add; install prompt hanya muncul setelah pengguna mendapat nilai (≥ 3 Tutup Buku atau 1 minggu pemakaian), bisa ditolak dan diingat 30 hari. iOS mendapat panduan "Tambahkan ke Layar Utama".

### 2.2 Antrean mutasi offline

- Mutasi yang boleh diantrekan: buat/edit/hapus expense, buat/hapus DayClosure. Setiap item antrean disimpan di IndexedDB:
  `{ key: UUIDv4 (Idempotency-Key), method, endpoint, body, createdAt, attempts, lastError? }`.
- Pengiriman berurutan (satu in-flight); sukses → item dihapus; error jaringan/5xx → retry dengan backoff, item tetap.
- Error validasi/konflik (400/404/409) menandai item `failed` dan tidak dihapus otomatis; UI menjelaskan alasan dan memberi pilihan (edit ulang, buang dengan konfirmasi).
- `401` menghentikan replay dan meminta login ulang tanpa membuang antrean.
- `Idempotency-Key` juga dikirim pada mutasi online yang rentan retry (commit impor, pay occurrence, goal contribution, closure).

### 2.3 Idempotensi API

- Tabel `idempotency_keys`: unique `(user_id, key, endpoint)`, menyimpan `request_hash`, `response_status`, `response_body`, `created_at`; TTL pembersihan ≥ 30 hari.
- Replay dengan hash sama mengembalikan response tersimpan (tanpa efek baru); hash berbeda → `409 IDEMPOTENCY_KEY_REUSED`.
- Endpoint pendukung: `POST/PATCH/DELETE` expense, `POST/DELETE` day-closure, `POST` import commit, `POST` goal contribution, `POST` occurrence pay.
- Operasi yang sudah idempoten secara alami (mis. closure tanggal sama, pay occurrence sama) tetap mengembalikan state terkini; idempotency record mencegah efek ganda saat retry jaringan.

### 2.4 Edge cases offline

| Kasus | Perilaku |
| --- | --- |
| Dua tab mengirim antrean yang sama | Key sama → hanya satu efek; tab lain menerima respons tersimpan. |
| Offline saat membuat expense lalu budget ditutup di tab lain | Replay → `409 BUDGET_ALREADY_CLOSED`; item `failed`, UI menjelaskan. |
| Offline lalu login ulang (session kedaluwarsa) | `401` menghentikan replay; antrean tetap setelah login. |
| Draft form tertutup | Draft versi localStorage; tidak memuat token. |
| Antrean melebihi batas wajar (mis. 200 item) | UI memperingatkan; semua tetap tersimpan sampai pengguna menyelesaikan. |
| Service worker versi baru | `skipWaiting` terkontrol; cache lama dibersihkan saat activate. |

## 3. Web push reminder (dihapus)

Fitur Web Push, preferensi notifikasi, scheduler/worker, serta tabel `push_subscriptions`, `notification_preferences`, dan `notification_log` dihapus oleh [ADR-0009](adr/0009-hapus-web-push-dan-worker.md). Tidak ada pengingat terjadwal; PWA tetap mendukung app-shell cache dan antrean offline di bagian 2.
