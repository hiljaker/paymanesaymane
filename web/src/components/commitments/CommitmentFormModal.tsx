"use client";

import { useEffect, useState } from "react";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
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
import { getErrorMessage } from "@/lib/api/client";
import { budgetOptionLabel, isBudgetOpenForUse, pickOpenBudget } from "@/lib/utils/budget";
import { EXPENSE_CATEGORIES, FREQUENCY_LABELS, categoryLabel, todayLocalDate } from "@/lib/utils/format";
import type { Budget, PlannedItem, PlannedItemCreateInput } from "@/types/api";

const schema = z
  .object({
    direction: z.enum(["expense", "income"]),
    budgetId: z.string(),
    name: z.string().trim().min(1, "Nama komitmen wajib diisi.").max(100, "Nama maksimal 100 karakter."),
    amount: z.custom<number>(
      (value) => typeof value === "number" && Number.isFinite(value) && value > 0,
      "Nominal harus lebih dari 0.",
    ),
    category: z.enum(EXPENSE_CATEGORIES),
    note: z.string().max(200, "Catatan maksimal 200 karakter."),
    frequency: z.enum(["FIXED", "WEEKLY", "MONTHLY", "YEARLY"]),
    interval: z.number({ error: "Interval wajib diisi." }).int("Interval harus bilangan bulat.").min(1, "Interval minimal 1.").max(120, "Interval maksimal 120."),
    startDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal mulai tidak valid."),
    endDate: z.string(),
  })
  .superRefine((values, ctx) => {
    if (values.direction === "expense" && values.budgetId.trim() === "") {
      ctx.addIssue({ code: "custom", path: ["budgetId"], message: "Anggaran wajib dipilih untuk tagihan." });
    }
    if (values.endDate.trim() !== "") {
      if (!/^\d{4}-\d{2}-\d{2}$/.test(values.endDate)) {
        ctx.addIssue({ code: "custom", path: ["endDate"], message: "Tanggal selesai tidak valid." });
      } else if (values.endDate < values.startDate) {
        ctx.addIssue({ code: "custom", path: ["endDate"], message: "Tanggal selesai harus sama atau setelah tanggal mulai." });
      }
    }
  });

type FormValues = z.infer<typeof schema>;

interface CommitmentFormModalProps {
  open: boolean;
  item?: PlannedItem | null;
  budgets: Budget[];
  defaultBudgetId?: string;
  onClose: () => void;
  onSubmit: (input: PlannedItemCreateInput) => Promise<void>;
}

