"use client";

import DeleteOutlineIcon from "@mui/icons-material/DeleteOutlineOutlined";
import EditOutlinedIcon from "@mui/icons-material/EditOutlined";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import type { Expense } from "@/types/api";
import { categoryLabel, formatIDR, formatShortDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

interface ExpenseListProps {
  expenses: Expense[];
  canMutate: boolean;
  onEdit: (expense: Expense) => void;
  onDelete: (expense: Expense) => void;
}

export function ExpenseList({ expenses, canMutate, onEdit, onDelete }: ExpenseListProps) {
  const sorted = [...expenses].sort((a, b) => {
    if (a.occurredOn === b.occurredOn) {
      return b.createdAt.localeCompare(a.createdAt);
    }
    return b.occurredOn.localeCompare(a.occurredOn);
  });

  return (
    <Box
      component="section"
      aria-labelledby="expense-list-heading"
      sx={{
        border: "2.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        backgroundColor: "background.paper",
        boxShadow: tokens.shadows.lg,
        p: 2.5,
      }}
    >
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, mb: 1.5 }}>
        <Typography id="expense-list-heading" component="h2" variant="h4">
          Pengeluaran
        </Typography>
        <NeoBadge tone="gray">{sorted.length} catatan</NeoBadge>
      </Box>

      {sorted.length === 0 ? (
        <Box
          sx={{
            border: "2px dashed",
            borderColor: "text.primary",
            borderRadius: "12px",
            p: 2.5,
            textAlign: "center",
          }}
        >
          <Typography variant="body2" color="text.secondary">
            Belum ada pengeluaran tercatat di anggaran ini. Catat yang pertama untuk melihat dampaknya ke jatah
            hari ini.
          </Typography>
        </Box>
      ) : (
        <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0, display: "grid", gap: 1.25 }}>
          {sorted.map((expense) => (
            <Box
              component="li"
              key={expense.id}
              sx={{
                display: "grid",
                gridTemplateColumns: "minmax(0, 1fr) auto auto",
                gap: 1.5,
                alignItems: "center",
                border: "2px solid",
                borderColor: "text.primary",
                borderRadius: "12px",
                backgroundColor: "background.default",
                boxShadow: tokens.shadows.sm,
                p: 1.25,
              }}
            >
              <Box sx={{ minWidth: 0 }}>
                <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
                  <NeoBadge tone="yellow">{categoryLabel(expense.category)}</NeoBadge>
                  <Typography variant="body2" color="text.secondary">
                    {formatShortDate(expense.occurredOn)}
                  </Typography>
                </Box>
                {expense.note ? (
                  <Typography variant="body2" sx={{ mt: 0.75, overflowWrap: "anywhere" }}>
                    {expense.note}
                  </Typography>
                ) : (
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.75 }}>
                    Tanpa catatan
                  </Typography>
                )}
              </Box>
              <Typography
                component="span"
                sx={{
                  fontFamily: tokens.fonts.mono,
                  fontWeight: 700,
                  fontSize: "0.95rem",
                  whiteSpace: "nowrap",
                  textAlign: "right",
                  fontVariantNumeric: "tabular-nums",
                }}
              >
                {formatIDR(expense.amount)}
              </Typography>
              <Box sx={{ display: "flex", gap: 0.75 }}>
                <IconButton
                  size="small"
                  aria-label={`Ubah pengeluaran ${categoryLabel(expense.category)} ${formatIDR(expense.amount)}`}
                  onClick={() => onEdit(expense)}
                  disabled={!canMutate}
                >
                  <EditOutlinedIcon fontSize="small" />
                </IconButton>
                <IconButton
                  size="small"
                  aria-label={`Hapus pengeluaran ${categoryLabel(expense.category)} ${formatIDR(expense.amount)}`}
                  onClick={() => onDelete(expense)}
                  disabled={!canMutate}
                >
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              </Box>
            </Box>
          ))}
        </Box>
      )}
    </Box>
  );
}
