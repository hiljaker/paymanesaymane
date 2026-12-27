---
name: PayManeSayMane
description: "The Sticker Ledger — Neo-Brutalist budgeting surface for daily safe-to-spend"
colors:
  canvas-paper: "#FFFDF7"
  canvas-night: "#121214"
  surface-paper: "#FFFFFF"
  surface-night: "#1E1E24"
  surface-subtle-paper: "#F9FAFB"
  surface-subtle-night: "#18181C"
  warm-paper: "#FFFBE6"
  warm-night: "#25241E"
  signal-yellow: "#FFE15D"
  signal-yellow-hover: "#FFD233"
  signal-yellow-night: "#FFD233"
  signal-yellow-night-hover: "#F5C518"
  sage-mint: "#A8E6CF"
  sage-mint-hover: "#8CE0C3"
  sage-mint-night: "#7EE787"
  sage-mint-night-hover: "#6ED877"
  coral-warning: "#FF8BA7"
  coral-warning-hover: "#FF7092"
  coral-warning-night: "#FF7597"
  coral-warning-night-hover: "#F4587E"
  sky-blue: "#89CFF0"
  sky-blue-night: "#79C0FF"
  muted-gray: "#F3F4F6"
  muted-gray-night: "#2A2A33"
  ink: "#000000"
  paper-ink: "#FFFFFF"
  text-secondary: "#475569"
  text-secondary-night: "#A1A1AA"
  hairline: "#E5E7EB"
  hairline-night: "#3F3F46"
  danger: "#B91C1C"
  danger-night: "#FF6B7A"
  info: "#1D4ED8"
  info-night: "#60A5FA"
  success: "#15803D"
  success-night: "#4ADE80"
  warning: "#A15C07"
  warning-night: "#FBBF24"
typography:
  display:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "3rem"
    fontWeight: 800
    lineHeight: 1.15
    letterSpacing: "-0.03em"
  headline:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "2.5rem"
    fontWeight: 800
    lineHeight: 1.2
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "1.35rem"
    fontWeight: 800
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  body:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "0.95rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "0.9rem"
    fontWeight: 700
    lineHeight: 1.4
    letterSpacing: "0.01em"
  kicker:
    fontFamily: "Plus Jakarta Sans, system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 800
    lineHeight: 1.3
    letterSpacing: "0.05em"
  money:
    fontFamily: "JetBrains Mono, Fira Code, monospace"
    fontSize: "3.5rem"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.04em"
rounded:
  sm: "8px"
  md: "12px"
  timeline: "14px"
  lg: "16px"
  pill: "9999px"
spacing:
  xs: "8px"
  sm: "12px"
  md: "16px"
  lg: "24px"
  xl: "32px"
  "2xl": "48px"
components:
  button-primary:
    backgroundColor: "{colors.signal-yellow}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "8px 20px"
  button-primary-hover:
    backgroundColor: "{colors.signal-yellow-hover}"
  button-secondary:
    backgroundColor: "{colors.sage-mint}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "8px 20px"
  button-danger:
    backgroundColor: "{colors.coral-warning}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "8px 20px"
  button-outline:
    backgroundColor: "{colors.surface-paper}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "8px 20px"
  input:
    backgroundColor: "{colors.surface-paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.md}"
    padding: "12px 16px"
  card:
    backgroundColor: "{colors.surface-paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "24px"
  card-hero:
    backgroundColor: "{colors.signal-yellow}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "24px"
  badge:
    backgroundColor: "{colors.signal-yellow}"
    textColor: "{colors.ink}"
    typography: "{typography.kicker}"
    rounded: "{rounded.pill}"
    padding: "4px 14px"
  wordmark:
    backgroundColor: "{colors.signal-yellow}"
    textColor: "{colors.ink}"
    typography: "{typography.title}"
    rounded: "{rounded.md}"
    padding: "4px 12px"
---

# Design System: PayManeSayMane

## Overview

**Creative North Star: "The Sticker Ledger"** (diwarisi dari Jatahin, di-rebrand ke PayManeSayMane).

