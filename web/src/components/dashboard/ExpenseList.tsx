"use client";

import { useMemo, useState } from "react";

import DeleteOutlineIcon from "@mui/icons-material/DeleteOutlineOutlined";
import EditOutlinedIcon from "@mui/icons-material/EditOutlined";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoDateRangePicker, type DateRangePreset } from "@/components/common/NeoDateRangePicker";
import { type DateRange, isCompleteDateRange, monthEnd, monthStart } from "@/lib/utils/dateRange";
import { addDays, categoryLabel, EXPENSE_CATEGORIES, formatCompactDate, formatIDR, formatShortDate } from "@/lib/utils/format";
import type { Expense, ExpenseCategory } from "@/types/api";
import { tokens } from "@/theme/tokens";

const INITIAL_VISIBLE_COUNT = 5;
const LOAD_MORE_STEP = 10;

const FILTER_RANGE_PRESETS: readonly DateRangePreset[] = [
  { label: "7 hari terakhir", resolve: (today) => ({ start: addDays(today, -6), end: today }) },
  { label: "Bulan ini", resolve: (today) => ({ start: monthStart(today), end: monthEnd(today) }) },
];

type ExpensePeriodState = "active" | "not-started" | "read-only";

interface ExpenseListProps {
  expenses: Expense[];
  canMutate: boolean;
  periodState?: ExpensePeriodState;
  periodStartDate?: string;
  periodEndDate?: string;
  onEdit: (expense: Expense) => void;
  onDelete: (expense: Expense) => void;
}

