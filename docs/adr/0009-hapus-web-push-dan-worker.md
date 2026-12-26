# ADR-0009 — Hapus web push reminder dan worker

- Status: Accepted
- Tanggal: 2026-12-26
- Menggantikan sebagian: ADR-0007 (bagian push/scheduler), ADR-0008 (bagian worker)

## Konteks

API + worker berjalan di Render Free dan database di Neon Free. Worker reminder melakukan polling database tiap 30 detik untuk mengambil advisory lock dan mengevaluasi pengingat. Polling ini menahan Neon tetap aktif 24/7 sehingga melampaui kuota 100 CU-hours per bulan (setara 400 jam aktif), dan Render Free dibatasi 750 jam instance per workspace per bulan. Kedua kuota tersebut membuat fitur pengingat terjadwal mahal untuk proyek solo yang tetap ingin gratis.

Fitur pengingat bersifat tambahan (P1) dan tidak dibutuhkan untuk alur inti budgeting. Menghapus fitur ini membuat API kembali stateless: tidak ada proses yang memanggil database saat tidak ada request, sehingga API dapat tidur/scale-to-zero dan Neon dapat autosuspend.

## Keputusan

- Hapus Web Push beserta seluruh turunannya: endpoint `/api/v1/push/*` dan `/api/v1/notification-preferences`, service/handler notifikasi, package `platform/push`, dependency `webpush-go`, worker (`cmd/worker`, `internal/worker`), dan env `RUN_WORKER`/`VAPID_*`.
- Hapus UI preferensi notifikasi di halaman Setelan dan listener `push`/`notificationclick` di service worker. App-shell cache dan antrean mutasi offline tetap dipertahankan.
- Hapus tabel `push_subscriptions`, `notification_preferences`, dan `notification_log` lewat migration `000005_remove_push_reminders`.
- Keluarkan `notificationPreferences` dari respons `GET /api/v1/export`.
- Pertahankan `Idempotency-Key`, `idempotency_records`, PWA offline, dan email reset password (Resend).

## Konsekuensi

- Tidak ada pengingat Tutup Buku harian, tagihan jatuh tempo, atau rapor mingguan; test push juga hilang.
- API tidak membutuhkan worker; deployment cukup satu proses API. Image Docker hanya berisi binary `api` dan `migrate`.
- Tidak ada polling database periodik; Neon Free dapat autosuspend setelah idle dan API dapat memakai host scale-to-zero atau Render Free tanpa risiko kehabisan kuota karena worker.
- Respons export JSON kehilangan field `notificationPreferences` (frontend tidak memakainya).
- Data langganan, preferensi, dan log notifikasi lama hilang saat migration; down migration hanya mengembalikan tabel kosong.
- Perilaku PWA yang tersisa: app-shell cache dan replay mutasi offline idempoten.

## Alternatif ditolak

- Memindahkan worker ke host lain: tetap membutuhkan database selalu aktif sehingga Neon Free tetap terlampaui, atau harus membayar Neon Launch.
- Menonaktifkan worker lewat env tetapi mempertahankan kode/tabel: menyisakan dead code, dependency, dan risiko aktif kembali tanpa sengaja.
- Mempertahankan endpoint preferensi tanpa pengirim: tidak ada nilai produk dan menambah schema debt.
