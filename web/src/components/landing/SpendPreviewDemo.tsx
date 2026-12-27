"use client";

import { useId, useState } from "react";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import {
  formatRupiah,
  landingScenario,
  type LandingSpendPreset,
} from "@/lib/landing/sampleScenario";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const { today, previewPresets } = landingScenario;

function deltaText(before: number, after: number): string {
  const drop = before - after;
  if (drop > 0) {
    return `Turun ${formatRupiah(drop)}`;
  }
  if (drop < 0) {
    return `Naik ${formatRupiah(Math.abs(drop))}`;
  }
  return "Tidak berubah";
}

export function SpendPreviewDemo() {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const [selected, setSelected] = useState<LandingSpendPreset>(previewPresets[1] ?? previewPresets[0]);
  const resultId = useId();
  const coral = isDark ? tokens.colors.coral.dark : tokens.colors.coral.light;

  return (
    <Box
      sx={{
        border: "1.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        backgroundColor: "background.paper",
        p: { xs: 2, sm: 3 },
      }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 1.5, flexWrap: "wrap" }}>
        <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.8rem", color: "text.secondary" }}>
          Contoh perhitungan · Bawa sisa · {today.dayLabel}
        </Typography>
        <Typography component="p" color="text.secondary" sx={{ fontSize: "0.78rem", fontWeight: 600 }}>
          Data contoh, bukan anggaranmu.
        </Typography>
      </Box>

      <Box
        role="group"
        aria-label="Pilih nominal contoh"
        sx={{ display: "flex", gap: 1, flexWrap: "wrap", mt: 1.75 }}
      >
        {previewPresets.map((preset) => {
          const isSelected = preset.amount === selected.amount;
          return (
            <NeoButton
              key={preset.amount}
              size="small"
              tone={isSelected ? "primary" : "outline"}
              aria-pressed={isSelected}
              onClick={() => setSelected(preset)}
            >
              {formatRupiah(preset.amount)}
            </NeoButton>
          );
        })}
      </Box>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
        Nominal {formatRupiah(previewPresets[previewPresets.length - 1]?.amount ?? 0)} sengaja melewati jatah hari ini
        untuk melihat apa yang terjadi saat boncos.
      </Typography>

      <Box
        id={resultId}
        aria-live="polite"
        aria-atomic="true"
        sx={{
          mt: 2.5,
          pt: 2.5,
          borderTop: "1.5px solid",
          borderColor: "divider",
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(2, minmax(0, 1fr))" },
          gap: 2.5,
        }}
      >
        <Box>
          <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.9rem" }}>
            Sisa aman hari ini
          </Typography>
          <Typography component="p" variant="body2" color="text.secondary">
            Sebelumnya {formatRupiah(today.safeToSpend)}
          </Typography>
          <Typography
            component="p"
            sx={{
              fontFamily: tokens.fonts.mono,
              fontWeight: 700,
              fontSize: { xs: "clamp(1.7rem, 6vw, 2.1rem)", sm: "clamp(1.9rem, 3.4vw, 2.5rem)" },
              letterSpacing: "-0.03em",
              lineHeight: 1.1,
              mt: 0.5,
              fontVariantNumeric: "tabular-nums",
            }}
          >
            {formatRupiah(selected.safeTodayAfter)}
          </Typography>
          <Typography component="p" sx={{ mt: 0.75, fontSize: "0.85rem", fontWeight: 700, color: "text.secondary" }}>
            {deltaText(today.safeToSpend, selected.safeTodayAfter)}
          </Typography>
        </Box>

        <Box>
          <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.9rem" }}>
            Jatah besok
          </Typography>
          <Typography component="p" variant="body2" color="text.secondary">
            Sebelumnya {formatRupiah(today.tomorrowAllocation)}
          </Typography>
          <Typography
            component="p"
            sx={{
              fontFamily: tokens.fonts.mono,
              fontWeight: 700,
              fontSize: { xs: "clamp(1.7rem, 6vw, 2.1rem)", sm: "clamp(1.9rem, 3.4vw, 2.5rem)" },
              letterSpacing: "-0.03em",
              lineHeight: 1.1,
              mt: 0.5,
              fontVariantNumeric: "tabular-nums",
            }}
          >
            {formatRupiah(selected.tomorrowAllocationAfter)}
          </Typography>
          <Typography component="p" sx={{ mt: 0.75, fontSize: "0.85rem", fontWeight: 700, color: "text.secondary" }}>
            {deltaText(today.tomorrowAllocation, selected.tomorrowAllocationAfter)}
          </Typography>
        </Box>
      </Box>

      {selected.deficit > 0 ? (
        <Box
          sx={{
            mt: 2,
            backgroundColor: coral,
            color: ON_COLOR_INK,
            border: "1.5px solid #000000",
            borderRadius: "12px",
            px: 1.5,
            py: 1.25,
            fontWeight: 700,
            fontSize: "0.85rem",
            lineHeight: 1.5,
          }}
        >
          Pengeluaran ini melewati jatah hari ini. Sisa aman berhenti di Rp 0 dan defisit{" "}
          {formatRupiah(selected.deficit)} dibawa ke hari berikutnya.
        </Box>
      ) : null}
      <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
        Sisa anggaran setelah dicatat: {formatRupiah(selected.remainingBudgetAfter)}.
      </Typography>
    </Box>
  );
}