PayManeSayMane terlihat seperti buku kas rumah tangga yang sering dipakai dan ditempeli stiker. Halamannya tenang seperti kertas ledger; angka dan aksi yang bersuara. Garis tinta tipis memisahkan permukaan statis, sementara garis tebal dan hard offset shadow hanya muncul pada benda yang bisa ditekan, baris yang bisa diubah, penanda hari ini, dan hero angka. Sistem ini blak-blakan, hangat, dan taktil: ia menyebut angka, menjelaskan angka, lalu menyingkir dari jalan.

Antarmuka dibangun untuk pengecekan harian berulang, bukan untuk menjelajah. Hierarki sengaja tidak simetris: `safeToSpendToday` adalah elemen terbesar di layar, angka pendukung lebih kecil dan dikelompokkan dalam tile berlabel, sisanya menunggu di balik aksi eksplisit. Warna adalah lapisan stiker: kuning menandai angka yang harus ditindaklanjuti, mint menandai aman, coral menandai defisit/terlambat, biru menandai informasi. Kanvas tidak pernah menjadi gradient atau mood piece.

Mode gelap bukan dunia cyber yang berbeda; ia adalah edisi obsidian dari objek yang sama, dengan garis putih dan palet stiker yang sama. Humor boleh ada di label dan empty state, tidak pernah di angka: produk ini jenaka soal budgeting, presisi soal uang.

**Key Characteristics:**

- Kanvas ivory hangat (terang) dan obsidian near-black (gelap), satu warna latar datar per halaman.
- Permukaan statis memakai garis tinta 1.5px tanpa shadow; kontrol, input, modal, baris interaktif, penanda hari ini, dan hero memakai garis 2.5px dan hard offset shadow.
- Hard offset shadow tanpa blur ke kanan bawah; kedalaman bersifat struktural, bukan ambient. Kartu informasional diam tanpa shadow.
- Warna stiker terbatas pada kuning, mint, coral, biru, dan abu netral.
- Plus Jakarta Sans untuk bahasa, JetBrains Mono untuk angka uang; tracking negatif pada display.
- Persegi membulat (12–16px); radius pill hanya untuk badge, chip, dan progress track.
- Perilaku tekan taktil pada kontrol dan baris list; kartu informasi statis tidak bergerak.
- Tanpa eyebrow, nomor urut dekoratif, atau badge hiasan di atas heading. Label kecil hanya untuk field, tanggal, dan metadata nyata.
- Microcopy Indonesia yang langsung, kering, dan sedikit nyeleneh; tanpa ornamen pada data finansial.

## Colors

Palet berperilaku seperti tinta cetak dan kertas berwarna: satu kanvas hangat/obsidian, garis hitam/putih, dan lima isian stiker yang masing-masing membawa satu makna.

### Primary

- **Signal Yellow** (`signal-yellow`, `signal-yellow-night`): hero safe-to-spend, CTA utama, wordmark, item menu terpilih, dan penanda "HARI INI" di timeline. Warna paling lantang; hanya untuk satu angka yang harus ditindaklanjuti.

### Secondary

- **Sage Mint** (`sage-mint`, `sage-mint-night`): state positif. Status aman, pengeluaran terkendali, sisa budget, occurrence yang sudah dibayar, tombol sekunder.
- **Coral Warning** (`coral-warning`, `coral-warning-night`): defisit, overspending, tagihan terlambat, konfirmasi destruktif. Warna state, bukan wash error umum.

### Tertiary

- **Sky Blue** (`sky-blue`, `sky-blue-night`): badge informasional seperti allocation mode, komitmen mendatang, pemasukan terencana, dan status belum mulai.

### Neutral

