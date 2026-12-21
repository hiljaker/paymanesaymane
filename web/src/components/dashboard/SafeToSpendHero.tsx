"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { RulebookButton } from "@/components/dashboard/RulebookButton";
import type { BudgetState } from "@/types/api";
import { formatCompactDate, formatIDR, formatLongDate, STATUS_LABELS } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

interface SafeToSpendHeroProps {
  state: BudgetState;
  canMutate: boolean;
  onRecordExpense: () => void;
  onPreview?: () => void;
  statusLabelOverride?: string;
  completionNote?: string;
}

const statusTone: Record<BudgetState["status"], BadgeTone> = {
  ACTIVE: "mint",
  ATTENTION: "coral",
  NOT_STARTED: "blue",
  COMPLETED: "gray",
};

export function SafeToSpendHero({
  state,
  canMutate,
  onRecordExpense,
  onPreview,
  statusLabelOverride,
  completionNote,
}: SafeToSpendHeroProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const isCompleted = state.status === "COMPLETED";
  const isNotStarted = state.status === "NOT_STARTED";
  const firstActiveDay = state.timeline.find((day) => day.isEligible);
  const firstDayDate = firstActiveDay?.date ?? state.referenceDate;
  const firstAllocation = firstActiveDay?.allocation ?? 0;
  const heroBackground = isCompleted
    ? isDark
      ? tokens.colors.gray.dark
      : tokens.colors.gray.light
    : theme.palette.primary.main;
  const heroInk = isCompleted ? theme.palette.text.primary : ON_COLOR_INK;
  const heroFocusColor = isCompleted ? heroInk : ON_COLOR_INK;
  const tileBackground = isDark ? tokens.colors.surface.dark : "#FFFFFF";
  const tileInk = isDark ? theme.palette.text.primary : ON_COLOR_INK;
  const tileBorder = isDark ? "#FFFFFF" : "#000000";
  const deficitAmount = state.deficit > 0 ? state.deficit : Math.max(0, -state.remainingBudget);
  const deficit = deficitAmount > 0;
  const remainingActiveDays = state.timeline.filter(
    (day) => day.isEligible && day.date >= state.referenceDate,
  ).length;
  const todayTimeline = state.timeline.find((day) => day.date === state.referenceDate);
  const baseAllocation = todayTimeline?.baseAllocation ?? state.todayAllocation;
  const carryAdjustment = todayTimeline?.carryAdjustment ?? 0;
  const tiles = isCompleted
    ? [
        { label: "Total anggaran", display: formatIDR(state.totalBudget), danger: false },
        { label: "Total terpakai", display: formatIDR(state.totalSpent), danger: false },
        {
          label: deficit ? "Defisit" : "Sisa anggaran",
          display: formatIDR(deficit ? deficitAmount : state.remainingBudget),
          danger: deficit,
        },
      ]
    : [
        {
          label: isNotStarted ? "Jatah hari pertama" : "Jatah hari ini",
          display: formatIDR(isNotStarted ? firstAllocation : state.todayAllocation),
          danger: false,
        },
        {
          label: isNotStarted ? "Terpakai" : "Terpakai hari ini",
          display: formatIDR(state.todaySpent),
          danger: false,
        },
        {
          label: deficit ? "Defisit" : "Sisa anggaran",
          display: formatIDR(deficit ? deficitAmount : state.remainingBudget),
          danger: deficit,
        },
      ];
  const heroValue = isNotStarted
    ? firstAllocation
    : isCompleted
      ? (deficit ? deficitAmount : state.remainingBudget)
      : state.safeToSpendToday;
  const heroLabel = isNotStarted
    ? "Jatah hari pertama"
    : isCompleted
      ? deficit
        ? "Defisit"
        : "Sisa anggaran"
      : "Sisa aman hari ini";
  const firstTimelineDate = state.timeline[0]?.date;
  const lastTimelineDate = state.timeline[state.timeline.length - 1]?.date;
  const completionRange =
    firstTimelineDate && lastTimelineDate
      ? `${formatCompactDate(firstTimelineDate)}–${formatCompactDate(lastTimelineDate)}`
      : "";
  const heroKicker = isCompleted
    ? completionRange
      ? `Ringkasan ${completionRange}`
      : "Ringkasan periode"
    : isNotStarted
      ? `Mulai ${formatLongDate(firstDayDate)}`
      : formatLongDate(state.referenceDate);
  const noteParts: string[] = [];
  if (isCompleted) {
    noteParts.push(completionNote ?? "Periode anggaran sudah ditutup. Ringkasan akhir bersifat baca saja.");
    if (state.reservedAmount > 0) {
      noteParts.push(`Cadangan ${formatIDR(state.reservedAmount)} dikurangkan.`);
    }
  } else if (isNotStarted) {
    noteParts.push(
      `Periode belum mulai. Jatah hari pertama (${formatLongDate(firstDayDate)}) ${formatIDR(firstAllocation)}.`,
    );
    if (state.reservedAmount > 0) {
      noteParts.push(`Cadangan ${formatIDR(state.reservedAmount)} sudah dikurangkan.`);
    }
  } else {
    if (state.reservedAmount > 0) {
      noteParts.push(`Cadangan ${formatIDR(state.reservedAmount)} dikurangkan.`);
    }
    if (remainingActiveDays > 0) {
      const carryText =
        carryAdjustment > 0
          ? ` + sisa dibawa ${formatIDR(carryAdjustment)}`
          : carryAdjustment < 0
            ? ` − sisa dibawa ${formatIDR(Math.abs(carryAdjustment))}`
            : "";
      noteParts.push(
        `Jatah dasar ${formatIDR(baseAllocation)}${carryText} · ${remainingActiveDays} hari aktif tersisa.`,
      );
    } else {
      noteParts.push("Tidak ada hari aktif tersisa dalam periode ini.");
    }
    if (deficit) {
      noteParts.push("Defisit tidak membuat angka aman negatif.");
    }
  }
  const noteText = noteParts.join(" ");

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
        p: { xs: 1.5, sm: 3.5 },
        position: "relative",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2, alignItems: "flex-start", flexWrap: "wrap" }}>
        <Box>
          <Typography variant="overline" id="hero-title" sx={{ color: heroInk }}>
            {heroKicker}
          </Typography>
          <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.95rem", mt: 0.5, color: heroInk }}>
            {heroLabel}
          </Typography>
        </Box>
        <NeoBadge tone={statusTone[state.status]}>
          {statusLabelOverride ?? STATUS_LABELS[state.status] ?? state.status}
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
          fontSize: "clamp(2rem, 9vw, 4.4rem)",
          letterSpacing: "-0.04em",
          lineHeight: 1.02,
          mt: { xs: 1, sm: 2 },
          color: heroInk,
          overflowWrap: "anywhere",
          fontVariantNumeric: "tabular-nums",
        }}
      >
        {formatIDR(heroValue)}
      </Typography>

      <Box
        sx={{
          mt: { xs: 1, sm: 2 },
          border: `2px dashed ${heroInk}`,
          borderRadius: "10px",
          p: 1.5,
          fontWeight: 600,
          fontSize: "0.85rem",
          color: heroInk,
          backgroundColor: "rgba(0, 0, 0, 0.04)",
        }}
      >
        {noteText}
        <Box sx={{ mt: 0.5 }}>
          <RulebookButton
            tone="outline"
            label="Kenapa angka ini?"
            sx={{ "&:focus-visible": { outline: `3px solid ${heroFocusColor}`, outlineOffset: "2px" } }}
          />
        </Box>
      </Box>

      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "repeat(2, minmax(0, 1fr))", sm: "repeat(3, minmax(0, 1fr))" },
          gap: { xs: 0.75, sm: 1.25 },
          mt: { xs: 1.25, sm: 2 },
          order: { xs: 5, sm: 4 },
        }}
      >
        {tiles.map((tile, index) => (
          <Box
            key={tile.label}
            sx={{
              gridColumn: { xs: index === 2 ? "1 / -1" : "auto", sm: "auto" },
              backgroundColor: tile.danger
                ? isDark
                  ? tokens.colors.coral.dark
                  : tokens.colors.coral.light
                : tileBackground,
              color: tile.danger ? ON_COLOR_INK : tileInk,
              border: `2px solid ${tile.danger ? "#000000" : tileBorder}`,
              borderRadius: "12px",
              boxShadow: tokens.shadows.sm,
              p: { xs: 1, sm: 1.5 },
            }}
          >
            <Typography component="span" sx={{ display: "block", fontSize: { xs: "0.72rem", sm: "0.75rem" }, lineHeight: 1.15, fontWeight: 800, letterSpacing: "0.03em", textTransform: "uppercase", textAlign: { xs: "left", sm: "right" } }}>
              {tile.label}
            </Typography>
            <Typography
              component="span"
              sx={{ display: "block", fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: { xs: "0.8rem", sm: "1rem" }, lineHeight: 1.2, mt: 0.5, textAlign: { xs: "left", sm: "right" }, fontVariantNumeric: "tabular-nums", whiteSpace: "nowrap" }}
            >
              {tile.display}
            </Typography>
          </Box>
        ))}
      </Box>

      <Box
        sx={{
          mt: { xs: 1.5, sm: 2.5 },
          display: "flex",
          gap: 1.5,
          flexWrap: "wrap",
          alignItems: "center",
          order: { xs: 4, sm: 5 },
        }}
      >
        <NeoButton
          tone="dark"
          onClick={onRecordExpense}
          disabled={!canMutate}
          aria-keyshortcuts="n"
          title="Pintasan keyboard: N"
          sx={{
            width: { xs: "100%", sm: "auto" },
            "&:focus-visible": { outline: `3px solid ${heroFocusColor}`, outlineOffset: "2px" },
          }}
        >
          Catat Pengeluaran
          {canMutate ? (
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
          ) : null}
        </NeoButton>
        {onPreview ? (
          <NeoButton
            tone="outline"
            onClick={onPreview}
            disabled={!canMutate}
            sx={{
              width: { xs: "100%", sm: "auto" },
              "&:focus-visible": { outline: `3px solid ${heroFocusColor}`, outlineOffset: "2px" },
            }}
          >
            Boleh Belanja?
          </NeoButton>
        ) : null}
        {!canMutate && !isCompleted ? (
          <Typography variant="body2" sx={{ color: heroInk, fontWeight: 700, order: 6 }}>
            Periode sudah berakhir atau ditutup. Data hanya bisa dibaca dan diekspor.
          </Typography>
        ) : null}
      </Box>
    </Box>
  );
}
