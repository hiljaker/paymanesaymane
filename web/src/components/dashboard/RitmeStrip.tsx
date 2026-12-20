"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import type { DayState, Week } from "@/types/api";
import { formatShortDate } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

interface RitmeStripProps {
  week: Week;
  referenceDate: string;
  completed?: boolean;
}

interface DayVisual {
  label: string;
  shortLabel: string;
  background: string;
  color: string;
}

function dayState(day: DayState, referenceDate: string, isDark: boolean, ink: string): DayVisual {
  const isToday = day.date === referenceDate;
  if (day.closed) {
    return {
      label: "ditutup",
      shortLabel: "Tutup",
      background: isDark ? tokens.colors.mint.dark : tokens.colors.mint.light,
      color: ON_COLOR_INK,
    };
  }
  if (!day.isEligible) {
    return { label: "libur", shortLabel: "Libur", background: "transparent", color: "text.secondary" };
  }
  if (day.date > referenceDate) {
    return { label: "akan datang", shortLabel: "Nanti", background: "transparent", color: "text.secondary" };
  }
  if (day.hasExpense) {
    return {
      label: isToday ? "hari ini ada pengeluaran" : "ada pengeluaran",
      shortLabel: "Ada",
      background: isDark ? tokens.colors.yellow.dark : tokens.colors.yellow.light,
      color: ON_COLOR_INK,
    };
  }
  if (day.date < referenceDate) {
    return {
      label: "terlewat",
      shortLabel: "Lewat",
      background: isDark ? tokens.colors.gray.dark : tokens.colors.gray.light,
      color: ink,
    };
  }
  return {
    label: isToday ? "hari ini" : "belum ditinjau",
    shortLabel: isToday ? "Hari" : "Belum",
    background: "transparent",
    color: "text.secondary",
  };
}

export function RitmeStrip({ week, referenceDate, completed = false }: RitmeStripProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const ink = isDark ? theme.palette.text.primary : ON_COLOR_INK;
  if (!week.applicable) {
    return (
      <Box
        sx={{
          border: "2px dashed",
          borderColor: "text.primary",
          borderRadius: "16px",
          p: 2.5,
          height: "100%",
          display: "flex",
          alignItems: "center",
        }}
      >
        <Typography variant="body2" color="text.secondary">
          Belum ada minggu aktif untuk dinilai. Buat anggaran yang mencakup minggu ini untuk mulai menjaga ritme.
        </Typography>
      </Box>
    );
  }

  const remaining = Math.max(0, week.targetDays - week.closedCount);

  return (
    <Box
      component="section"
      aria-labelledby="ritme-heading"
      sx={{
        border: "2.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        boxShadow: tokens.shadows.lg,
        backgroundColor: "background.paper",
        p: { xs: 1.5, sm: 2.5 },
        height: "100%",
        display: "flex",
        flexDirection: "column",
        gap: 1.5,
      }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "baseline", flexWrap: "wrap" }}>
        <Typography id="ritme-heading" component="h2" variant="h4">
          Ritme minggu ini
        </Typography>
        <Typography
          variant="body2"
          sx={{ fontFamily: tokens.fonts.mono, fontWeight: 700, color: "text.primary", fontVariantNumeric: "tabular-nums" }}
        >
          {week.closedCount}/{week.targetDays} hari
        </Typography>
      </Box>

      <Box
        component="ol"
        aria-label="Tujuh hari minggu ini"
        sx={{
          listStyle: "none",
          m: 0,
          p: 0,
          display: "grid",
          gridTemplateColumns: "repeat(7, minmax(0, 1fr))",
          gap: { xs: 0.25, sm: 0.75 },
        }}
      >
        {week.days.map((day) => {
          const state = dayState(day, referenceDate, isDark, ink);
          const isToday = day.date === referenceDate;
          const isTransparent = state.background === "transparent";
          return (
            <Box
              component="li"
              key={day.date}
              aria-label={`${formatShortDate(day.date)}: ${state.label}`}
              title={state.label}
              className={!day.isEligible ? "hatch" : undefined}
              sx={{
                border: isToday ? "2.5px solid" : "2px solid",
                borderColor: "text.primary",
                borderRadius: "10px",
                backgroundColor: isTransparent ? "transparent" : state.background,
                color: isTransparent ? "text.primary" : state.color,
                boxShadow: isToday ? tokens.shadows.sm : "none",
                minHeight: 64,
                px: { xs: 0, sm: 0.5 },
                py: 0.5,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                justifyContent: "center",
                gap: 0.2,
                textAlign: "center",
              }}
            >
              <Typography component="span" sx={{ fontSize: { xs: "0.69rem", sm: "0.72rem" }, fontWeight: 800, lineHeight: 1.15 }}>
                {formatShortDate(day.date).split(",")[0]}
              </Typography>
              <Typography
                component="span"
                sx={{ fontFamily: tokens.fonts.mono, fontSize: { xs: "0.69rem", sm: "0.72rem" }, fontWeight: 700, lineHeight: 1.15, fontVariantNumeric: "tabular-nums" }}
              >
                {day.date.slice(8)}
              </Typography>
              <Typography
                component="span"
                sx={{ fontSize: { xs: "0.69rem", sm: "0.72rem" }, fontWeight: 800, lineHeight: 1.15, whiteSpace: "nowrap" }}
              >
                {state.shortLabel}
              </Typography>
            </Box>
          );
        })}
      </Box>

      <Typography variant="body2" color="text.secondary">
        {completed
          ? week.achieved
            ? "Periode ditutup dengan target tinjauan tercapai."
            : `Periode ditutup dengan ${week.closedCount}/${week.targetDays} hari ditinjau.`
          : week.achieved
            ? "Minggu ini rapi. Target tinjauan tercapai."
            : `${remaining} hari lagi untuk mencapai target minggu rapi.`}
      </Typography>
      <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: "auto" }}>
        Tutup = sudah ditinjau · Ada = ada pengeluaran · Lewat = terlewat · Libur = bukan hari aktif · Hari = hari ini · Nanti = akan datang
      </Typography>
    </Box>
  );
}