- **Warm Ivory / Obsidian** (`canvas-paper`, `canvas-night`): kanvas halaman. Jangan diganti color field atau gradient.
- **Paper / Obsidian Surface** (`surface-paper`, `surface-night`): kartu standar, modal, header, menu, input.
- **Subtle Canvas** (`surface-subtle-paper`, `surface-subtle-night`): area inset seperti empty state dan progress track.
- **Warm Paper** (`warm-paper`, `warm-night`): alternatif kartu untuk onboarding dan blok ringkasan.
- **Muted Gray** (`muted-gray`, `muted-gray-night`): selesai, disabled, occurrence dilewati, isian prioritas rendah.
- **Ink / Paper Ink** (`ink`, `paper-ink`): teks, garis, shadow. Tinta selalu murni, tidak dilembutkan menjadi charcoal.
- **Slate Secondary** (`text-secondary`, `text-secondary-night`): metadata, helper copy, tanggal. Contrast AA di kedua mode.
- **Hairline** (`hairline`, `hairline-night`): divider internal kontras rendah. Garis struktural tidak memakai hairline; pakai ink/paper ink.
- **Semantic status** (`danger`, `success`, `info`, `warning` + night): teks feedback dan alert. Permukaan atensi besar memakai coral atau kuning.

### Named Rules

**The Sticker Rule.** Warna hanya muncul sebagai isian terbatas pada kartu, badge, tombol, atau tile ikon. Kanvas tetap satu warna datar. Tanpa gradient, glassmorphism, atau color wash transparan. Palet tertutup: kuning, mint, coral, biru, netral; hue baru harus menggantikan yang ada, bukan menambah warna.

**The One Yellow Rule.** Kuning memiliki satu permukaan dominan per view, biasanya hero safe-to-spend atau CTA utama. Dua blok kuning besar yang bersaing adalah kegagalan hierarki; wordmark dan penanda kecil "HARI INI" tidak dihitung blok kedua.

**The Night Shift Rule.** Dark mode mempertahankan struktur dan stiker yang sama. Kanvas menjadi obsidian, garis netral menjadi putih, permukaan berwarna tetap bergaris hitam dan bertulisan hitam. Jangan menciptakan bahasa visual kedua untuk dark mode.

**The Black-On-Color Rule.** Teks di atas kuning, mint, coral, atau biru selalu hitam. Teks putih hanya untuk permukaan gelap netral dan CTA hitam. Ini sekaligus aturan kontras dan metafora stiker: kertas berwarna dicetak dengan tinta hitam.

## Typography

**Display Font:** Plus Jakarta Sans (system-ui, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif)
**Body Font:** Plus Jakarta Sans
**Money Font:** JetBrains Mono (Fira Code, monospace)

Font di-self-host (WOFF2) dan tidak memanggil Google Fonts saat runtime. Karakter: sans geometris-humanis dengan bobot cukup untuk terasa dicap, dipasangkan monospace untuk nominal agar uang terbaca sebagai data ledger, bukan prosa.

### Hierarchy

- **Display** (800, 1.85rem → 3rem, 1.15): pernyataan level halaman dan headline landing. Tracking mengetat seiring ukuran (-0.03em). Landing boleh sampai 3.75rem.
- **Headline** (800, 1.5rem → 2.5rem, 1.2): judul section dan modal.
- **Title** (800, 1.35rem → 1.65rem, 1.25): judul kartu dan wordmark.
- **Body** (400, 0.8rem → 0.95rem, 1.5): paragraf, deskripsi, helper. Panjang baris 65–75ch untuk teks panjang.
- **Label** (700, 0.85rem → 0.9rem, 0.01em): tombol, label kompak, baris mirip tabel.
- **Kicker** (800, 0.725rem → 0.75rem, uppercase, 0.05em): label field, eyebrow, caption tile.
- **Money** (800–900, 1.85rem → 3.5rem, 1.0–1.1, -0.04em): angka safe-to-spend dan nominal yang ditekankan, dalam JetBrains Mono.

### Named Rules

**The Ledger Mono Rule.** Angka yang ditindaklanjuti pengguna memakai JetBrains Mono. Angka ringkasan pendukung boleh memakai display face; paragraf, label, dan tanggal tidak pernah memakai mono.

**The Stamped Caps Rule.** Uppercase hanya untuk kicker, label field, dan penanda "HARI INI". Badge status memakai sentence case ("Aman Berbelanja", "Perhatian: Defisit", "Terlambat").

**The Tight Display Rule.** Tracking negatif milik display, title, dan money. Body dan label tetap nol atau sedikit positif.

## Layout

