"use client";

import { useEffect, useMemo, useState } from "react";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCurrencyInput } from "@/components/common/NeoCurrencyInput";
import { NeoDatePicker } from "@/components/common/NeoDatePicker";
import { NeoModal } from "@/components/common/NeoModal";
import { getErrorMessage } from "@/lib/api/client";
import {
  categoryLabel,
  EXPENSE_CATEGORIES,
  formatCompactDate,
  formatLongDate,
  todayLocalDate,
} from "@/lib/utils/format";
import type { Expense, ExpenseCategory, ExpenseCreateInput } from "@/types/api";

const DRAFT_KEY = "pmsm_expense_draft";
const LAST_CATEGORY_KEY = "pmsm_last_category";

const expenseSchema = z.object({
  amount: z.custom<number>(
    (value) => typeof value === "number" && Number.isFinite(value) && value > 0,
    "Nominal harus lebih dari 0.",
  ),
  occurredOn: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal tidak valid."),
  category: z.enum(EXPENSE_CATEGORIES),
  note: z.string().max(200, "Catatan maksimal 200 karakter."),
});

function createExpenseSchema(periodStartDate?: string, periodEndDate?: string) {
  return expenseSchema.superRefine((values, ctx) => {
    if (periodStartDate && values.occurredOn < periodStartDate) {
      ctx.addIssue({
        code: "custom",
        path: ["occurredOn"],
        message: `Tanggal minimal ${formatCompactDate(periodStartDate)} (awal periode anggaran).`,
      });
    } else if (periodEndDate && values.occurredOn > periodEndDate) {
      ctx.addIssue({
        code: "custom",
        path: ["occurredOn"],
        message: `Tanggal maksimal ${formatCompactDate(periodEndDate)} (akhir periode anggaran).`,
      });
    }
  });
}

type ExpenseValues = z.infer<typeof expenseSchema>;

interface ExpenseFormModalProps {
  open: boolean;
  expense?: Expense | null;
  referenceDate: string;
  initialAmount?: number;
  periodStartDate?: string;
  periodEndDate?: string;
  onClose: () => void;
  onSubmit: (input: ExpenseCreateInput) => Promise<void>;
  onPreviewRequest?: (amount: number) => void;
}

