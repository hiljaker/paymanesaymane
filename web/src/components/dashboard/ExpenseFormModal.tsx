"use client";

import { useEffect, useMemo, useRef, useState } from "react";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCurrencyInput } from "@/components/common/NeoCurrencyInput";
import { NeoDatePicker } from "@/components/common/NeoDatePicker";
import { NeoModal } from "@/components/common/NeoModal";
import { DiscardChangesConfirm } from "@/components/common/DiscardChangesConfirm";
import { previewExpense } from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import {
  categoryLabel,
  EXPENSE_CATEGORIES,
  formatCompactDate,
  formatIDR,
  formatLongDate,
  todayLocalDate,
} from "@/lib/utils/format";
import type { Expense, ExpenseCategory, ExpenseCreateInput, PreviewResult } from "@/types/api";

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

function clampDateToPeriod(date: string, start?: string, end?: string): string {
  let next = date;
  if (start && next < start) {
    next = start;
  }
  if (end && next > end) {
    next = end;
  }
  return next;
}

interface ExpenseFormModalProps {
  open: boolean;
  expense?: Expense | null;
  referenceDate: string;
  initialAmount?: number;
  budgetId?: string;
  periodStartDate?: string;
  periodEndDate?: string;
  onClose: () => void;
  onSubmit: (input: ExpenseCreateInput) => Promise<void>;
}

interface InitialExpenseState {
  values: Partial<ExpenseValues>;
  draftRestored: boolean;
}

function resolveInitialExpenseState({
  expense,
  referenceDate,
  initialAmount,
  budgetId,
  periodStartDate,
  periodEndDate,
  draftKey,
}: {
  expense?: Expense | null;
  referenceDate: string;
  initialAmount?: number;
  budgetId?: string;
  periodStartDate?: string;
  periodEndDate?: string;
  draftKey: string;
}): InitialExpenseState {
  if (expense) {
    return {
      values: {
        amount: expense.amount,
        occurredOn: expense.occurredOn,
        category: expense.category,
        note: expense.note,
      },
      draftRestored: false,
    };
  }
  const fallbackDate = clampDateToPeriod(referenceDate || todayLocalDate(), periodStartDate, periodEndDate);
  const defaultValues: Partial<ExpenseValues> = {
    amount: typeof initialAmount === "number" && initialAmount > 0 ? initialAmount : undefined,
    occurredOn: fallbackDate,
    category: "Food",
    note: "",
  };
  if (typeof window === "undefined") {
    return { values: defaultValues, draftRestored: false };
  }
  const storedCategory = window.localStorage.getItem(LAST_CATEGORY_KEY);
  const defaultCategory: ExpenseCategory = EXPENSE_CATEGORIES.includes(storedCategory as ExpenseCategory)
    ? (storedCategory as ExpenseCategory)
    : "Food";
  const rawDraft = window.localStorage.getItem(draftKey);
  if (!rawDraft) {
    return { values: { ...defaultValues, category: defaultCategory }, draftRestored: false };
  }
  try {
    const draft = JSON.parse(rawDraft) as Partial<ExpenseValues> & { budgetId?: string };
    if (draft.budgetId && budgetId && draft.budgetId !== budgetId) {
      window.localStorage.removeItem(draftKey);
      return { values: { ...defaultValues, category: defaultCategory }, draftRestored: false };
    }
    return {
      values: {
        amount:
          typeof initialAmount === "number" && initialAmount > 0
            ? initialAmount
            : typeof draft.amount === "number"
              ? draft.amount
              : undefined,
        occurredOn:
          typeof draft.occurredOn === "string"
            ? clampDateToPeriod(draft.occurredOn, periodStartDate, periodEndDate)
            : fallbackDate,
        category:
          typeof draft.category === "string" && EXPENSE_CATEGORIES.includes(draft.category as ExpenseCategory)
            ? (draft.category as ExpenseCategory)
            : defaultCategory,
        note: typeof draft.note === "string" ? draft.note : "",
      },
      draftRestored: true,
    };
  } catch {
    window.localStorage.removeItem(draftKey);
    return { values: { ...defaultValues, category: defaultCategory }, draftRestored: false };
  }
}

export function ExpenseFormModal(props: ExpenseFormModalProps) {
  if (!props.open) {
    return null;
  }
  return <ExpenseFormModalContent {...props} key={props.expense?.id ?? "new"} />;
}