Halaman adalah container MUI terpusat di atas satu kanvas. Dashboard dan halaman aplikasi lain memakai `lg` (1200px) dengan padding samping 12–24px dan ritme vertikal 24px. Landing memakai container 1120px dan sepuluh bagian berurutan: pembukaan, penurunan angka, demo pratinjau, perbandingan mode, cadangan komitmen/target, band Tutup Buku, pencatatan/impor/offline, kepemilikan data, FAQ, dan CTA penutup. Setiap bagian menjawab satu pertanyaan baru dengan angka contoh yang lolos uji invariant; tidak ada bukti sosial karangan. Auth memakai `xs` dengan satu kartu terpusat vertikal. Header sticky berbagi container halaman.

Dashboard dibaca dari atas ke bawah: `Sisa aman hari ini` dan CTA utama lebih dulu di layar kecil, pemilih anggaran ringkas tepat di bawah hero (di `sm` ke atas pemilih berada di atas hero), lalu kartu pendukung. Grid 7/5 di `lg` untuk timeline dan pengeluaran. Halaman Komitmen memakai grid `upcoming/items` di kiri dan kalender di kanan (mobile: agenda), Goals memakai kartu yang melebar saat hanya satu target, dan Impor/Setelan memakai header halaman + kartu datar.

Spacing memakai basis 8px MUI: 8px di dalam tile, 12px antar kontrol terkait, 16–24px di dalam kartu, 24–32px antar kartu, 40–48px di sekitar empty state dan kartu auth. Breakpoint 0/600/900/1200/1536px; form memakai modal `sm`/`md`, konfirmasi `xs`; dialog menjaga margin 12–24px dan tidak menempel tepi.

## Elevation & Depth

Kedalaman bersifat fisik, bukan atmosferik: permukaan statis datar tanpa shadow; elevasi digambar sebagai hard offset shadow tanpa blur ke kanan bawah hanya pada elemen yang bisa ditekan, baris interaktif, penanda hari ini, hero, modal, dan menu. Tidak ada glow ambient atau blurred drop shadow. Satu-satunya shadow translusen adalah seam header 4px (`0 4px 0 rgba(0,0,0,0.05)`), yang terbaca sebagai tepi kertas.

### Shadow Vocabulary

- **xs** (`1px 1px 0 #000`): badge xs dan chip rapat.
- **sm** (`2px 2px 0 #000`): badge kecil, kartu hari ini di timeline, tombol ikon, select, alert, stiker didapat.
- **md** (`3px 3px 0 #000`): wordmark, hover permukaan kecil, tab aktif setelan.
- **lg** (`4px 4px 0 #000`): tombol, input, menu, lift default.
- **xl** (`6px 6px 0 #000`): hero angka, modal, dan hover-lift untuk tombol/baris.
- **active** (`1px 1px 0 #000`): state ditekan.
- **none**: semua kartu dan panel informasional statis.

### Named Rules

**The Zero-Blur Rule.** Shadow adalah offset, bukan difusi. Blur tetap nol dan arah tidak pernah berbalik.

**The Press-Down Rule.** Hover mengangkat ke kiri-atas dan memperbesar shadow; active menekan ke kanan-bawah dan mengecilkan. Hanya kontrol dan baris list yang bergerak. Kartu informasi statis tidak beranimasi. `prefers-reduced-motion` membuat semua gerakan selesai instan tanpa menghilangkan focus ring dan feedback warna/state.

**The Structural Shadow Rule.** Shadow menandai lapisan fisik atau affordance. Kartu informasi statis, container section, dan panel ledger tidak memakai shadow; border tipis 1.5px sudah menjadi strukturnya.

## Shapes

Bahasa bentuknya adalah persegi cetak membulat: sudut cukup lembut agar ramah (12–16px), tidak pernah sepil sampai kehilangan karakter ledger. Radius pill adalah penanda semantik untuk badge, chip, dan progress track.

### Radius Scale

- **8px** (`sm`): tombol ikon, tooltip, item menu.
- **10px**: wordmark, banner alert, kotak penjelasan dashed, tile ikon kategori.
- **12px** (`md`): tombol, input, select, stat tile, baris expense, baris komitmen.
- **14px** (`timeline`): kartu hari timeline dan kertas menu.
- **16px** (`lg`): kartu dan modal.
- **9999px** (`pill`): badge, chip, progress track.

