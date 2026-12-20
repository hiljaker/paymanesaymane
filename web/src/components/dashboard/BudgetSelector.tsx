"use client";

import { useState } from "react";

import Box from "@mui/material/Box";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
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
  const [menuAnchor, setMenuAnchor] = useState<HTMLElement | null>(null);
  const closed = selectedBudget?.closedAt !== null && selectedBudget?.closedAt !== undefined;

  const runMenuAction = (action: () => void) => {
    setMenuAnchor(null);
    action();
  };

  return (
    <Box component="section" aria-label="Pemilih anggaran" sx={{ minWidth: 0 }}>
      <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
        <TextField
          select
          size="small"
          label="Anggaran aktif"
          value={activeBudgetId ?? ""}
          onChange={(event) => onSelect(event.target.value)}
          sx={{
            flex: "1 1 110px",
            minWidth: 0,
            "@media (max-width: 359.95px)": { flexBasis: "100%" },
            "& .MuiSelect-select": {
              overflow: "hidden",
              textOverflow: "ellipsis",
              whiteSpace: "nowrap",
            },
          }}
        >
          {budgets.map((budget) => (
            <MenuItem key={budget.id} value={budget.id}>
              {budget.name}
              {budget.closedAt ? " (ditutup)" : ""}
            </MenuItem>
          ))}
        </TextField>
        <NeoButton
          tone="secondary"
          size="small"
          aria-label="Anggaran Baru"
          onClick={onCreate}
          sx={{ px: { xs: 1, sm: 1.75 }, flexShrink: 0 }}
        >
          Baru
        </NeoButton>
        {selectedBudget ? (
          <>
            <NeoButton
              tone="outline"
              size="small"
              aria-haspopup="menu"
              aria-expanded={Boolean(menuAnchor)}
              onClick={(event) => setMenuAnchor(event.currentTarget)}
              sx={{ px: { xs: 1, sm: 1.75 }, flexShrink: 0 }}
            >
              Kelola
            </NeoButton>
            <Menu
              anchorEl={menuAnchor}
              open={Boolean(menuAnchor)}
              onClose={() => setMenuAnchor(null)}
              anchorOrigin={{ vertical: "bottom", horizontal: "right" }}
              transformOrigin={{ vertical: "top", horizontal: "right" }}
            >
              <MenuItem disabled={closed} onClick={() => runMenuAction(onEdit)}>
                Ubah
              </MenuItem>
              <MenuItem disabled={closed || !periodRunning} onClick={() => runMenuAction(onComplete)}>
                Tutup Periode
              </MenuItem>
              <MenuItem onClick={() => runMenuAction(onDelete)} sx={{ color: "error.main" }}>
                Hapus
              </MenuItem>
            </Menu>
          </>
        ) : null}
      </Box>
      {closed ? (
        <Box sx={{ mt: 1, display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
          <NeoBadge tone="gray">Periode ditutup</NeoBadge>
          <Typography variant="body2" color="text.secondary">
            Data periode ini hanya bisa dibaca dan diekspor.
          </Typography>
        </Box>
      ) : null}
    </Box>
  );
}