export function ExpenseFormModal({
  open,
  expense,
  referenceDate,
  initialAmount,
  periodStartDate,
  periodEndDate,
  onClose,
  onSubmit,
  onPreviewRequest,
}: ExpenseFormModalProps) {
  const [serverError, setServerError] = useState<string | null>(null);
  const isEdit = Boolean(expense);
  const resolver = useMemo(
    () => zodResolver(createExpenseSchema(periodStartDate, periodEndDate)),
    [periodStartDate, periodEndDate],
  );
  const {
    control,
    register,
    getValues,
    handleSubmit,
    reset,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<ExpenseValues>({
    resolver,
    defaultValues: {
      occurredOn: referenceDate,
      category: "Food",
      note: "",
    },
  });

  useEffect(() => {
    if (!open) {
      return;
    }
    setServerError(null);
    if (expense) {
      reset({
        amount: expense.amount,
        occurredOn: expense.occurredOn,
        category: expense.category,
        note: expense.note,
      });
      return;
    }
    const storedCategory = window.localStorage.getItem(LAST_CATEGORY_KEY);
    const defaultCategory: ExpenseCategory = EXPENSE_CATEGORIES.includes(storedCategory as ExpenseCategory)
      ? (storedCategory as ExpenseCategory)
      : "Food";
    const fallbackDate = referenceDate || todayLocalDate();
    const rawDraft = window.localStorage.getItem(DRAFT_KEY);
    if (rawDraft) {
      try {
        const draft = JSON.parse(rawDraft) as Partial<ExpenseValues>;
        reset({
          amount:
            typeof initialAmount === "number" && initialAmount > 0
              ? initialAmount
              : typeof draft.amount === "number"
                ? draft.amount
                : undefined,
          occurredOn: typeof draft.occurredOn === "string" ? draft.occurredOn : fallbackDate,
          category:
            typeof draft.category === "string" && EXPENSE_CATEGORIES.includes(draft.category as ExpenseCategory)
              ? (draft.category as ExpenseCategory)
              : defaultCategory,
          note: typeof draft.note === "string" ? draft.note : "",
        });
        return;
      } catch {
        window.localStorage.removeItem(DRAFT_KEY);
      }
    }
    reset({
      amount: typeof initialAmount === "number" && initialAmount > 0 ? initialAmount : undefined,
      occurredOn: fallbackDate,
      category: defaultCategory,
      note: "",
    });
  }, [open, expense, referenceDate, reset, initialAmount]);

  useEffect(() => {
    if (!open || expense) {
      return;
    }
    const subscription = watch((values) => {
      window.localStorage.setItem(DRAFT_KEY, JSON.stringify(values));
    });
    return () => subscription.unsubscribe();
  }, [open, expense, watch]);

  const submit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      await onSubmit({
        amount: values.amount,
        occurredOn: values.occurredOn,
        category: values.category,
        note: values.note.trim(),
        referenceDate,
      });
      if (!expense) {
        window.localStorage.removeItem(DRAFT_KEY);
      }
      window.localStorage.setItem(LAST_CATEGORY_KEY, values.category);
    } catch (error) {
      setServerError(getErrorMessage(error));
    }
  });

  return (
    <NeoModal
      open={open}
      title={isEdit ? "Ubah Pengeluaran" : "Catat Pengeluaran"}
      onClose={onClose}
      maxWidth="sm"
      actions={
        <>
          <NeoButton tone="outline" onClick={onClose} disabled={isSubmitting}>
            Batal
          </NeoButton>
          <NeoButton onClick={() => void submit()} disabled={isSubmitting}>
            {isSubmitting ? "Menyimpan..." : isEdit ? "Simpan Perubahan" : "Simpan Pengeluaran"}
          </NeoButton>
        </>
      }
    >
      <Box
        component="form"
        noValidate
        onSubmit={submit}
        onKeyDown={(event) => {
          if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
            event.preventDefault();
            void submit();
          }
        }}
        sx={{ display: "grid", gap: 2 }}
      >
        {serverError ? (
          <Alert severity="error" role="alert">
            {serverError}
          </Alert>
        ) : null}
        <Controller
          control={control}
          name="amount"
          render={({ field }) => (
            <NeoCurrencyInput
              label="Nominal"
              name="amount"
              value={field.value}
              onValueChange={field.onChange}
              error={Boolean(errors.amount)}
              helperText={errors.amount?.message}
              required
              autoFocus
            />
          )}
        />
        {onPreviewRequest ? (
          <Box>
            <NeoButton
              type="button"
              tone="outline"
              size="small"
              onClick={() => {
                const current = getValues("amount");
                if (typeof current !== "number" || !Number.isFinite(current) || current <= 0) {
                  setServerError("Nominal harus lebih dari 0.");
                  return;
                }
                setServerError(null);
                onPreviewRequest(current);
              }}
            >
              Pratinjau Dampak
            </NeoButton>
          </Box>
        ) : null}
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" },
            gap: 2,
          }}
        >
          <Controller
            control={control}
            name="occurredOn"
            render={({ field }) => (
              <NeoDatePicker
                label="Tanggal"
                name="occurredOn"
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(errors.occurredOn)}
                helperText={
                  errors.occurredOn?.message ??
                  (periodStartDate && periodEndDate
                    ? `Dalam periode ${formatCompactDate(periodStartDate)}–${formatCompactDate(periodEndDate)}.`
                    : formatLongDate(field.value || referenceDate))
                }
                required
                min={periodStartDate}
                max={periodEndDate}
              />
            )}
          />
          <Controller
            control={control}
            name="category"
            render={({ field }) => (
              <TextField
                select
                label="Kategori"
                {...field}
                error={Boolean(errors.category)}
                helperText={errors.category?.message}
                required
              >
                {EXPENSE_CATEGORIES.map((category) => (
                  <MenuItem key={category} value={category}>
                    {categoryLabel(category)}
                  </MenuItem>
                ))}
              </TextField>
            )}
          />
        </Box>
        <TextField
          label="Catatan (opsional)"
          multiline
          minRows={2}
          {...register("note")}
          error={Boolean(errors.note)}
          helperText={errors.note?.message ?? "Maksimal 200 karakter. Ctrl/⌘ + Enter menyimpan."}
        />
      </Box>
    </NeoModal>
  );
}