Border membawa struktur: 2.5px ink untuk kartu, tombol, input, select; 3px untuk modal dan kartu hari ini; 1.5px untuk tombol ikon, badge kecil, dan pemisah dashed; 1.25px untuk badge xs. Di light mode garis hitam; di dark mode putih pada permukaan netral dan tetap hitam pada stiker berwarna. Border dashed 2px hanya untuk catatan penjelasan dan empty state.

### Named Rules

**The Pill Is A Badge Rule.** Radius pill menandai chip status, badge, atau progress track. Kartu, tombol, dan input tetap 12–16px.

**The Ink Outline Rule.** Setiap permukaan struktural membawa border ink. Jangan mengganti border dengan shadow, dan jangan biarkan kartu tanpa border. Ghost button dan aksi teks transparan satu-satunya kontrol tanpa border.

**The Dashed Means Secondary Rule.** Border dashed menandai penjelasan atau ketiadaan (catatan engine, list kosong). Tidak pernah membungkus kontrol utama atau kartu berisi data.

## Components

### Buttons

- **Shape:** radius 12px, border hitam 2.5px, hard shadow 4px, weight 700, transition 0.12s, padding 8px 20px.
- **Primary:** isian Signal Yellow, teks hitam. Aksi default: catat pengeluaran, simpan form, buat budget.
- **Secondary:** isian Sage Mint, teks hitam. "Anggaran Baru", "Tambah Goal", aksi konstruktif yang bukan aksi utama.
- **Danger:** isian Coral, teks hitam. Konfirmasi destruktif dan undo yang menghapus.
- **Outline:** permukaan paper/obsidian dengan border ink. Batal, navigasi, aksi netral. CTA gelap di atas hero kuning memakai isian hitam teks putih.
- **Hover/Focus:** hover naik kiri-atas 1.5px shadow 6px; active turun kanan-bawah 2px shadow 1px. Disabled mempertahankan border tetapi opacity 0.6, border `#888888`, shadow 2px. Loading menampilkan spinner hitam 20px sebelum label. Focus wajib terlihat: outline ink 3px offset 2px.
- **Ghost:** transparan, tanpa border/shadow/transform; hover menambah faint divider fill.

### Chips and Badges

- **Style:** pill dengan border hitam dan hard shadow 1–2px. Varian kuning, mint, coral, biru memakai teks hitam; abu dan permukaan default memakai ink di light mode dan paper ink di dark mode.
- **Sizes:** `xs` (border 1.25px, shadow 1px, teks 0.69rem, padding vertikal 2px) untuk kategori expense; `small` (1.5px/1.5px/0.70rem/2.5px) untuk allocation mode, status komitmen, penanda timeline; `medium` (2px/2px/0.85rem) untuk badge status utama.
- **State:** badge adalah stiker status, bukan filter. Tidak pernah mengandalkan warna saja; label selalu menyatakan makna ("Terbayar", "Dilewati", "Terlambat", "Mendatang").

### Cards and Containers

- **Corner:** radius 16px.
- **Background:** paper/obsidian default; varian warm, yellow, mint, coral, blue untuk permukaan bermakna.
- **Shadow:** tidak ada saat diam. Kartu adalah halaman ledger datar; shadow hanya untuk kontrol, baris interaktif, penanda hari ini, hero, dan modal.
- **Border:** ink 1.5px. Varian berwarna tetap border 1.5px hitam dan memaksa teks hitam.
- **Padding:** 16px mobile, 24px dari `sm`; hero dan landing boleh 32–48px.
- **Title pattern:** title 800, body/metadata di bawah. Tanpa kicker dekoratif di atas heading. Angka internal dipisahkan garis hairline atas, bukan tile bersarang; hindari kartu di dalam kartu.

### Inputs and Fields

