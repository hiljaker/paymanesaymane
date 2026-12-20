"use client";

import Box from "@mui/material/Box";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import type { Budget } from "@/types/api";

interface BudgetSelectorProps {
  budgets: Budget[];
  activeBudgetId: string | null;
  selectedBudget: Budget | null;
  periodRunning: boolean;
  onSelect: (budgetId: string) => void;
  onCreate: () => void;
  onEdit: () => void;
  onComplete: () => void;
  onDelete: () => void;
}

export function BudgetSelector({
  budgets,
  activeBudgetId,
  selectedBudget,
  periodRunning,
  onSelect,
  onCreate,
  onEdit,
  onComplete,
  onDelete,
}: BudgetSelectorProps) {
  const closed = selectedBudget?.closedAt !== null && selectedBudget?.closedAt !== undefined;

  return (
    <NeoCard component="section" aria-label="Pemilih anggaran" sx={{ p: 2, mb: 3 }}>
      <Box sx={{ display: "flex", gap: 1.5, alignItems: "center", flexWrap: "wrap" }}>
        <TextField
          select
          size="small"
          label="Anggaran aktif"
          value={activeBudgetId ?? ""}
          onChange={(event) => onSelect(event.target.value)}
          sx={{ minWidth: { xs: "100%", sm: 280 } }}
        >
          {budgets.map((budget) => (
            <MenuItem key={budget.id} value={budget.id}>
              {budget.name}
              {budget.closedAt ? " (ditutup)" : ""}
            </MenuItem>
          ))}
        </TextField>
        <NeoButton tone="secondary" size="small" onClick={onCreate}>
          Anggaran Baru
        </NeoButton>
        {selectedBudget ? (
          <>
            <NeoButton tone="outline" size="small" onClick={onEdit} disabled={closed}>
              Ubah
            </NeoButton>
            <NeoButton tone="outline" size="small" onClick={onComplete} disabled={closed || !periodRunning}>
              Tutup Periode
            </NeoButton>
            <NeoButton tone="danger" size="small" onClick={onDelete}>
              Hapus
            </NeoButton>
          </>
        ) : null}
      </Box>
      {closed ? (
        <Box sx={{ mt: 1.5, display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
          <NeoBadge tone="gray">Periode ditutup</NeoBadge>
          <Typography variant="body2" color="text.secondary">
            Data periode ini hanya bisa dibaca dan diekspor.
          </Typography>
        </Box>
      ) : null}
    </NeoCard>
  );
}
