"use client";

import { useState } from "react";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import type { Progress } from "@/types/api";
import { formatCompactDate } from "@/lib/utils/format";

interface WeeklyRecapCardProps {
  progress: Progress;
}

export function WeeklyRecapCard({ progress }: WeeklyRecapCardProps) {
  const { week } = progress;
  const [collapsed, setCollapsed] = useState(false);

  if (!week.applicable) {
    return null;
  }

  const lastClosure = progress.lastClosureDate ? formatCompactDate(progress.lastClosureDate) : "belum ada";
  const hasReviewHistory = progress.totalClosedDays > 0;

  return (
    <NeoCard tone="paper" component="section" aria-labelledby="recap-heading" sx={{ p: 2.5 }}>
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
        <Typography id="recap-heading" component="h2" variant="h4">
          Rapor mingguan
        </Typography>
        <NeoButton
          tone="ghost"
          size="small"
          aria-expanded={!collapsed}
          aria-controls="recap-body"
          onClick={() => setCollapsed((value) => !value)}
        >
          {collapsed ? "Tampilkan" : "Sembunyikan"}
        </NeoButton>
      </Box>
      {!collapsed ? (
        <Box
          id="recap-body"
          component="ul"
          sx={{ m: 0, mt: 1.25, pl: 2.5, display: "grid", gap: 0.5 }}
        >
          <Typography component="li" variant="body2">
            Minggu {formatCompactDate(week.startDate)}–{formatCompactDate(week.endDate)}: {week.closedCount} dari{" "}
            {week.targetDays} hari ditinjau.
          </Typography>
          {progress.currentWeeklyStreak > 0 ? (
            <Typography component="li" variant="body2">
              Rentetan mingguan saat ini {progress.currentWeeklyStreak} minggu; terpanjang{" "}
              {progress.longestWeeklyStreak} minggu.
            </Typography>
          ) : progress.longestWeeklyStreak > 0 ? (
            <Typography component="li" variant="body2">
              Rentetan terpanjang {progress.longestWeeklyStreak} minggu.
            </Typography>
          ) : null}
          {hasReviewHistory ? (
            <Typography component="li" variant="body2">
              Total {progress.totalClosedDays} hari ditinjau, {progress.totalNoSpendDays} di antaranya tanpa
              pengeluaran. Tutup buku terakhir: {lastClosure}.
            </Typography>
          ) : (
            <Typography component="li" variant="body2">
              Belum ada hari ditinjau. Tutup Buku pertama akan tercatat di sini.
            </Typography>
          )}
        </Box>
      ) : null}
    </NeoCard>
  );
}
