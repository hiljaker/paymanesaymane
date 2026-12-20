"use client";

import NextLink from "next/link";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { useMe } from "@/lib/hooks/useMe";

const sections = [
  {
    title: "Data yang disimpan",
    body: "Email, kata sandi yang disimpan sebagai hash satu arah sehingga tidak bisa dibaca siapa pun, sesi login, serta catatan keuangan yang kamu masukkan: anggaran, pengeluaran, tutup buku, dan pengaturan terkait. Kami tidak meminta nomor rekening, kredensial bank, atau data kartu pembayaran.",
  },
  {
    title: "Cara data dipakai",
    body: "Data hanya dipakai untuk menjalankan fitur PayManeSayMane: menghitung jatah aman harian, menampilkan timeline dan rapor ritme, serta memproses permintaan reset kata sandi bila email dikonfigurasi. Tidak ada iklan, pelacak pihak ketiga, atau penjualan data.",
  },
  {
    title: "Cookie dan penyimpanan browser",
    body: "Sesi login memakai cookie khusus yang tidak dapat dibaca skrip di halaman. Browser lokal menyimpan preferensi tema, draf pengeluaran, dan pengaturan tampilan lain tanpa berisi kunci login.",
  },
  {
    title: "Kontrol dan penghapusan",
    body: "Di halaman Setelan kamu dapat mengekspor data keuanganmu (anggaran, pengeluaran, tutup buku, komitmen, target, setoran, riwayat impor, dan preferensi notifikasi) sebagai cadangan JSON dan ekspor CSV per anggaran, atau menghapus akun secara permanen. Penghapusan akun mencabut sesi dan menghapus seluruh data terkait.",
  },
  {
    title: "Batas layanan",
    body: "PayManeSayMane adalah alat pencatatan dan pembagian anggaran, bukan nasihat keuangan, layanan perbankan, atau penyimpan dana. Selalu periksa kembali keputusan keuanganmu sendiri.",
  },
];

export default function PrivacyPage() {
  const { data: user } = useMe();
  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 820, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 3, md: 4 }, pb: 3 }}
    >
      <Typography variant="overline" color="text.secondary">
        KEBIJAKAN PRIVASI
      </Typography>
      <Typography component="h1" variant="h2" sx={{ mt: 0.5 }}>
        Data uangmu tetap milikmu.
      </Typography>
      <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5, maxWidth: "52ch" }}>
        Ringkasan singkat tentang data apa yang disimpan PayManeSayMane, untuk apa, dan bagaimana kamu mengendalikannya.
      </Typography>

      <Box sx={{ display: "grid", gap: 2, mt: 3 }}>
        {sections.map((section) => (
          <NeoCard key={section.title} component="section" sx={{ p: { xs: 2, sm: 2.5 } }}>
            <Typography component="h2" variant="h4">
              {section.title}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1, maxWidth: "52ch" }}>
              {section.body}
            </Typography>
          </NeoCard>
        ))}
      </Box>

      <Box sx={{ mt: 3, display: "flex", gap: 1.5, flexWrap: "wrap" }}>
        <NeoButton component={NextLink} href="/" tone="outline">
          Kembali ke Halaman Utama
        </NeoButton>
        <NeoButton component={NextLink} href={user ? "/settings" : "/auth/login"} tone="outline">
          {user ? "Kelola Data di Setelan" : "Masuk untuk Mengelola Data"}
        </NeoButton>
      </Box>
    </Box>
  );
}
