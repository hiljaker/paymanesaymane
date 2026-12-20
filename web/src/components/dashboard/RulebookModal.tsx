"use client";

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
    title: "Periode dan hari aktif",
    body: "Periode anggaran inklusif dari tanggal mulai sampai tanggal selesai (maksimal 366 hari) dan harus punya minimal satu hari aktif. Hari aktif bisa Setiap hari, Senin–Jumat, Sabtu–Minggu, atau hari pilihan.",
  },
  {
    title: "Bawa sisa (Carry Forward)",
    body: "Total anggaran dibagi ke hari aktif. Sisa jatah hari sebelumnya dibawa ke hari aktif berikutnya, dan sisa pembulatan diberikan ke hari aktif paling awal. Jumlah jatah dasar seluruh hari aktif sama persis dengan anggaran.",
  },
  {
    title: "Bagi ulang (Rebalance)",
    body: "Setiap hari aktif mendapat jatah sebesar sisa anggaran dibagi jumlah hari aktif yang tersisa (dibulatkan ke atas). Jatah harian adalah snapshot; jatah yang tidak dipakai tidak direservasi.",
  },
  {
    title: "Defisit dan pengeluaran",
    body: "Pengeluaran boleh melebihi jatah hari ini; itu valid dan tercatat sebagai defisit yang memengaruhi hari berikutnya. Angka aman dibelanjakan hari ini tidak pernah negatif; sisa anggaran boleh negatif.",
  },
  {
    title: "Fakta vs turunan",
    body: "Database hanya menyimpan fakta: anggaran, pengeluaran, tutup buku, komitmen, dan setoran target. Jatah harian, angka aman, defisit, timeline, dan status selalu dihitung ulang oleh mesin anggaran deterministik.",
  },
  {
    title: "Pintasan keyboard",
    body: "N membuka form Catat Pengeluaran dari dashboard. Ctrl/⌘ + Enter menyimpan form yang sedang terbuka. Esc menutup dialog. Semua tombol dan kalender juga dapat dioperasikan dengan Tab, panah, Home/End, PageUp/PageDown, dan Enter/Space.",
  },
];

export function RulebookModal({ open, onClose }: RulebookModalProps) {
  return (
    <NeoModal
      open={open}
      title="Aturan Engine"
      onClose={onClose}
      maxWidth="md"
      actions={
        <NeoButton onClick={onClose} tone="primary">
          Mengerti
        </NeoButton>
      }
    >
      <Box sx={{ display: "grid", gap: 2 }}>
        {sections.map((section) => (
          <Box
            key={section.title}
            sx={{
              border: "2px dashed",
              borderColor: "text.primary",
              borderRadius: "12px",
              p: 1.5,
            }}
          >
            <Typography variant="h4" component="h3">
              {section.title}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
              {section.body}
            </Typography>
          </Box>
        ))}
      </Box>
    </NeoModal>
  );
}
