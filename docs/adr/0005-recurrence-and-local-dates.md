# ADR-0005 — Recurrence turunan dan LocalDate tanpa wall-clock

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Tagihan berulang punya edge case tanggal (31 di bulan pendek, 29 Februari) dan tidak boleh bergantung pada jam server. Menyimpan setiap occurrence menambah tabel besar dan risiko duplikasi.

## Keputusan

- Aturan jadwal (`FIXED`, `WEEKLY`, `MONTHLY`, `YEARLY`, interval, anchor `startDate`, `endDate` opsional) adalah fakta.
- Occurrence diturunkan on-read untuk rentang tanggal; tidak ada baris occurrence default.
- Pengecualian (`paid` dengan `expense_id`, `skipped`) adalah fakta dengan unique `(planned_item_id, occurrence_date)`.
- Tanggal 31/29/30 di-clamp ke hari terakhir bulan; 29 Februari tahunan menjadi 28 Februari di tahun non-kabisat.
- Semua perhitungan tanggal memakai `LocalDate` Gregorian murni; engine tidak membaca jam dinding. `referenceDate` selalu datang dari pemanggil. Timezone pengguna hanya dipakai scheduler push & tampilan.
- Perubahan field jadwal ditolak bila sudah ada exception `paid` (`SCHEDULE_HAS_PAID_OCCURRENCES`).

## Konsekuensi

- Tidak perlu materialisasi occurrence atau cron untuk membuat tagihan.
- Query occurrence harus menghitung tanggal secara terprogram (diuji unit + properti).
- Riwayat pembayaran tetap terlacak lewat exception `paid` + expense.

## Alternatif ditolak

- Materialisasi semua occurrence ke tabel: butuh job, menangani perubahan jadwal/horizon, dan rawan duplikasi.
- Library RRULE penuh (RFC 5545): fitur berlebih untuk v1; aturan kita eksplisit dan mudah diuji.