export function ExpenseList({
  expenses,
  canMutate,
  periodState = "active",
  periodStartDate,
  periodEndDate,
  onEdit,
  onDelete,
}: ExpenseListProps) {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState<ExpenseCategory | "ALL">("ALL");
  const [dateRange, setDateRange] = useState<DateRange>({ start: "", end: "" });
  const [showFilters, setShowFilters] = useState(false);
  const [showDateFilter, setShowDateFilter] = useState(false);
  const [visibleLimit, setVisibleLimit] = useState(INITIAL_VISIBLE_COUNT);

  const sorted = useMemo(
    () =>
      [...expenses].sort((a, b) => {
        if (a.occurredOn === b.occurredOn) {
          return b.createdAt.localeCompare(a.createdAt);
        }
        return b.occurredOn.localeCompare(a.occurredOn);
      }),
    [expenses],
  );

  const normalizedQuery = query.trim().toLocaleLowerCase("id-ID");
  const hasDateFilter = isCompleteDateRange(dateRange);
  const activeFilterCount = (normalizedQuery ? 1 : 0) + (category !== "ALL" ? 1 : 0) + (hasDateFilter ? 1 : 0);
  const hasActiveFilter = activeFilterCount > 0;

  const filtered = useMemo(() => {
    return sorted.filter((expense) => {
      if (category !== "ALL" && expense.category !== category) {
        return false;
      }
      if (hasDateFilter && (expense.occurredOn < dateRange.start || expense.occurredOn > dateRange.end)) {
        return false;
      }
      if (normalizedQuery) {
        const haystack = `${expense.note} ${categoryLabel(expense.category)}`.toLocaleLowerCase("id-ID");
        if (!haystack.includes(normalizedQuery)) {
          return false;
        }
      }
      return true;
    });
  }, [category, dateRange.end, dateRange.start, hasDateFilter, normalizedQuery, sorted]);

  const visible = filtered.slice(0, visibleLimit);
  const remaining = Math.max(0, filtered.length - visible.length);
  const emptyCopy =
    periodState === "read-only"
      ? "Tidak ada pengeluaran pada periode ini. Ringkasan bersifat baca saja."
      : periodState === "not-started" && periodStartDate
        ? `Belum ada pengeluaran. Pengeluaran pertama bisa dicatat untuk tanggal ${formatCompactDate(periodStartDate)}.`
        : "Belum ada pengeluaran tercatat di anggaran ini. Catat yang pertama untuk melihat dampaknya ke jatah hari ini.";

  const resetFilters = () => {
    setQuery("");
    setCategory("ALL");
    setDateRange({ start: "", end: "" });
    setShowFilters(false);
    setShowDateFilter(false);
    setVisibleLimit(INITIAL_VISIBLE_COUNT);
  };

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
        minWidth: 0,
      }}
    >
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, mb: 1.5 }}>
        <Typography id="expense-list-heading" component="h2" variant="h4">
          Pengeluaran
        </Typography>
        <NeoBadge tone="gray">
          {hasActiveFilter ? `${filtered.length} dari ${sorted.length} catatan` : `${sorted.length} catatan`}
        </NeoBadge>
      </Box>

      {sorted.length > 0 ? (
        <Box component="section" aria-label="Filter pengeluaran">
          <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap", mb: showFilters ? 1.5 : 2 }}>
            <NeoButton
              tone="outline"
              size="small"
              aria-expanded={showFilters}
              aria-controls="expense-filters"
              onClick={() => setShowFilters((value) => !value)}
            >
              {showFilters ? "Tutup filter" : hasActiveFilter ? `Filter aktif (${activeFilterCount})` : "Cari & filter"}
            </NeoButton>
            {hasActiveFilter && filtered.length > 0 ? (
              <NeoButton tone="ghost" size="small" onClick={resetFilters}>
                Reset filter
              </NeoButton>
            ) : null}
          </Box>
          {showFilters ? (
            <Box id="expense-filters" sx={{ display: "grid", gap: 1.5, mb: 2 }}>
              <Box
                sx={{
                  display: "grid",
                  gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 1.3fr) minmax(160px, 0.7fr)" },
                  gap: 1.5,
                  alignItems: "start",
                }}
              >
                <TextField
                  label="Cari pengeluaran"
                  type="search"
                  size="small"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder="Catatan atau kategori"
                />
                <TextField
                  select
                  label="Kategori"
                  size="small"
                  value={category}
                  onChange={(event) => setCategory(event.target.value as ExpenseCategory | "ALL")}
                >
                  <MenuItem value="ALL">Semua kategori</MenuItem>
                  {EXPENSE_CATEGORIES.map((value) => (
                    <MenuItem key={value} value={value}>
                      {categoryLabel(value)}
                    </MenuItem>
                  ))}
                </TextField>
              </Box>
              <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                <NeoButton
                  tone="outline"
                  size="small"
                  aria-expanded={showDateFilter}
                  aria-controls="expense-date-filter"
                  onClick={() => setShowDateFilter((value) => !value)}
                >
                  {showDateFilter ? "Tutup filter tanggal" : hasDateFilter ? "Ubah filter tanggal" : "Filter tanggal"}
                </NeoButton>
                {hasDateFilter ? (
                  <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700 }}>
                    {formatCompactDate(dateRange.start)}–{formatCompactDate(dateRange.end)}
                  </Typography>
                ) : null}
              </Box>
              {showDateFilter ? (
                <Box id="expense-date-filter">
                  <NeoDateRangePicker
                    labelStart="Dari tanggal"
                    labelEnd="Sampai tanggal"
                    value={dateRange}
                    onChange={setDateRange}
                    min={periodStartDate}
                    max={periodEndDate}
                    allowEmpty
                    clearLabel="Hapus tanggal"
                    presets={FILTER_RANGE_PRESETS}
                  />
                </Box>
              ) : null}
            </Box>
          ) : null}
        </Box>
      ) : null}

      <Box component="p" aria-live="polite" className="sr-only">
        {hasActiveFilter
          ? `Menampilkan ${visible.length} dari ${filtered.length} pengeluaran yang cocok.`
          : `Menampilkan ${visible.length} dari ${sorted.length} pengeluaran.`}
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
            {emptyCopy}
          </Typography>
        </Box>
      ) : filtered.length === 0 ? (
        <Box
          sx={{
            border: "2px dashed",
            borderColor: "text.primary",
            borderRadius: "12px",
            p: 2.5,
            textAlign: "center",
            display: "grid",
            gap: 1.5,
            justifyItems: "center",
          }}
        >
          <Typography variant="body2" color="text.secondary">
            Tidak ada pengeluaran yang cocok dengan filter ini.
          </Typography>
          <NeoButton tone="outline" size="small" onClick={resetFilters}>
            Reset filter
          </NeoButton>
        </Box>
      ) : (
        <>
          <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0, display: "grid", gap: 1.25 }}>
            {visible.map((expense, rowIndex) => (
              <Box
                component="li"
                key={expense.id}
                sx={{
                  display: "grid",
                  gridTemplateColumns: { xs: "minmax(0, 1fr) auto", sm: "minmax(0, 1fr) auto auto" },
                  gap: { xs: 1.25, sm: 1.5 },
                  alignItems: "center",
                  border: "2px solid",
                  borderColor: "text.primary",
                  borderRadius: "12px",
                  backgroundColor: "background.default",
                  boxShadow: tokens.shadows.sm,
                  p: 1.25,
                }}
              >
                <Box sx={{ minWidth: 0, gridColumn: { xs: "1 / -1", sm: "auto" } }}>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
                    <NeoBadge tone="gray">{categoryLabel(expense.category)}</NeoBadge>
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
                    textAlign: { xs: "left", sm: "right" },
                    fontVariantNumeric: "tabular-nums",
                  }}
                >
                  {formatIDR(expense.amount)}
                </Typography>
                <Box sx={{ display: "flex", gap: 0.75, justifySelf: { xs: "end", sm: "auto" } }}>
                  <IconButton
                    size="small"
                    aria-label={`Ubah pengeluaran ${rowIndex + 1}: ${categoryLabel(expense.category)} ${formatIDR(expense.amount)} tanggal ${formatCompactDate(expense.occurredOn)}${expense.note ? `, catatan ${expense.note}` : ""}`}
                    onClick={() => onEdit(expense)}
                    disabled={!canMutate}
                  >
                    <EditOutlinedIcon fontSize="small" />
                  </IconButton>
                  <IconButton
                    size="small"
                    aria-label={`Hapus pengeluaran ${rowIndex + 1}: ${categoryLabel(expense.category)} ${formatIDR(expense.amount)} tanggal ${formatCompactDate(expense.occurredOn)}${expense.note ? `, catatan ${expense.note}` : ""}`}
                    onClick={() => onDelete(expense)}
                    disabled={!canMutate}
                  >
                    <DeleteOutlineIcon fontSize="small" />
                  </IconButton>
                </Box>
              </Box>
            ))}
          </Box>
          {remaining > 0 ? (
            <Box sx={{ display: "flex", justifyContent: "center", mt: 1.5 }}>
              <NeoButton
                tone="outline"
                size="small"
                onClick={() => setVisibleLimit((value) => value + LOAD_MORE_STEP)}
              >
                Muat {Math.min(remaining, LOAD_MORE_STEP)} lagi ({remaining} tersisa)
              </NeoButton>
            </Box>
          ) : null}
        </>
      )}
    </Box>
  );
}
