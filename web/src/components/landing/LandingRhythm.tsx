"use client";

import NextLink from "next/link";

import Box from "@mui/material/Box";
import Link from "@mui/material/Link";
import Typography from "@mui/material/Typography";

import { LandingCta } from "@/components/landing/LandingCta";
import { BADGE_LABELS } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const sectionContainerSx = {
  maxWidth: 1120,
  mx: "auto",
  px: { xs: 2, sm: 3 },
  pt: { xs: 6, md: 9 },
} as const;

const stickerTones = [
  tokens.colors.mint.light,
  tokens.colors.yellow.light,
  tokens.colors.blue.light,
  tokens.colors.coral.light,
  tokens.colors.gray.light,
];
const stickers = Object.values(BADGE_LABELS);

const captureRows = [
  {
    label: "Catat Pengeluaran",
    body: "Isi nominal, kategori, dan catatan. Dampaknya ke sisa aman hari ini dan jatah besok langsung terlihat setelah disimpan.",
  },
  {
    label: "Impor Mutasi",
    body: "Unggah CSV atau XLSX sampai 5 MB atau 5.000 baris, petakan kolom, periksa pratinjau, lalu catat baris yang valid menjadi pengeluaran. Duplikat ditandai, impor bisa dibatalkan, dan PDF tidak didukung.",
  },
  {
    label: "Offline",
    body: "PayManeSayMane bisa dipasang sebagai aplikasi. Pengeluaran yang dicatat saat sinyal hilang masuk antrean di perangkat dan dikirim ulang begitu online tanpa tercatat dua kali.",
  },
] as const;

const dataRows = [
  {
    label: "Ekspor cadangan JSON",
    body: "Berisi anggaran, pengeluaran, tutup buku, komitmen, target, setoran, dan riwayat impor.",
  },
  { label: "Ekspor CSV per anggaran", body: "Tanggal, kategori, nominal, dan catatan." },
  { label: "Hapus akun permanen", body: "Sesi dicabut dan seluruh data terkait ikut dihapus." },
  {
    label: "Penggunaan data",
    body: "Data hanya dipakai untuk menjalankan fitur PayManeSayMane, tanpa iklan, pelacak pihak ketiga, atau penjualan data.",
  },
] as const;

const faqItems = [
  {
    question: "Apa beda Bawa sisa dan Bagi ulang?",
    answer:
      "Bawa sisa membawa jatah yang tidak terpakai ke hari aktif berikutnya. Bagi ulang membagi sisa anggaran ke semua hari aktif yang tersisa. Mode bisa diubah selama periode masih terbuka.",
  },
  {
    question: "Apa yang terjadi kalau pengeluaran melebihi jatah?",
    answer:
      "Pengeluaran tetap tercatat. Sisa aman hari itu berhenti di Rp 0, defisitnya dibawa ke hari aktif berikutnya, dan status anggaran berubah menjadi Defisit.",
  },
  {
    question: "Apakah menandai tagihan dibayar dihitung dua kali?",
    answer:
      "Tidak. Menandai tagihan dibayar melepas cadangannya dan mencatat satu pengeluaran sekaligus. Jumlah yang memengaruhi anggaran tetap sama.",
  },
  {
    question: "Bisakah dipakai tanpa internet?",
    answer:
      "Bisa. PayManeSayMane adalah aplikasi web yang bisa dipasang ke layar utama. Pengeluaran yang dicatat saat offline masuk antrean dan dikirim saat koneksi kembali.",
  },
  {
    question: "Apakah PayManeSayMane terhubung ke rekening bank?",
    answer:
      "Tidak. Kamu mencatat pengeluaran sendiri atau mengimpor mutasi CSV/XLSX. Kami tidak meminta nomor rekening, kredensial bank, atau data kartu pembayaran.",
  },
  {
    question: "Berapa lama satu periode anggaran?",
    answer:
      "Minimal satu hari aktif dan maksimal 366 hari. Pengeluaran di luar periode ditolak, dan periode yang sudah ditutup menjadi baca saja.",
  },
] as const;

