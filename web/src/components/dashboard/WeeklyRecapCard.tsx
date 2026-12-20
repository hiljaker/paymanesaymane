"use client";

import { useState } from "react";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import type { Progress } from "@/types/api";
import { formatCompactDate, badgeLabel } from "@/lib/utils/format";

interface WeeklyRecapCardProps {
  progress: Progress;
}

function dismissKey(weekStart: string): string {
  return `pmsm_recap_dismissed:${weekStart}`;
}

export function WeeklyRecapCard({ progress }: WeeklyRecapCardProps) {
  const { week } = progress;
  const [dismissedWeek, setDismissedWeek] = useState<string | null>(() => {
    if (typeof window === "undefined") {
      return null;
    }
    return window.sessionStorage.getItem(dismissKey(week.startDate)) === "1" ? week.startDate : null;
  });
  const [expanded, setExpanded] = useState(false);
  const dismissed = dismissedWeek === week.startDate;

  if (!week.applicable || dismissed) {
    return null;
  }

  const lastClosure = progress.lastClosureDate ? formatCompactDate(progress.lastClosureDate) : "belum ada";

  return (
    <NeoCard tone="paper" component="section" aria-labelledby="recap-heading" sx={{ p: 2.5 }}>
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
        <Typography id="recap-heading" component="h2" variant="h4">
          Rapor mingguan
        </Typography>
        <Box sx={{ display: "flex", gap: 1 }}>
          <NeoButton
            tone="ghost"
            size="small"
            aria-expanded={expanded}
            onClick={() => setExpanded((value) => !value)}
          >
            {expanded ? "Tutup rincian" : "Lihat rincian"}
          </NeoButton>
          <NeoButton
            tone="ghost"
            size="small"
            onClick={() => {
              window.sessionStorage.setItem(dismissKey(week.startDate), "1");
              setDismissedWeek(week.startDate);
            }}
          >
            Nanti
          </NeoButton>
        </Box>
      </Box>
      <Box component="ul" sx={{ m: 0, mt: 1.25, pl: 2.5, display: "grid", gap: 0.5 }}>
        <Typography component="li" variant="body2">
          Minggu {formatCompactDate(week.startDate)}–{formatCompactDate(week.endDate)}: {week.closedCount} dari{" "}
          {week.targetDays} hari ditinjau.
        </Typography>
        <Typography component="li" variant="body2">
          Streak mingguan saat ini {progress.currentWeeklyStreak} minggu; terpanjang {progress.longestWeeklyStreak}{" "}
          minggu.
        </Typography>
        <Typography component="li" variant="body2">
          Total {progress.totalClosedDays} hari ditinjau, {progress.totalNoSpendDays} di antaranya tanpa pengeluaran.
          Tutup buku terakhir: {lastClosure}.
        </Typography>
      </Box>
      {expanded ? (
        <Box
          sx={{
            mt: 1.5,
            p: 1.5,
            border: "2px dashed",
            borderColor: "text.primary",
            borderRadius: "12px",
            display: "flex",
            flexWrap: "wrap",
            gap: 1,
          }}
        >
          {progress.badges.map((badge) => (
            <Typography
              key={badge.code}
              variant="body2"
              color={badge.earned ? "text.primary" : "text.secondary"}
              sx={{ fontWeight: badge.earned ? 700 : 400 }}
            >
              {badge.earned ? "★" : "☆"} {badgeLabel(badge.code)} ({badge.earned ? "didapat" : "belum"})
            </Typography>
          ))}
        </Box>
      ) : null}
    </NeoCard>
  );
}
