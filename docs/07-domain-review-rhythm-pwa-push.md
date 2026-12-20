# Domain — Review Rhythm, PWA Offline & Push Reminder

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

## 3. Web push reminder

### 3.1 Fakta yang disimpan

- `push_subscriptions`: `id`, `user_id`, `endpoint` (unik per user), `p256dh`, `auth`, `user_agent`, `created_at`, `disabled_at`, `disabled_reason`.
- `notification_preferences` (satu baris per user): `daily_close_enabled` (default false), `daily_close_time` (default `20:00`), `bill_reminder_enabled` (default false), `bill_reminder_days` (array unik dari `{0,1}`, default `{1}`; 1 = H-1, 0 = hari H), `weekly_recap_enabled` (default false), `quiet_hours_start`/`quiet_hours_end` (opsional, `HH:MM`, rentang boleh melewati tengah malam), `timezone` (IANA, default `Asia/Jakarta`).
- `notification_log`: unique `(user_id, kind, occurrence_key)`; mencatat `status` (`pending`/`sent`/`failed`/`suppressed`), `attempt_count`, `sent_at`, `last_error`.

### 3.2 Jenis & jadwal

| Kind | Syarat kirim | occurrence_key |
| --- | --- | --- |
| `daily_close` | Preferensi aktif; waktu lokal ≥ `daily_close_time`; belum ada DayClosure untuk tanggal lokal itu; tanggal masih hari berjalan. | `YYYY-MM-DD` |
| `bill_due` | Preferensi aktif; ada occurrence `expense` belum dibayar/dilewati pada tanggal `today + d` untuk `d ∈ bill_reminder_days`; jam lokal ≥ 08:00. | `<plannedItemId>:<occurrenceDate>:<d>` |
| `weekly_recap` | Preferensi aktif; hari Minggu lokal, jam ≥ 19:00; minggu applicable (ada hari aktif). | `<weekStartDate>` |
| `test` | Diminta pengguna lewat `POST /api/v1/push/test`. | UUID permintaan |

- Pengingat hanya dikirim ke subscription aktif; bila ada beberapa subscription, semua dikirimi dan log tetap satu per occurrence.
- Quiet hours: jika waktu evaluasi berada di dalam `[quiet_hours_start, quiet_hours_end)` (menangani rentang lewat tengah malam), pengiriman ditunda sampai quiet hours berakhir selama occurrence masih relevan dan belum lewat hari. Tidak ada log `sent` saat ditunda.

### 3.3 Scheduler

- Tick tiap 30–60 detik. Setiap tick mencoba `pg_try_advisory_lock` dengan kunci tetap; hanya leader yang memproses.
- Untuk setiap user dengan preferensi aktif, hitung due notifications di timezone user; kirim via Web Push (VAPID); buat/ubah baris `notification_log` secara atomik (insert `pending` atau langsung `sent` dengan unique key; percobaan ulang memperbarui baris yang sama, maksimum 3 attempt).
- Respons 404/410 dari push service → subscription `disabled_at` diisi; kegagalan jaringan dicatat `failed` dan di-retry tick berikutnya.
- Mode proses: in-process saat `RUN_WORKER=true` (default produksi) atau `cmd/worker` terpisah; keduanya memakai fungsi yang sama.
- Batasan: Render free sleep menunda tick sampai instance bangun; ketepatan waktu bukan SLA.

### 3.4 Edge cases push

| Kasus | Perilaku |
| --- | --- |
| Izin notifikasi ditolak | UI menampilkan status; preferensi tidak bisa diaktifkan sampai izin diberikan. |
| Browser tidak mendukung Push API | UI menampilkan pesan tidak didukung; fitur lain tetap jalan. |
| iOS belum di-add ke Home Screen | UI menampilkan panduan; web push iOS 16.4+ hanya untuk PWA home screen. |
| User menutup buku sebelum reminder terkirim | Scheduler melewati `daily_close` (closure sudah ada). |
| User membayar tagihan sebelum H-1 | Occurrence berstatus `PAID`; `bill_due` tidak dikirim. |
| Dua instance API hidup | Advisory lock memastikan satu leader; unique log mencegah kirim ganda. |
| Timezone tidak valid | Ditolak `400 INVALID_TIMEZONE`. |
| Quiet hours melewati tengah malam (22:00–06:00) | Ditangani sebagai rentang melingkar; kirim setelah 06:00 bila masih relevan. |
| Subscription kedaluwarsa (410) | Dinonaktifkan; tidak dicoba lagi. |
| Preferensi diubah di tengah hari | Tick berikutnya memakai preferensi terbaru. |
| Notifikasi uji | Selalu dikirim ke subscription aktif (kecuali quiet hours? **tidak**; test diabaikan quiet hours agar pengguna bisa memverifikasi). |