export function LandingRhythm() {
  return (
    <>
      <Box
        component="section"
        aria-labelledby="landing-rhythm-heading"
        sx={{
          backgroundColor: "#000000",
          color: "#FFFDF7",
          mt: { xs: 7, md: 11 },
          py: { xs: 6, md: 10 },
          borderTop: "1.5px solid rgba(255, 253, 247, 0.25)",
          borderBottom: "1.5px solid rgba(255, 253, 247, 0.25)",
        }}
      >
        <Box
          sx={{
            maxWidth: 1120,
            mx: "auto",
            px: { xs: 2, sm: 3 },
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 1.05fr) minmax(0, 0.95fr)" },
            gap: { xs: 3.5, md: 6 },
            alignItems: "center",
          }}
        >
          <Typography
            id="landing-rhythm-heading"
            component="h2"
            sx={{
              fontWeight: 800,
              fontSize: { xs: "clamp(3rem, 14vw, 4.5rem)", md: "clamp(4.5rem, 9vw, 6.5rem)" },
              lineHeight: 0.95,
              letterSpacing: "-0.04em",
              color: "#FFFDF7",
            }}
          >
            Tutup Buku.
          </Typography>
          <Box>
            <Typography sx={{ fontSize: { xs: "1rem", md: "1.1rem" }, lineHeight: 1.55, color: "#FFFDF7", maxWidth: 500 }}>
              Satu ketuk untuk menyatakan hari ini sudah ditinjau, termasuk hari tanpa pengeluaran. Setiap minggu ada
              rapor singkat, dan stiker menandai kebiasaan meninjau yang sudah kamu jalani.
            </Typography>
            <Box
              component="ul"
              aria-label="Contoh stiker tinjauan"
              sx={{ listStyle: "none", m: 0, p: 0, display: "flex", gap: 1, flexWrap: "wrap", mt: 2.5 }}
            >
              {stickers.map((label, index) => (
                <Box
                  component="li"
                  key={label}
                  sx={{
                    px: 1.25,
                    py: 0.5,
                    borderRadius: "9999px",
                    border: "1.5px solid #000000",
                    backgroundColor: stickerTones[index % stickerTones.length],
                    color: ON_COLOR_INK,
                    fontSize: "0.8rem",
                    fontWeight: 800,
                    lineHeight: 1.5,
                  }}
                >
                  {label}
                </Box>
              ))}
            </Box>
          </Box>
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-capture-heading" sx={sectionContainerSx}>
        <Box sx={{ maxWidth: 720 }}>
          <Typography id="landing-capture-heading" component="h2" variant="h2">
            Catat cepat, impor mutasi, tetap jalan offline.
          </Typography>
        </Box>
        <Box
          component="dl"
          sx={{ m: 0, mt: 3, border: "1.5px solid", borderColor: "text.primary", borderRadius: "16px", backgroundColor: "background.paper", p: { xs: 2, sm: 2.5 } }}
        >
          {captureRows.map((row, index) => (
            <Box
              key={row.label}
              sx={{
                display: "grid",
                gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "minmax(180px, 0.55fr) minmax(0, 1.45fr)" },
                gap: { xs: 0.75, sm: 3 },
                py: { xs: 1.5, sm: 1.75 },
                borderTop: index === 0 ? "none" : "1.5px solid",
                borderColor: "divider",
              }}
            >
              <Typography component="dt" sx={{ fontWeight: 800, fontSize: "0.98rem" }}>
                {row.label}
              </Typography>
              <Typography component="dd" variant="body2" color="text.secondary" sx={{ m: 0, maxWidth: "65ch" }}>
                {row.body}
              </Typography>
            </Box>
          ))}
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-data-heading" sx={sectionContainerSx}>
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 0.85fr) minmax(0, 1.15fr)" },
            gap: { xs: 3, md: 6 },
            alignItems: "start",
          }}
        >
          <Box>
            <Typography id="landing-data-heading" component="h2" variant="h2">
              Data uangmu tetap milikmu.
            </Typography>
            <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5, maxWidth: 440 }}>
              Kamu bisa membawa datamu kapan saja atau menghapusnya permanen.
            </Typography>
            <Link
              component={NextLink}
              href="/privacy"
              underline="always"
              sx={{ mt: 1.5, display: "inline-flex", alignItems: "center", minHeight: 44, fontWeight: 700, color: "text.primary" }}
            >
              Baca Kebijakan Privasi
            </Link>
          </Box>
          <Box
            sx={{
              border: "1.5px solid",
              borderColor: "text.primary",
              borderRadius: "16px",
              backgroundColor: "background.paper",
              p: { xs: 2, sm: 2.5 },
            }}
          >
            <Box component="dl" sx={{ m: 0 }}>
              {dataRows.map((row, index) => (
                <Box
                  key={row.label}
                  sx={{
                    display: "grid",
                    gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "minmax(170px, 0.6fr) minmax(0, 1.4fr)" },
                    gap: { xs: 0.5, sm: 2.5 },
                    py: { xs: 1.25, sm: 1.5 },
                    borderTop: index === 0 ? "none" : "1.5px solid",
                    borderColor: "divider",
                  }}
                >
                  <Typography component="dt" sx={{ fontWeight: 800, fontSize: "0.88rem" }}>
                    {row.label}
                  </Typography>
                  <Typography component="dd" variant="body2" color="text.secondary" sx={{ m: 0, maxWidth: "60ch" }}>
                    {row.body}
                  </Typography>
                </Box>
              ))}
            </Box>
          </Box>
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-faq-heading" sx={sectionContainerSx}>
        <Box sx={{ maxWidth: 820 }}>
          <Typography id="landing-faq-heading" component="h2" variant="h2">
            Pertanyaan yang sering muncul.
          </Typography>
          <Box sx={{ mt: 2.5, borderBottom: "1.5px solid", borderColor: "divider" }}>
            {faqItems.map((item) => (
              <Box
                component="details"
                key={item.question}
                sx={{
                  borderTop: "1.5px solid",
                  borderColor: "divider",
                  "&[open] summary": { pb: 0.5 },
                }}
              >
                <Box
                  component="summary"
                  sx={{
                    cursor: "pointer",
                    minHeight: 48,
                    display: "flex",
                    alignItems: "center",
                    py: 1.25,
                    fontWeight: 700,
                    fontSize: "0.95rem",
                    color: "text.primary",
                    "&:focus-visible": { outline: "3px solid", outlineColor: "text.primary", outlineOffset: "2px" },
                  }}
                >
                  {item.question}
                </Box>
                <Typography variant="body2" color="text.secondary" sx={{ pb: 2, maxWidth: "65ch" }}>
                  {item.answer}
                </Typography>
              </Box>
            ))}
          </Box>
        </Box>
      </Box>

      <Box
        component="section"
        aria-labelledby="landing-cta-heading"
        sx={{ ...sectionContainerSx, pb: { xs: 6, md: 9 } }}
      >
        <Box
          sx={{
            border: "1.5px solid",
            borderColor: "text.primary",
            borderRadius: "16px",
            backgroundColor: "background.paper",
            p: { xs: 2.5, sm: 4 },
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "minmax(0, 1fr) auto" },
            gap: 2.5,
            alignItems: "center",
          }}
        >
          <Box>
            <Typography id="landing-cta-heading" component="h2" variant="h2" sx={{ fontSize: { xs: "1.6rem", sm: "2rem" } }}>
              Mulai dari satu anggaran.
            </Typography>
            <Typography variant="body1" color="text.secondary" sx={{ mt: 1, maxWidth: 560 }}>
              Tentukan total uang, periode, dan hari aktif. Sisa aman pertamamu muncul setelah anggaran dibuat.
            </Typography>
          </Box>
          <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap" }}>
            <LandingCta showSecondary={false} />
          </Box>
        </Box>
      </Box>
    </>
  );
}
