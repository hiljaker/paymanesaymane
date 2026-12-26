# ADR-0007 — Offline queue, Idempotency-Key, dan web push scheduler

- Status: Sebagian dicabut oleh ADR-0009 — offline queue dan `Idempotency-Key` tetap berlaku; web push, scheduler, dan worker dihapus.
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

PWA harus tetap bisa mencatat pengeluaran saat offline dan mengirim pengingat terjadwal tanpa infrastruktur queue terpisah. Deploy API berada di Render free (bisa tidur) dan web-only.

## Keputusan

- Service worker kustom (tanpa dependency runtime baru) meng-cache app shell; mutasi offline (expense/closure) disimpan di IndexedDB dengan `Idempotency-Key` UUID buatan klien dan dikirim berurutan saat online.
- API menyimpan `idempotency_keys (user_id, key, endpoint, request_hash, response_status, response_body, created_at)` dengan unique `(user_id, key, endpoint)`; replay identik mengembalikan respons tersimpan; hash berbeda → `409 IDEMPOTENCY_KEY_REUSED`. Mendukung mutasi expense, closure, import commit, goal contribution, pay occurrence.
- ~~Push: VAPID; tabel `push_subscriptions` dan `notification_preferences` serta `notification_log` unik `(user_id, kind, occurrence_key)`. Izin diminta setelah gesture; iOS hanya untuk PWA yang di-add ke Home Screen.~~ (dicabut ADR-0009)
- ~~Scheduler berjalan tiap 30–60 detik di proses API bila `RUN_WORKER=true` (default produksi) atau `cmd/worker` terpisah; memakai `pg_try_advisory_lock` agar hanya satu leader. Jenis pengingat: `daily_close`, `bill_due` (H-1/H), `weekly_recap`, `test`. Quiet hours menunda pengiriman sampai jam tenang berakhir selama occurrence masih relevan.~~ (dicabut ADR-0009)
- ~~Subscription yang gagal permanen (404/410) dinonaktifkan.~~ (dicabut ADR-0009)

## Konsekuensi

- Tidak perlu RabbitMQ/worker berbayar; deploy tetap satu service API.
- ~~Render free sleep dapat menunda reminder sampai instance bangun; dicatat di runbook dan UI tidak menjanjikan ketepatan detik.~~ (dicabut ADR-0009)
- Retry offline aman karena idempotensi; konflik (budget ditutup/validasi) tidak menghapus antrean tanpa keputusan pengguna.

## Alternatif ditolak

- Outbox + RabbitMQ + worker terpisah: lebih andal untuk skala besar, tetapi biaya/kompleksitas berlebih untuk v1.
- Cron cloud menembak endpoint setiap menit: butuh secret endpoint dan tetap bergantung instance bangun; advisory lock in-process lebih sederhana.