- **Style:** radius 12px, border ink 2.5px, isian paper/obsidian, tanpa fieldset MUI. Padding 12px 16px. Field tanggal memakai kicker eksternal; field teks/select memakai label notched dengan padding atas yang cukup agar tidak terpotong.
- **Focus:** light mode border tetap ink dan muncul shadow ink 3px. Dark mode border dan shadow berubah ke Signal Yellow. Error mengganti keduanya ke merah.
- **Error/Disabled:** teks error 0.78rem, weight 700, merah. Helper 4px di bawah field. Input mata uang memakai prefix "Rp ", pemisah ribuan ".", desimal ",", integer-only secara default.
- **Selects:** border dan radius sama, shadow diam 2px, hover 3px, focus hard shadow 3px. Item menu radius 8px dengan state terpilih kuning hangat.

### Navigation

- **Header:** permukaan paper/obsidian sticky, border bawah 2.5px, seam 4px 5% hitam. Konten di container `lg` dengan padding vertikal 10–14px.
- **Wordmark:** `PAYMANESAYMANE.` sebagai stiker kuning: radius 10px, border hitam 2.5px, shadow 3px, weight 900, tracking rapat. Karena nama panjang, ukuran mengikuti `clamp(0.72rem, 1.6vw, 1.05rem)` dan tidak pernah dipotong/ellipsis; di bawah 360px wordmark boleh pindah baris di header tanpa mengubah ejaan. Tagline "Anggaran Harian Anti-Boncos" adalah caption 700 dipisah hairline 2px dan disembunyikan di bawah `md`.
- **Actions:** toggle tema adalah tombol ikon berborder shadow 2px. State signed-out menampilkan tombol outline "Masuk" + toggle; signed-in mengganti tombol dengan menu profil (Impor Mutasi, Setelan, Keluar). Navigasi utama desktop: Beranda, Komitmen, Target, Impor, Setelan; di mobile memakai bottom nav Beranda · Komitmen · Catat (tengah, mint) · Target · Setelan.
- **Mobile:** wordmark, toggle tema, dan profil tetap; tagline dan navigasi sekunder menghilang lebih dulu. Aksi utama melebar penuh di body dashboard; tidak ada FAB yang menutupi konten.

### Date Range Picker

- **Trigger:** dua field tanggal (mulai/selesai) dengan ikon kalender, label notched, border ink 2.5px, tinggi ≥44px; helper menjelaskan periode inklusif/maksimal 366 hari.
- **Surface:** popover berborder ink + hard shadow di desktop (`sm` ke atas), panel inline dalam dialog full-screen di mobile; preset rentang (30 hari, bulan ini, dll.) diletakkan di atas kalender.
- **Calendar:** grid 7 kolom, sel hari ≥44px, hari terpilih kuning, rentang di antaranya tint kuning, hari ini outline ink; navigasi keyboard penuh (PageUp/PageDown pindah bulan dengan fokus dipertahankan, Escape menutup picker dulu), status rentang diumumkan lewat `aria-live`.

### Safe-to-Spend Hero (Signature)

Hero kuning adalah jangkar produk. Kicker menyebut hari, badge status duduk di kanan atas, label `Sisa aman hari ini` memakai heading, dan nominal adalah tipe terbesar di halaman dalam JetBrains Mono tracking -0.04em. Di bawahnya, catatan engine dipisahkan garis tinta 2px (tanpa kotak dashed), lalu tiga kelompok angka berlabel dipisahkan garis atas tinta 2px; kelompok defisit menyorot angkanya dengan coral. CTA menjadi hitam teks putih dan berbalik disabled abu saat periode tidak aktif. Di layar kecil, hero muncul sebelum pemilih anggaran; header halaman tidak menumpuk chrome di atasnya. Tidak ada elemen lain di halaman yang boleh bersaing dengan skala hero.

### Timeline Day Card (Signature)

Strip horizontal kartu hari 200–240px, radius 14px. Hari diam memakai paper dengan border 1.5px tanpa shadow; hari ini memakai Signal Yellow border 2.5px shadow 2px dan badge coral "Hari ini". Hari tidak aktif menampilkan badge abu "Libur" dan copy muted. Baris label/value caption; saldo akhir dipisah garis dashed 1.5px. Strip auto-scroll ke hari ini secara instan saat mount, dan animasi smooth hanya saat berpindah hari lewat tombol panah (menghormati `prefers-reduced-motion`).

### Budget Progress (Signature)

