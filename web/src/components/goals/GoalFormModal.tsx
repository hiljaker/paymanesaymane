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
import { budgetOptionLabel, isBudgetOpenForUse } from "@/lib/utils/budget";
import { addDays, todayLocalDate } from "@/lib/utils/format";
import type { Budget, Goal, GoalCreateInput } from "@/types/api";

const schema = z.object({
  name: z.string().trim().min(1, "Nama target wajib diisi.").max(100, "Nama maksimal 100 karakter."),
  targetAmount: z.custom<number>(
    (value) => typeof value === "number" && Number.isFinite(value) && value > 0,
    "Target nominal harus lebih dari 0.",
  ),
  targetDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal target tidak valid."),
  contributionPerPeriod: z.number().min(0, "Setoran tidak boleh negatif.").optional(),
  budgetId: z.string(),
});

type FormValues = z.infer<typeof schema>;

interface GoalFormModalProps {
  open: boolean;
  goal?: Goal | null;
  budgets: Budget[];
  onClose: () => void;
  onSubmit: (input: GoalCreateInput) => Promise<void>;
}

export function GoalFormModal({ open, goal, budgets, onClose, onSubmit }: GoalFormModalProps) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const isEdit = Boolean(goal);
  const todayDate = todayLocalDate();
  const selectableBudgets = budgets.filter((budget) => isBudgetOpenForUse(budget, todayDate));
  const currentBudget = goal?.budgetId ? budgets.find((budget) => budget.id === goal.budgetId) ?? null : null;
  const budgetOptions =
    currentBudget && !selectableBudgets.some((budget) => budget.id === currentBudget.id)
      ? [currentBudget, ...selectableBudgets]
      : selectableBudgets;
  const {
    control,
    register,
    handleSubmit,
    reset,
    watch,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    mode: "onTouched",
    defaultValues: {
      name: "",
      targetAmount: undefined,
      targetDate: addDays(todayLocalDate(), 90),
      contributionPerPeriod: undefined,
      budgetId: "",
    },
  });

  useEffect(() => {
    if (!open) {
      return;
    }
    setServerError(null);
    if (goal) {
      reset({
        name: goal.name,
        targetAmount: goal.targetAmount,
        targetDate: goal.targetDate,
        contributionPerPeriod: goal.contributionPerPeriod > 0 ? goal.contributionPerPeriod : undefined,
        budgetId: goal.budgetId ?? "",
      });
      return;
    }
    reset({
      name: "",
      targetAmount: undefined,
      targetDate: addDays(todayLocalDate(), 90),
      contributionPerPeriod: undefined,
      budgetId: "",
    });
  }, [open, goal, reset]);

  const selectedBudgetId = watch("budgetId");

  const submit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      await onSubmit({
        name: values.name.trim(),
        targetAmount: values.targetAmount,
        targetDate: values.targetDate,
        contributionPerPeriod: values.contributionPerPeriod ?? 0,
        budgetId: values.budgetId === "" ? null : values.budgetId,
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
      title={isEdit ? "Ubah Target" : "Buat Target"}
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
            {isSubmitting ? "Menyimpan..." : isEdit ? "Simpan Perubahan" : "Simpan Target"}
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
        <TextField
          label="Nama target"
          {...register("name")}
          error={Boolean(errors.name)}
          helperText={errors.name?.message ?? "Misalnya: Dana Darurat, Liburan akhir tahun."}
          slotProps={{ formHelperText: { role: errors.name ? "alert" : undefined } }}
          required
        />
        <Controller
          control={control}
          name="targetAmount"
          render={({ field }) => (
            <NeoCurrencyInput
              label="Target nominal"
              name="targetAmount"
              inputRef={field.ref}
              value={field.value}
              onValueChange={field.onChange}
              error={Boolean(errors.targetAmount)}
              helperText={errors.targetAmount?.message}
              required
            />
          )}
        />
        <Box sx={{ display: "grid", gap: 2 }}>
          <Controller
            control={control}
            name="targetDate"
            render={({ field }) => (
              <NeoDatePicker
                label="Tanggal target"
                name="targetDate"
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(errors.targetDate)}
                helperText={errors.targetDate?.message}
                required
              />
            )}
          />
          <Controller
            control={control}
            name="contributionPerPeriod"
            render={({ field }) => (
              <NeoCurrencyInput
                label="Setoran per periode (opsional)"
                name="contributionPerPeriod"
                inputRef={field.ref}
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(errors.contributionPerPeriod)}
                helperText={errors.contributionPerPeriod?.message ?? "Kosongkan bila tidak ingin menyisihkan setoran rutin."}
              />
            )}
          />
        </Box>
        <Controller
          control={control}
          name="budgetId"
          render={({ field }) => (
            <TextField
              select
              label="Anggaran terkait (opsional)"
              {...field}
              slotProps={{ select: { displayEmpty: true }, inputLabel: { shrink: true } }}
              error={Boolean(errors.budgetId)}
              helperText={
                errors.budgetId?.message ??
                (selectedBudgetId
                  ? "Setoran per periode akan mengurangi dana yang bisa dibelanjakan pada anggaran ini."
                  : "Target tanpa anggaran tidak mengubah cadangan anggaran.")
              }
            >
              <MenuItem value="">Tanpa anggaran</MenuItem>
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
        <Typography variant="body2" color="text.secondary">
          Target tidak membuat pengeluaran. Uang yang disisihkan hanya dicatat sebagai setoran dan tidak muncul di daftar
          pengeluaran.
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
