# Glossary — PayManeSayMane

Istilah di dokumen ini adalah satu-satunya definisi yang berlaku. Gunakan istilah ini secara konsisten di kode, API, UI, dan test.

| Istilah | Definisi |
| --- | --- |
| **PayManeSayMane (PMSM)** | Nama produk dan proyek web budgeting adaptif ini. Nama lain yang lebih pendek tidak dipakai di UI publik. |
| **Jatahin 2.0** | Julukan internal untuk konsep yang diwarisi dari Jatahin: budgeting adaptif dengan Budget Engine deterministik. Bukan nama produk. |
| **Periodic Spender** | Pengguna utama: individu dengan uang terbatas yang harus cukup sampai tanggal tertentu. |
| **ReferenceDate / `referenceDate`** | Tanggal lokal (`LocalDate`) yang dikirim pemanggil sebagai "hari ini" untuk perhitungan. Engine tidak pernah membaca jam dinding. |
| **LocalDate** | Tanggal kalender `YYYY-MM-DD` tanpa waktu/zona; selalu ditafsirkan di zona pengguna (default Asia/Jakarta untuk scheduler). |
| **Money** | Nominal IDR sebagai integer `int64` (Rupiah utuh, tanpa floating point). |
| **Budget** | Konfigurasi anggaran milik satu pengguna: nama, nominal, periode, hari aktif, mode alokasi, dan status tutup. |
| **BudgetPeriod** | Rentang tanggal inklusif `startDate..endDate`; `startDate <= endDate`; maksimum 366 hari inklusif. |
| **ActiveDays** | Aturan hari aktif: `EVERY_DAY`, `WEEKDAYS`, `WEEKENDS`, atau `CUSTOM` (daftar hari ISO 1=Senin..7=Minggu). Minimal satu hari aktif dalam periode. |
| **AllocationMode** | Cara alokasi: `CARRY_FORWARD` atau `REBALANCE`. |
| **Expense** | Pengeluaran aktual: nominal > 0, tanggal `occurredOn` di dalam periode budget, kategori tetap, catatan opsional ≤ 200 karakter. |
| **ExpenseCategory** | `Food`, `Transport`, `Shopping`, `Entertainment`, `Bills`, `Health`, `Education`, `Other`. |
| **BaseAllocation** | Jatah dasar per hari aktif dari pembagian pool; pada Carry Forward jumlah seluruh base = pool. |
| **CarryAdjustment** | Saldo carry dari hari sebelumnya yang ditambahkan ke alokasi hari aktif (Carry Forward). |
| **Allocation** | Jatah yang boleh dibelanjakan pada hari itu menurut mode alokasi. |
| **SafeToSpendToday** | `max(0, allocation - todaySpent)` pada `referenceDate`; tidak pernah negatif. |
| **TodayAllocation** | `Allocation` pada `referenceDate`. |
| **TodaySpent** | Jumlah expense pada `referenceDate`. |
| **RemainingBudget** | `budget.amount - total expense` (boleh negatif). |
| **Deficit** | Kekurangan pada `referenceDate`: Carry Forward memakai saldo carry negatif; Rebalance memakai `max(0, todaySpent - todayAllocation)`. |
| **Timeline** | Daftar hari dalam periode berisi `isEligible`, `baseAllocation`, `carryAdjustment`, `allocation`, `spent`, `remainingAfterDay`. |
| **BudgetStatus** | `NOT_STARTED`, `ACTIVE`, `ATTENTION`, `COMPLETED`. |
| **ClosedAt** | Fakta waktu periode ditutup eksplisit; setelah terisi, budget dan expense-nya tidak dapat dimutasi. |
| **DisposablePool** | Basis alokasi setelah reserve: `budget.amount - total reserve komitmen belum dibayar - total reserve setoran goal belum dibayar`; boleh ≤ 0. |
| **Commitment (Planned/Recurring Item)** | Rencana transaksi berulang atau sekali: `direction` (`expense`/`income`), nominal, jadwal. Komitmen `expense` terikat ke satu budget; `income` bersifat user-level. |
| **Schedule** | Aturan pengulangan: `FIXED`, `WEEKLY`, `MONTHLY`, `YEARLY` dengan interval dan anchor tanggal/hari. |
| **Occurrence** | Satu kemunculan turunan dari Schedule pada tanggal tertentu. Tidak disimpan kecuali sebagai exception. |
| **Occurrence Exception** | Fakta untuk occurrence tertentu: `paid` (dengan `expenseId`) atau `skipped`. Unique per `(scheduleId, occurrenceDate)`. |
| **Reserve / Reserved** | Nominal occurrence `expense` belum dibayar dan setoran goal belum dibayar yang mengurangi DisposablePool. |
| **Preview / "Boleh Belanja?"** | Perhitungan murni tanpa side effect yang menunjukkan before/after snapshot dan `nextActiveDay` untuk nominal hipotetis. |
| **Pace** | Indikasi laju relatif terhadap rencana: `ON_TRACK`, `AT_RISK`, atau `OVER`. |
| **Goal / Sinking Fund** | Target tabungan user-level: nama, target nominal, tanggal target, setoran per periode opsional, opsional tertaut satu budget untuk reserve. |
| **GoalContribution** | Fakta setoran ke goal pada tanggal tertentu; progress goal = jumlah kontribusi. |
| **DayClosure / Tutup Buku** | Fakta eksplisit bahwa pengguna meninjau satu `LocalDate`. Unik per `(userId, localDate)`; idempoten. Berlaku juga untuk hari tanpa pengeluaran. |
| **Week** | Senin–Minggu. Target mingguan = `min(5, jumlah hari aktif dalam minggu dari budget yang beririsan)`; minggu tanpa budget beririsan tidak applicable dan tidak memutus streak. |
| **Streak** | Jumlah minggu applicable berurutan yang mencapai target; minggu berjalan tidak memutus streak sebelum selesai. |
| **Badge / Stiker** | Bukti turunan pencapaian review (mis. `first_closure`, `rhythm_week`, `streak_3`, `streak_8`, `closed_50`); bukan mata uang dan tidak menghargai pengeluaran rendah. |
| **ImportBatch** | Satu unggahan file mutasi CSV/XLSX beserta baris terparse, mapping, status, dan hasil commit/undo. |
| **Fingerprint** | SHA-256 dari representasi ternormalisasi baris mutasi + ordinal duplikat dalam file; dipakai untuk dedupe antar impor. |
| **Idempotency-Key** | Header/klien-generated key untuk mutasi rentan retry (terutama replay offline dan commit impor). Request sama mengembalikan hasil tersimpan. |
| **PWA** | Progressive Web App installable dengan service worker, app-shell cache, dan antrean mutasi offline di IndexedDB. |
| **PushSubscription** | Langganan Web Push pengguna (endpoint + keys); dapat dinonaktifkan bila browser menolak. |
| **NotificationPrefs** | Preferensi pengingat: jam Tutup Buku, pengingat tagihan H-1/H, rapor mingguan, quiet hours, timezone. |
| **NotificationLog** | Catatan pengiriman unik per `(userId, kind, occurrenceKey)` untuk mencegah notifikasi ganda. |
| **VAPID** | Kunci dan subject untuk mengirim Web Push. |
