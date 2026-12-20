"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoModal } from "@/components/common/NeoModal";
import {
  ACTIVE_DAYS_LABELS,
  ALLOCATION_MODE_LABELS,
  formatCompactDate,
  formatIDR,
  todayLocalDate,
} from "@/lib/utils/format";
import type { Budget } from "@/types/api";
import { tokens } from "@/theme/tokens";

interface BudgetHistoryModalProps {
  open: boolean;
  budgets: Budget[];
  currentBudgetId: string | null;
  onSelect: (budgetId: string) => void;
  onClose: () => void;
}

function budgetStateLabel(budget: Budget): string {
  if (budget.closedAt) {
    return "Periode ditutup";
  }
  const today = todayLocalDate();
  if (today < budget.startDate) {
    return "Belum mulai";
  }
  if (today > budget.endDate) {
    return "Periode berakhir";
  }
  return "Berjalan";
}

export function BudgetHistoryModal({ open, budgets, currentBudgetId, onSelect, onClose }: BudgetHistoryModalProps) {
  return (
    <NeoModal
      open={open}
      title="Riwayat Siklus Anggaran"
      onClose={onClose}
      maxWidth="sm"
      actions={
        <NeoButton tone="outline" onClick={onClose}>
          Tutup
        </NeoButton>
      }
    >
      {budgets.length === 0 ? (
        <Typography variant="body2" color="text.secondary">
          Belum ada anggaran.
        </Typography>
      ) : (
        <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0, display: "grid", gap: 1.25 }}>
          {budgets.map((budget) => {
            const isCurrent = budget.id === currentBudgetId;
            const stateLabel = budgetStateLabel(budget);
            return (
              <Box
                component="li"
                key={budget.id}
                sx={{
                  border: "2px solid",
                  borderColor: "text.primary",
                  borderLeft: isCurrent ? `8px solid ${tokens.colors.yellow.dark}` : undefined,
                  borderRadius: "12px",
                  backgroundColor: "background.default",
                  p: 1.5,
                  display: "flex",
                  flexWrap: "wrap",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: 1.5,
                }}
              >
                <Box sx={{ minWidth: 0 }}>
                  <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                    <Typography variant="body1" sx={{ fontWeight: 800, overflowWrap: "anywhere" }}>
                      {budget.name}
                    </Typography>
                    <NeoBadge tone={budget.closedAt ? "gray" : stateLabel === "Berjalan" ? "mint" : "blue"}>
                      {stateLabel}
                    </NeoBadge>
                    {isCurrent ? <NeoBadge tone="yellow">Dipilih</NeoBadge> : null}
                  </Box>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                    {formatCompactDate(budget.startDate)}–{formatCompactDate(budget.endDate)} ·{" "}
                    {formatIDR(budget.amount)} · {ALLOCATION_MODE_LABELS[budget.allocationMode]} ·{" "}
                    {ACTIVE_DAYS_LABELS[budget.activeDays.type]}
                  </Typography>
                </Box>
                <NeoButton
                  size="small"
                  tone={isCurrent ? "outline" : "primary"}
                  disabled={isCurrent}
                  aria-label={isCurrent ? `${budget.name} sedang dipakai` : `Pilih anggaran ${budget.name}`}
                  onClick={() => onSelect(budget.id)}
                >
                  {isCurrent ? "Sedang dipakai" : "Pilih"}
                </NeoButton>
              </Box>
            );
          })}
        </Box>
      )}
    </NeoModal>
  );
}
