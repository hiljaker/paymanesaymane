"use client";

import ExpandMoreOutlinedIcon from "@mui/icons-material/ExpandMoreOutlined";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoModal } from "@/components/common/NeoModal";

interface RulebookModalProps {
  open: boolean;
  onClose: () => void;
}

const sections = [
  {
    question: "Kenapa sisa aman hari ini berubah?",
    answer:
      "Angka dihitung dari sisa anggaran setelah komitmen dan setoran target. Setiap pengeluaran, pembayaran tagihan, atau perubahan anggaran menghitung ulang angka hari ini dan hari aktif berikutnya.",
  },
  {
    question: "Pintasan keyboard",
    answer:
      "N membuka Catat Pengeluaran. Ctrl/⌘ + Enter menyimpan form yang terbuka. Esc menutup dialog dan picker kalender; pada form yang sudah diedit, Esc dan klik di luar tidak menutup, sedangkan tombol X atau Batal akan meminta konfirmasi sebelum membuang perubahan. Kalender bisa dioperasikan dengan panah, PageUp/PageDown, Home/End, Enter, dan Spasi.",
  },
  {
    question: "Apa itu jatah dasar dan sisa dibawa?",
    answer:
      "Jatah dasar adalah bagian rata-rata dari total anggaran untuk hari aktif. Sisa dibawa adalah jatah hari sebelumnya yang belum terpakai dan ditambahkan ke hari ini. Keduanya dijumlahkan menjadi jatah hari ini.",
  },
  {
    question: "Apa beda Bawa sisa dan Bagi ulang?",
    answer:
      "Bawa sisa membawa jatah yang tidak dipakai ke hari aktif berikutnya. Bagi ulang membagi sisa anggaran ke semua hari aktif yang tersisa. Mode bisa diubah selama periode masih terbuka.",
  },
  {
    question: "Kenapa sisa anggaran bisa defisit?",
    answer:
      "Pengeluaran boleh melebihi jatah hari ini. Defisit muncul di sisa anggaran, tetapi angka sisa aman hari ini tidak pernah negatif.",
  },
  {
    question: "Dari mana angka-angka ini berasal?",
    answer:
      "Semua angka dihitung ulang dari catatan yang sama: anggaran, pengeluaran, tutup buku, komitmen, dan setoran target. Tidak ada angka yang disimpan terpisah dari catatan itu.",
  },
  {
    question: "Bagaimana komitmen dan target memengaruhi angka?",
    answer:
      "Komitmen mendatang mengurangi dana yang bisa dibagi sebelum jatah harian dihitung, sehingga muncul sebagai cadangan. Menandai komitmen dibayar mencatat pengeluaran pada tanggalnya lalu menghitung ulang; melewatinya melepas cadangan. Setoran per periode pada target yang tertaut anggaran juga dicadangkan dari dana belanja.",
  },
];

export function RulebookModal({ open, onClose }: RulebookModalProps) {
  return (
    <NeoModal
      open={open}
      title="Cara Hitung"
      onClose={onClose}
      maxWidth="md"
      fullScreenOnMobile
      contentRegionLabel="Isi Cara Hitung"
      actions={
        <NeoButton onClick={onClose} tone="primary">
          Mengerti
        </NeoButton>
      }
    >
      <Box sx={{ display: "grid", gap: 1.25 }}>
        {sections.map((section, index) => (
          <Box
            component="details"
            key={section.question}
            open={index === 0 ? true : undefined}
            sx={{
              border: "2px dashed",
              borderColor: "text.primary",
              borderRadius: "12px",
              "&[open]": { backgroundColor: "background.default" },
              "&[open] .rulebook-chevron": { transform: "rotate(180deg)" },
            }}
          >
            <Typography
              component="summary"
              variant="h4"
              sx={{
                cursor: "pointer",
                p: 1.5,
                minHeight: 44,
                display: "flex",
                alignItems: "center",
                gap: 1,
                fontSize: "1rem",
              }}
            >
              <Box component="span" sx={{ color: "text.secondary", fontFamily: '"JetBrains Mono", monospace' }}>
                {index + 1}.
              </Box>
              {section.question}
              <Box
                component="span"
                className="rulebook-chevron"
                aria-hidden="true"
                sx={{ ml: "auto", display: "inline-flex", transition: "transform 120ms ease" }}
              >
                <ExpandMoreOutlinedIcon fontSize="small" />
              </Box>
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, pb: 1.5 }}>
              {section.answer}
            </Typography>
          </Box>
        ))}
      </Box>
    </NeoModal>
  );
}
