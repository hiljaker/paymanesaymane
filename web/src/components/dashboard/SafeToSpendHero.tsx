"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import type { BudgetState } from "@/types/api";
import { formatIDR, formatLongDate, STATUS_LABELS } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

interface SafeToSpendHeroProps {
  state: BudgetState;
  canMutate: boolean;
  onRecordExpense: () => void;
  onPreview?: () => void;
}

const statusTone: Record<BudgetState["status"], BadgeTone> = {
  ACTIVE: "mint",
  ATTENTION: "coral",
  NOT_STARTED: "blue",
  COMPLETED: "gray",
};

export function SafeToSpendHero({ state, canMutate, onRecordExpense, onPreview }: SafeToSpendHeroProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const isCompleted = state.status === "COMPLETED";
  const heroBackground = isCompleted
    ? isDark
      ? tokens.colors.gray.dark
      : tokens.colors.gray.light
    : theme.palette.primary.main;
  const heroInk = isCompleted ? theme.palette.text.primary : ON_COLOR_INK;
  const tileBackground = isDark ? tokens.colors.surface.dark : "#FFFFFF";
  const tileInk = isDark ? theme.palette.text.primary : ON_COLOR_INK;
  const tileBorder = isDark ? "#FFFFFF" : "#000000";
  const deficit = state.deficit > 0 || state.remainingBudget < 0;
  const tiles = [
    { label: "Jatah hari ini", value: state.todayAllocation },
    { label: "Terpakai hari ini", value: state.todaySpent },
    { label: deficit ? "Defisit" : "Sisa anggaran", value: deficit ? state.deficit : state.remainingBudget, danger: deficit },
  ];

  return (
    <Box
      component="section"
      aria-labelledby="hero-title"
      sx={{
        backgroundColor: heroBackground,
        color: heroInk,
        border: `3px solid ${heroInk}`,
        borderRadius: "16px",
        boxShadow: tokens.shadows.xl,
        p: { xs: 2.5, sm: 3.5 },
        position: "relative",
      }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2, alignItems: "flex-start", flexWrap: "wrap" }}>
        <Box>
          <Typography variant="overline" id="hero-title" sx={{ color: heroInk }}>
            {formatLongDate(state.referenceDate)}
          </Typography>
          <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.95rem", mt: 0.5, color: heroInk }}>
            Sisa aman hari ini
          </Typography>
        </Box>
        <NeoBadge tone={statusTone[state.status]}>
          {STATUS_LABELS[state.status] ?? state.status}
        </NeoBadge>
      </Box>

      <Typography
        component="p"
        aria-live="polite"
        aria-atomic="true"
        data-testid="safe-to-spend"
        sx={{
          fontFamily: tokens.fonts.mono,
          fontWeight: 700,
          fontSize: "clamp(2.5rem, 9vw, 4.4rem)",
          letterSpacing: "-0.04em",
          lineHeight: 1.02,
          mt: 2,
          color: heroInk,
          overflowWrap: "anywhere",
          fontVariantNumeric: "tabular-nums",
        }}
      >
        {formatIDR(state.safeToSpendToday)}
      </Typography>

      <Box
        sx={{
          mt: 2,
          border: `2px dashed ${heroInk}`,
          borderRadius: "10px",
          p: 1.5,
          fontWeight: 600,
          fontSize: "0.85rem",
          color: heroInk,
          backgroundColor: "rgba(0, 0, 0, 0.04)",
        }}
      >
        {state.reservedAmount > 0
          ? `Sudah dikurangi komitmen dan setoran target ${formatIDR(state.reservedAmount)} sebelum jatah dibagi.`
          : "Dihitung dari sisa anggaran dan pengeluaran aktual. Defisit tidak membuat angka aman negatif."}
      </Box>

      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "1fr", sm: "repeat(3, minmax(0, 1fr))" },
          gap: 1.25,
          mt: 2,
        }}
      >
        {tiles.map((tile) => (
          <Box
            key={tile.label}
            sx={{
              backgroundColor: tile.danger
                ? isDark
                  ? tokens.colors.coral.dark
                  : tokens.colors.coral.light
                : tileBackground,
              color: tile.danger ? ON_COLOR_INK : tileInk,
              border: `2px solid ${tile.danger ? "#000000" : tileBorder}`,
              borderRadius: "12px",
              boxShadow: isDark ? "2px 2px 0 #FFFFFF" : tokens.shadows.sm,
              p: 1.5,
            }}
          >
            <Typography component="span" sx={{ display: "block", fontSize: "0.66rem", fontWeight: 800, letterSpacing: "0.05em", textTransform: "uppercase", textAlign: "right" }}>
              {tile.label}
            </Typography>
            <Typography
              component="span"
              sx={{ display: "block", fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: { xs: "1.05rem", sm: "1rem" }, mt: 0.5, textAlign: "right", fontVariantNumeric: "tabular-nums" }}
            >
              {formatIDR(tile.value)}
            </Typography>
          </Box>
        ))}
      </Box>

      <Box sx={{ mt: 2.5, display: "flex", gap: 1.5, flexWrap: "wrap", alignItems: "center" }}>
        <NeoButton
          tone="dark"
          onClick={onRecordExpense}
          disabled={!canMutate}
          aria-keyshortcuts="n"
          title="Pintasan keyboard: N"
        >
          Catat Pengeluaran
          <Box
            component="kbd"
            aria-hidden="true"
            sx={{
              display: { xs: "none", sm: "inline-flex" },
              alignItems: "center",
              justifyContent: "center",
              ml: 1,
              px: 0.6,
              minWidth: 22,
              minHeight: 22,
              borderRadius: "6px",
              border: "1.5px solid #FFFFFF",
              backgroundColor: "#FFFFFF",
              color: "#000000",
              fontFamily: tokens.fonts.mono,
              fontSize: "0.7rem",
              fontWeight: 800,
              lineHeight: 1,
            }}
          >
            N
          </Box>
        </NeoButton>
        {onPreview ? (
          <NeoButton tone="outline" onClick={onPreview} disabled={!canMutate}>
            Boleh Belanja?
          </NeoButton>
        ) : null}
        {!canMutate ? (
          <Typography variant="body2" sx={{ color: heroInk, fontWeight: 700 }}>
            Periode sudah ditutup. Data hanya bisa dibaca dan diekspor.
          </Typography>
        ) : null}
      </Box>
    </Box>
  );
}
