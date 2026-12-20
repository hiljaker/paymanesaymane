# ADR-0004 — Model reservasi komitmen dan goal pada engine

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Tanpa komitmen, angka "aman dibelanjakan hari ini" tidak jujur karena tagihan mendatang dan target tabungan belum dikurangkan. Namun mengurangkan saat dibayar saja membuat angka berubah mendadak; mengurangkan dua kali (reserve + expense) menyebabkan double counting.

## Keputusan

- Engine menerima `reserved ≥ 0` (total reserve komitmen belum dibayar + reserve goal periode).
- `disposablePool = budget.amount - reserved` (boleh negatif); `allocatablePool = max(0, disposablePool)` menjadi basis alokasi harian. `remainingBudget` tetap `budget.amount - totalSpent`.
- Komitmen expense yang belum dibayar di dalam periode di-reserve sebesar `amount`.
- Saat occurrence dibayar: dalam satu transaksi dibuat Expense aktual dan exception `paid`. Reserve turun sebesar `amount` yang sama dan expense menambah `spent`; tidak ada double counting.
- Goal: reserve periode dihitung dari fakta **sebelum** periode (`savedBeforePeriod`), sehingga kontribusi di dalam periode tidak membebaskan dana yang sudah dijadwalkan.
- Status `ATTENTION` bila `deficit > 0` atau `remainingBudget < 0` atau `disposablePool < 0`.

## Konsekuensi

- Safe-to-spend di tanggal jatuh tempo konsisten sebelum dan sesudah pembayaran komitmen (diuji properti).
- Reserve bersifat deterministik dari fakta; tidak ada tabel reserve.
- Perubahan nominal/jadwal komitmen langsung tercermin; perubahan setelah ada pembayaran dibatasi (dokumen 04).

## Alternatif ditolak

- Memotong expense saat jatuh tempo secara otomatis (auto-post): mengurangi kendali pengguna dan membutuhkan scheduler untuk mutasi uang; ditunda.
- Envelope per kategori: mengubah thesis satu angka dan menambah kompleksitas; ditolak untuk v1.