function ExpenseFormModalContent({
  open,
  expense,
  referenceDate,
  initialAmount,
  budgetId,
  periodStartDate,
  periodEndDate,
  onClose,
  onSubmit,
}: ExpenseFormModalProps) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const draftKey = budgetId ? `${DRAFT_KEY}:${budgetId}` : DRAFT_KEY;
  const [initialState] = useState(() =>
    resolveInitialExpenseState({
      expense,
      referenceDate,
      initialAmount,
      budgetId,
      periodStartDate,
      periodEndDate,
      draftKey,
    }),
  );
  const [draftRestored, setDraftRestored] = useState(initialState.draftRestored);
  const [preview, setPreview] = useState<{ amount: number; result: PreviewResult } | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [formRevision, setFormRevision] = useState(0);
  const previousDraftValues = useRef<string | null>(null);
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
    setError,
    setFocus,
    clearErrors,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<ExpenseValues>({
    resolver,
    mode: "onTouched",
    defaultValues: initialState.values,
  });

  const [watchedAmount, watchedOccurredOn, watchedCategory, watchedNote] = useWatch({
    control,
    name: ["amount", "occurredOn", "category", "note"],
  });

  useEffect(() => {
    if (!open || expense) {
      return;
    }
    const nextDraft = JSON.stringify({
      amount: watchedAmount,
      occurredOn: watchedOccurredOn,
      category: watchedCategory,
      note: watchedNote,
      budgetId,
    });
    if (previousDraftValues.current === null || previousDraftValues.current === nextDraft) {
      previousDraftValues.current = nextDraft;
      return;
    }
    previousDraftValues.current = nextDraft;
    const hasAmount = typeof watchedAmount === "number" && watchedAmount > 0;
    const hasNote = typeof watchedNote === "string" && watchedNote.trim() !== "";
    if (!hasAmount && !hasNote) {
      window.localStorage.removeItem(draftKey);
      return;
    }
    window.localStorage.setItem(draftKey, nextDraft);
  }, [open, expense, watchedAmount, watchedOccurredOn, watchedCategory, watchedNote, budgetId, draftKey]);

  const handleInlinePreview = async () => {
    const currentAmount = getValues("amount");
    if (typeof currentAmount !== "number" || !Number.isFinite(currentAmount) || currentAmount <= 0) {
      setPreview(null);
      setError("amount", { type: "manual", message: "Nominal harus lebih dari 0." });
      setFocus("amount");
      return;
    }
    clearErrors("amount");
    if (!budgetId) {
      setServerError("Pilih anggaran aktif terlebih dahulu.");
      return;
    }
    setPreviewLoading(true);
    setPreviewError(null);
    setServerError(null);
    try {
      const result = await previewExpense(budgetId, currentAmount, getValues("occurredOn") || referenceDate);
      setPreview({ amount: currentAmount, result });
    } catch (error) {
      setPreview(null);
      setPreviewError(getErrorMessage(error));
    } finally {
      setPreviewLoading(false);
    }
  };

  const submit = handleSubmit(
    async (values) => {
      setServerError(null);
      setPreview(null);
      try {
        await onSubmit({
          amount: values.amount,
          occurredOn: values.occurredOn,
          category: values.category,
          note: values.note.trim(),
          referenceDate: values.occurredOn,
        });
        if (!expense) {
          window.localStorage.removeItem(draftKey);
          setDraftRestored(false);
        }
        window.localStorage.setItem(LAST_CATEGORY_KEY, values.category);
      } catch (error) {
        setServerError(getErrorMessage(error));
      }
    },
    (formErrors) => {
      if (formErrors.amount) {
        setFocus("amount");
      }
    },
  );

  const handleDiscardDraft = () => {
    window.localStorage.removeItem(draftKey);
    setDraftRestored(false);
    setPreview(null);
    setPreviewError(null);
    reset({
      amount: undefined,
      occurredOn: clampDateToPeriod(referenceDate || todayLocalDate(), periodStartDate, periodEndDate),
      category: "Food",
      note: "",
    });
    setFormRevision((value) => value + 1);
  };

  const closeGuarded = () => {
    if (isEdit && isDirty) {
      setConfirmDiscard(true);
      return;
    }
    onClose();
  };

  return (
    <>
    <NeoModal
      open={open}
      title={isEdit ? "Ubah Pengeluaran" : "Catat Pengeluaran"}
      onClose={closeGuarded}
      maxWidth="sm"
      fullScreenOnMobile
      preventAccidentalClose={isEdit && isDirty}
      actions={
        <>
          <NeoButton tone="outline" onClick={closeGuarded} disabled={isSubmitting}>
            Batal
          </NeoButton>
          <NeoButton onClick={() => void submit()} disabled={isSubmitting}>
            {isSubmitting ? "Menyimpan..." : isEdit ? "Simpan Perubahan" : "Simpan Pengeluaran"}
          </NeoButton>
        </>
      }
    >
      <Box
        key={`expense-form-${formRevision}`}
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
        {draftRestored && !expense ? (
          <Box
            sx={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              gap: 1,
              flexWrap: "wrap",
              border: "2px dashed",
              borderColor: "text.primary",
              borderRadius: "12px",
              p: 1,
            }}
          >
            <Typography variant="body2" color="text.secondary">
              Draf sebelumnya dipulihkan.
            </Typography>
            <NeoButton
              type="button"
              tone="outline"
              size="small"
              onClick={handleDiscardDraft}
            >
              Buang draf
            </NeoButton>
          </Box>
        ) : null}
        <Controller
          control={control}
          name="amount"
          render={({ field }) => (
            <NeoCurrencyInput
              label="Nominal"
              name="amount"
              inputRef={field.ref}
              value={field.value}
              onValueChange={(value) => {
                field.onChange(value);
                clearErrors("amount");
                setPreview(null);
                setPreviewError(null);
              }}
              error={Boolean(errors.amount)}
              helperText={errors.amount?.message}
              required
              autoFocus
            />
          )}
        />
        {budgetId ? (
          <Box sx={{ display: "grid", gap: 1 }}>
            <Box>
              <NeoButton
                type="button"
                tone="outline"
                size="small"
                onClick={() => void handleInlinePreview()}
                disabled={previewLoading}
              >
                {previewLoading ? "Menghitung..." : "Pratinjau Dampak"}
              </NeoButton>
            </Box>
            {previewError ? (
              <Alert severity="error" role="alert">
                {previewError}
              </Alert>
            ) : null}
            {preview ? (
              <Box
                role="status"
                aria-live="polite"
                sx={{
                  border: "2px solid",
                  borderColor: "text.primary",
                  borderRadius: "12px",
                  p: 1.5,
                  backgroundColor: "background.default",
                  display: "grid",
                  gap: 0.5,
                }}
              >
                {preview.result.referenceDate !== todayLocalDate() ? (
                  <Typography variant="body2" sx={{ fontWeight: 800 }}>
                    Dampak pada tanggal {formatLongDate(preview.result.referenceDate)}
                  </Typography>
                ) : null}
                <Typography variant="body2" sx={{ fontWeight: 700 }}>
                  {preview.result.referenceDate === todayLocalDate()
                    ? "Sisa aman hari ini"
                    : `Sisa aman ${formatLongDate(preview.result.referenceDate)}`}
                  : {formatIDR(preview.result.before.safeToSpendToday)} →{" "}
                  {formatIDR(preview.result.after.safeToSpendToday)}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  Sisa anggaran: {formatIDR(preview.result.before.remainingBudget)} →{" "}
                  {formatIDR(preview.result.after.remainingBudget)}
                </Typography>
                {preview.result.nextActiveDay &&
                preview.result.nextActiveDay.allocationBefore !== preview.result.nextActiveDay.allocationAfter ? (
                  <Typography variant="body2" color="text.secondary">
                    Hari aktif berikutnya ({formatLongDate(preview.result.nextActiveDay.date)}):{" "}
                    {formatIDR(preview.result.nextActiveDay.allocationBefore)} →{" "}
                    {formatIDR(preview.result.nextActiveDay.allocationAfter)}
                  </Typography>
                ) : null}
                <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700 }}>
                  Belum tersimpan. Tekan Simpan Pengeluaran untuk mencatat {formatIDR(preview.amount)}.
                </Typography>
              </Box>
            ) : null}
          </Box>
        ) : null}
        <Box
          sx={{
            display: "grid",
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
                onValueChange={(value) => {
                  field.onChange(value);
                  setPreview(null);
                  setPreviewError(null);
                }}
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
    <DiscardChangesConfirm
      open={confirmDiscard}
      onCancel={() => setConfirmDiscard(false)}
      onConfirm={() => {
        setConfirmDiscard(false);
        onClose();
      }}
    />
    </>
  );
}
