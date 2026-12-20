"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";

interface TutupBukuCardProps {
  closedToday: boolean;
  enabled: boolean;
  disabledNote?: string;
  pending: boolean;
  badgeLabel?: string;
  badgeTone?: BadgeTone;
  onCloseToday: () => void;
  onUndoToday: () => void;
}

export function TutupBukuCard({
  closedToday,
  enabled,
  disabledNote,
  pending,
  badgeLabel,
  badgeTone,
  onCloseToday,
  onUndoToday,
}: TutupBukuCardProps) {
  return (
    <NeoCard tone="warm" component="section" aria-labelledby="tutup-buku-heading" sx={{ p: 2.5, display: "flex", flexDirection: "column", gap: 1.5, height: "100%" }}>
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1 }}>
        <Typography id="tutup-buku-heading" component="h2" variant="h4">
          Tutup Buku
        </Typography>
        {badgeLabel ? (
          <NeoBadge tone={badgeTone ?? "yellow"}>{badgeLabel}</NeoBadge>
        ) : closedToday ? (
          <NeoBadge tone="mint">Hari ini tertutup</NeoBadge>
        ) : (
          <NeoBadge tone="yellow">Belum ditutup</NeoBadge>
        )}
      </Box>
      {!enabled ? (
        <Typography variant="body2" color="text.secondary">
          {disabledNote ?? "Tutup Buku tersedia saat periode anggaran sedang berjalan."}
        </Typography>
      ) : closedToday ? (
        <>
          <Typography variant="body2" color="text.secondary">
            Buku hari ini tertutup. Kamu tetap bisa membukanya lagi kalau ada yang perlu dikoreksi.
          </Typography>
          <Box sx={{ mt: "auto" }}>
            <NeoButton tone="outline" onClick={onUndoToday} disabled={pending}>
              {pending ? "Membuka..." : "Buka lagi"}
            </NeoButton>
          </Box>
        </>
      ) : (
        <>
          <Typography variant="body2" color="text.secondary">
            Satu tap untuk menyatakan hari ini sudah ditinjau. Tidak perlu ada pengeluaran; hari tanpa pengeluaran
            tetap dihitung.
          </Typography>
          <Box sx={{ mt: "auto" }}>
            <NeoButton tone="secondary" onClick={onCloseToday} disabled={pending}>
              {pending ? "Menutup..." : "Tutup Buku"}
            </NeoButton>
          </Box>
        </>
      )}
    </NeoCard>
  );
}
