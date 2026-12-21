"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoModal } from "@/components/common/NeoModal";
import type { ExpenseImpact } from "@/types/api";
import { categoryLabel, formatIDR, formatLongDate, formatShortDate, todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

export interface ExpenseImpactSummary {
  amount: number;
  occurredOn: string;
  category: string;
  note?: string;
}

interface ExpenseImpactDialogProps {
  open: boolean;
  impact: ExpenseImpact | null;
  onClose: () => void;
  onRecordAnother?: () => void;
  variant?: "saved" | "deleted";
  summary?: ExpenseImpactSummary | null;
}

export function ExpenseImpactDialog({
  open,
  impact,
  onClose,
  onRecordAnother,
  variant = "saved",
  summary,
}: ExpenseImpactDialogProps) {
  const theme = useTheme();
  if (!impact) {
    return null;
  }
  const { before, after, nextActiveDay } = impact;
  const isToday = impact.referenceDate === todayLocalDate();
  const rows = [
    {
      label: isToday ? "Sisa aman hari ini" : `Sisa aman ${formatShortDate(impact.referenceDate)}`,
      before: before.safeToSpendToday,
      after: after.safeToSpendToday,
    },
    { label: "Sisa anggaran", before: before.remainingBudget, after: after.remainingBudget },
    {
      label: isToday ? "Terpakai hari ini" : `Terpakai ${formatShortDate(impact.referenceDate)}`,
      before: before.todaySpent,
      after: after.todaySpent,
    },
  ];
  const showNextActiveDay =
    nextActiveDay && nextActiveDay.allocationBefore !== nextActiveDay.allocationAfter;

  return (
    <NeoModal
      open={open}
      title={variant === "deleted" ? "Dihapus. Ini dampaknya." : "Tersimpan. Ini dampaknya."}
      onClose={onClose}
      maxWidth="sm"
      actions={
        <>
          {onRecordAnother ? (
            <NeoButton tone="outline" onClick={onRecordAnother}>
              Catat Lagi
            </NeoButton>
          ) : null}
          <NeoButton onClick={onClose} tone="primary">
            Tutup
          </NeoButton>
        </>
      }
    >
      {summary ? (
        <Typography variant="body2" sx={{ fontWeight: 800, mb: 1 }}>
          {categoryLabel(summary.category)} · {formatLongDate(summary.occurredOn)} · {formatIDR(summary.amount)}
          {summary.note ? ` · ${summary.note}` : ""}
        </Typography>
      ) : null}
      <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
        Dihitung pada {formatShortDate(impact.referenceDate)}. Angka sebelum dan sesudah memakai cara hitung yang
        sama.
      </Typography>
      <Box component="dl" sx={{ m: 0, display: "grid", gap: 1.5 }}>
        {rows.map((row) => (
          <Box
            key={row.label}
            sx={{
              display: "grid",
              gridTemplateColumns: { xs: "1fr", sm: "0.9fr 1.05fr 1.05fr" },
              gap: 1,
              alignItems: "center",
              border: "2px solid",
              borderColor: "text.primary",
              borderRadius: "12px",
              p: 1.25,
              backgroundColor: "background.default",
            }}
          >
            <Typography component="dt" variant="body2" sx={{ fontWeight: 700 }}>
              {row.label}
            </Typography>
            <Typography
              component="dd"
              sx={{
                m: 0,
                fontFamily: tokens.fonts.mono,
                fontSize: { xs: "0.85rem", sm: "0.78rem" },
                color: "text.secondary",
                whiteSpace: "nowrap",
              }}
            >
              Sebelum: {formatIDR(row.before)}
            </Typography>
            <Typography
              component="dd"
              sx={{
                m: 0,
                fontFamily: tokens.fonts.mono,
                fontSize: { xs: "0.9rem", sm: "0.82rem" },
                fontWeight: 700,
                whiteSpace: "nowrap",
              }}
            >
              Sesudah: {formatIDR(row.after)}
            </Typography>
          </Box>
        ))}
      </Box>
      {showNextActiveDay && nextActiveDay ? (
        <Box
          sx={{
            mt: 2,
            backgroundColor: theme.palette.mode === "dark" ? tokens.colors.warm.dark : tokens.colors.warm.light,
            color: "text.primary",
            border: "2px solid",
            borderColor: "text.primary",
            borderRadius: "12px",
            boxShadow: tokens.shadows.sm,
            p: 1.5,
          }}
        >
          <Typography variant="body2" sx={{ fontWeight: 700, color: "text.primary" }}>
            Jatah hari aktif berikutnya ({formatShortDate(nextActiveDay.date)}): {formatIDR(nextActiveDay.allocationBefore)}{" "}
            → {formatIDR(nextActiveDay.allocationAfter)}
          </Typography>
        </Box>
      ) : null}
    </NeoModal>
  );
}