export function CommitmentFormModal({
  open,
  item,
  budgets,
  defaultBudgetId,
  onClose,
  onSubmit,
}: CommitmentFormModalProps) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const [showOptional, setShowOptional] = useState(false);
  const isEdit = Boolean(item);
  const todayDate = todayLocalDate();
  const selectableBudgets = budgets.filter((budget) => isBudgetOpenForUse(budget, todayDate));
  const currentBudget = item?.budgetId ? budgets.find((budget) => budget.id === item.budgetId) ?? null : null;
  const budgetOptions =
    currentBudget && !selectableBudgets.some((budget) => budget.id === currentBudget.id)
      ? [currentBudget, ...selectableBudgets]
      : selectableBudgets;
  const preferredExpenseBudget = pickOpenBudget(budgets, todayDate, {
    preferredId: defaultBudgetId,
    preferRunning: true,
  });
  const {
    control,
    register,
    handleSubmit,
    getValues,
    reset,
    setValue,
    watch,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    mode: "onTouched",
    defaultValues: {
      direction: preferredExpenseBudget ? "expense" : "income",
      budgetId: preferredExpenseBudget?.id ?? "",
      name: "",
      amount: undefined,
      category: "Bills",
      note: "",
      frequency: "MONTHLY",
      interval: 1,
      startDate: todayLocalDate(),
      endDate: "",
    },
  });

  useEffect(() => {
    if (!open) {
      return;
    }
    setServerError(null);
    setShowOptional(Boolean(item?.note || item?.endDate));
    if (item) {
      reset({
        direction: item.direction,
        budgetId: item.budgetId ?? "",
        name: item.name,
        amount: item.amount,
        category: item.category,
        note: item.note,
        frequency: item.frequency,
        interval: item.interval,
        startDate: item.startDate,
        endDate: item.endDate ?? "",
      });
      return;
    }
    const preferredBudget = pickOpenBudget(budgets, todayDate, {
      preferredId: defaultBudgetId,
      preferRunning: true,
    });
    reset({
      direction: preferredBudget ? "expense" : "income",
      budgetId: preferredBudget?.id ?? "",
      name: "",
      amount: undefined,
      category: "Bills",
      note: "",
      frequency: "MONTHLY",
      interval: 1,
      startDate: todayLocalDate(),
      endDate: "",
    });
  }, [open, item, defaultBudgetId, budgets, reset, todayDate]);

  const direction = watch("direction");
  const frequency = watch("frequency");
  const startDate = watch("startDate");
  const intervalUnit =
    frequency === "WEEKLY" ? "minggu" : frequency === "MONTHLY" ? "bulan" : frequency === "YEARLY" ? "tahun" : "periode";

  useEffect(() => {
    const endDate = getValues("endDate");
    if (endDate && startDate && endDate < startDate) {
      setValue("endDate", startDate, { shouldValidate: true, shouldDirty: true });
    }
  }, [startDate, getValues, setValue]);

  const submit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      await onSubmit({
        direction: values.direction,
        budgetId: values.direction === "expense" ? values.budgetId : null,
        name: values.name.trim(),
        amount: values.amount,
        category: values.direction === "income" ? "Other" : values.category,
        note: values.note.trim(),
        frequency: values.frequency,
        interval: values.frequency === "FIXED" ? 1 : values.interval,
        startDate: values.startDate,
        endDate: values.endDate.trim() === "" ? null : values.endDate,
      });
    } catch (error) {
      setServerError(getErrorMessage(error));
    }
  });

  const closeGuarded = () => {
    if (isDirty) {
      setConfirmDiscard(true);
      return;
    }
    onClose();
  };

  return (
    <>
    <NeoModal
      open={open}
      title={isEdit ? "Ubah Komitmen" : "Tambah Komitmen"}
      onClose={closeGuarded}
      maxWidth="sm"
      fullScreenOnMobile
      preventAccidentalClose={isDirty}
      actions={
        <>
          <NeoButton tone="outline" onClick={closeGuarded} disabled={isSubmitting}>
            Batal
          </NeoButton>
          <NeoButton onClick={() => void submit()} disabled={isSubmitting}>
            {isSubmitting ? "Menyimpan..." : isEdit ? "Simpan Perubahan" : "Simpan Komitmen"}
          </NeoButton>
        </>
      }
    >
      <Box component="form" noValidate onSubmit={submit} sx={{ display: "grid", gap: 2 }}>
        {serverError ? (
          <Alert severity="error" role="alert">
            {serverError}
          </Alert>
        ) : null}
        <Typography variant="overline" color="text.secondary" component="p">
          Jenis & nominal
        </Typography>
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" }, gap: 2 }}>
          <Controller
            control={control}
            name="direction"
            render={({ field }) => (
              <TextField
                select
                label="Jenis"
                {...field}
                error={Boolean(errors.direction)}
                helperText={
                  errors.direction?.message ??
                  (selectableBudgets.length === 0
                    ? "Belum ada anggaran aktif; pemasukan tetap bisa dicatat."
                    : "Pengeluaran rutin mengurangi anggaran; pemasukan hanya informasi.")
                }
              >
                <MenuItem value="expense" disabled={!isEdit && selectableBudgets.length === 0}>
                  Pengeluaran rutin
                </MenuItem>
                <MenuItem value="income">Pemasukan</MenuItem>
              </TextField>
            )}
          />
          <Controller
            control={control}
            name="budgetId"
            render={({ field }) => (
              <TextField
                select
                label="Anggaran terkait"
                {...field}
                value={direction === "income" ? "" : field.value}
                disabled={direction === "income"}
                error={Boolean(errors.budgetId)}
                helperText={
                  direction === "income"
                    ? "Pemasukan tidak terikat anggaran."
                    : (errors.budgetId?.message ??
                        (currentBudget && !isBudgetOpenForUse(currentBudget, todayDate)
                          ? "Anggaran terkait sudah ditutup atau berakhir. Pilih anggaran aktif."
                          : "Pilih anggaran yang akan dicadangkan."))
                }
              >
                {budgetOptions.map((budget) => (
                  <MenuItem
                    key={budget.id}
                    value={budget.id}
                    disabled={!isBudgetOpenForUse(budget, todayDate)}
                  >
                    {budgetOptionLabel(budget, todayDate)}
                  </MenuItem>
                ))}
              </TextField>
            )}
          />
        </Box>
        <TextField
          label="Nama komitmen"
          {...register("name")}
          error={Boolean(errors.name)}
          helperText={errors.name?.message ?? "Misalnya: Internet rumah, Gaji freelance."}
          required
        />
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" }, gap: 2 }}>
          <Controller
            control={control}
            name="amount"
            render={({ field }) => (
              <NeoCurrencyInput
                label="Nominal"
                name="amount"
                inputRef={field.ref}
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(errors.amount)}
                helperText={errors.amount?.message}
                required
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
                disabled={direction === "income"}
                error={Boolean(errors.category)}
                helperText={errors.category?.message ?? (direction === "income" ? "Kategori diabaikan untuk pemasukan." : undefined)}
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
        <Typography variant="overline" color="text.secondary" component="p">
          Jadwal
        </Typography>
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" }, gap: 2 }}>
          <Controller
            control={control}
            name="frequency"
            render={({ field }) => (
              <TextField select label="Frekuensi" {...field} error={Boolean(errors.frequency)} helperText={errors.frequency?.message}>
                {Object.entries(FREQUENCY_LABELS).map(([value, label]) => (
                  <MenuItem key={value} value={value}>
                    {label}
                  </MenuItem>
                ))}
              </TextField>
            )}
          />
          <TextField
            label="Interval"
            type="number"
            disabled={frequency === "FIXED"}
            {...register("interval", { valueAsNumber: true })}
            error={Boolean(errors.interval)}
            helperText={
              errors.interval?.message ??
              (frequency === "FIXED"
                ? "Jadwal sekali tidak memakai interval."
                : `Ulangi setiap berapa ${intervalUnit} (1-120).`)
            }
          />
        </Box>
        <Controller
          control={control}
          name="startDate"
          render={({ field }) => (
            <NeoDatePicker
              label="Tanggal mulai"
              name="startDate"
              value={field.value}
              onValueChange={field.onChange}
              error={Boolean(errors.startDate)}
              helperText={errors.startDate?.message}
              required
            />
          )}
        />
        <Box>
          <NeoButton
            type="button"
            tone="outline"
            size="small"
            aria-expanded={showOptional}
            aria-controls="commitment-optional"
            onClick={() => setShowOptional((value) => !value)}
          >
            {showOptional ? "Sembunyikan opsi lanjutan" : "Opsi lanjutan (catatan, tanggal selesai)"}
          </NeoButton>
        </Box>
        {showOptional ? (
          <Box id="commitment-optional" sx={{ display: "grid", gap: 2 }}>
            <TextField
              label="Catatan (opsional)"
              {...register("note")}
              error={Boolean(errors.note)}
              helperText={errors.note?.message ?? "Maksimal 200 karakter."}
            />
            <Controller
              control={control}
              name="endDate"
              render={({ field }) => (
                <NeoDatePicker
                  label="Tanggal selesai (opsional)"
                  name="endDate"
                  value={field.value}
                  onValueChange={field.onChange}
                  min={startDate || undefined}
                  error={Boolean(errors.endDate)}
                  helperText={errors.endDate?.message ?? "Kosongkan bila tanpa batas akhir."}
                />
              )}
            />
          </Box>
        ) : null}
        <Typography variant="body2" color="text.secondary">
          Jadwal tagihan atau pemasukan diturunkan otomatis dari tanggal mulai. Tanggal 31 di bulan pendek mengikuti hari terakhir bulan.
        </Typography>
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