Track pill dengan border ink 2.5px, padding dalam 2px, isian subtle canvas. Isian mint di bawah 75%, kuning di atas 75%, merah setelah pengeluaran melewati budget. Lebar beranimasi 0.4s ease standar; track satu-satunya tempat isian pill boleh membawa area warna besar. Goal progress memakai track yang sama dengan isian mint.

### Commitment Row & Goal Card

- **Commitment row:** kartu/baris dengan tanggal jatuh tempo (kicker + angka), nama, nominal mono rata kanan, badge status (biru `Mendatang`, coral `Terlambat`, mint `Terbayar`, abu `Dilewati`), aksi outline "Tandai Dibayar" / "Lewati". Baris mendatang yang dekat (≤ 3 hari) memakai border kiri kuning 4px, bukan mengubah latar.
- **Goal card:** judul, nominal target mono, sisa target, tanggal target, progress track, dan tombol "Catat Setoran". State overdue memakai badge coral "Lewat Target"; tidak ada ilustrasi atau perayaan berlebihan.
- **Kalender komitmen:** grid bulan dengan penanda titik/teks; hari ini outline ink, jadwal tagihan biru, pemasukan mint; di mobile diganti agenda daftar; tanggal dengan tagihan memakai label teks untuk screen reader.

### Import Wizard & Offline/Push States

- **Import wizard:** langkah bernomor sebagai badge pill (1 Unggah, 2 Petakan, 3 Pratinjau, 4 Commit); baris error memakai teks coral + ikon, baris duplikat badge abu "Duplikat", baris terpilih memakai latar warm paper; tombol commit disabled sampai ada baris valid terpilih.
- **Offline banner:** kartu tipis warm paper dengan border ink 2px dan shadow 2px di atas konten: "Kamu sedang offline. N catatan menunggu dikirim."; item gagal memakai badge coral + tombol "Lihat".
- **Push preferences:** checkbox/toggle berborder ink dengan label eksternal; jam tenang memakai dua input waktu; pesan izin ditolak berupa alert coral dengan instruksi konkret.
- **Empty state:** border dashed 2px, ikon SVG sederhana, satu kalimat penjelasan langkah berikutnya + satu CTA.

## Do's and Don'ts

### Do

- **Do** jaga satu kanvas datar per halaman dan biarkan kartu membawa warna.
- **Do** pakai border ink 1.5px tanpa shadow pada kartu dan panel statis; sisakan border 2.5px + hard shadow untuk kontrol, input, baris interaktif, penanda hari ini, hero, dan modal.
- **Do** pakai heading polos yang mengajukan pertanyaan nyata; jangan pakai eyebrow, nomor urut dekoratif, atau tripel kartu identik.
- **Do** angkat angka contoh yang lolos uji invariant produk dan beri label "Contoh" pada setiap sampel.
- **Do** sisihkan kuning untuk hero, CTA utama, dan wordmark.
- **Do** set nominal Rupiah yang ditindaklanjuti dalam JetBrains Mono dengan tracking negatif.
- **Do** pakai teks hitam di setiap isian kuning, mint, coral, dan biru.
- **Do** gunakan border dashed untuk penjelasan engine dan empty state.
- **Do** biarkan kontrol dan baris list terangkat/menekan; kartu statis tetap diam.
- **Do** verifikasi kontras AA di kedua mode, termasuk teks di atas accent.

### Don't

- **Don't** menambah gradient, glassmorphism, blurred shadow, glow, atau halo berwarna.
- **Don't** memberi hard shadow pada kartu, container section, atau panel statis.
- **Don't** memperkenalkan accent di luar kuning, mint, coral, biru, dan skala netral.
- **Don't** menaruh teks putih di atas kuning, mint, coral, atau biru.
- **Don't** menyampaikan status hanya lewat warna; selalu sertakan label atau bentuk.
- **Don't** menghias angka uang dengan emoji, ilustrasi, atau pola latar.
- **Don't** memakai radius pill untuk kartu, tombol, atau input.
- **Don't** membiarkan teks/kontrol di bawah WCAG AA di kedua mode.
- **Don't** menganimasikan kartu informasional atau memakai motion sebagai dekorasi.
