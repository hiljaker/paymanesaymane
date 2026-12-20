"use client";

import { useEffect, useState } from "react";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Checkbox from "@mui/material/Checkbox";
import FormControlLabel from "@mui/material/FormControlLabel";
import FormGroup from "@mui/material/FormGroup";
import MenuItem from "@mui/material/MenuItem";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCurrencyInput } from "@/components/common/NeoCurrencyInput";
import { NeoDateRangePicker, type DateRangePreset } from "@/components/common/NeoDateRangePicker";
import { NeoModal } from "@/components/common/NeoModal";
import { DiscardChangesConfirm } from "@/components/common/DiscardChangesConfirm";
import { getErrorMessage } from "@/lib/api/client";
import { inclusiveDayCount, monthEnd } from "@/lib/utils/dateRange";
import {
  ACTIVE_DAYS_LABELS,
  ALLOCATION_MODE_LABELS,
  DAY_LABELS,
  addDays,
  todayLocalDate,
} from "@/lib/utils/format";
import type { ActiveDays, AllocationMode, Budget, BudgetCreateInput } from "@/types/api";

const budgetSchema = z
  .object({
    name: z.string().trim().min(1, "Nama anggaran wajib diisi.").max(100, "Nama maksimal 100 karakter."),
    amount: z.custom<number>(
      (value) => typeof value === "number" && Number.isFinite(value) && value > 0,
      "Nominal anggaran harus lebih dari 0.",
    ),
    startDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal mulai tidak valid."),
    endDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal selesai tidak valid."),
    activeDaysType: z.enum(["EVERY_DAY", "WEEKDAYS", "WEEKENDS", "CUSTOM"]),
    customDays: z.array(z.number().int().min(1).max(7)),
    allocationMode: z.enum(["CARRY_FORWARD", "REBALANCE"]),
  })
  .superRefine((values, ctx) => {
    if (values.startDate > values.endDate) {
      ctx.addIssue({ code: "custom", path: ["endDate"], message: "Tanggal selesai harus sama atau setelah tanggal mulai." });
    } else {
      const dayCount = inclusiveDayCount(values.startDate, values.endDate);
      if (dayCount !== null && dayCount > 366) {
        ctx.addIssue({ code: "custom", path: ["endDate"], message: "Periode anggaran maksimal 366 hari." });
      }
    }
    if (values.activeDaysType === "CUSTOM" && values.customDays.length === 0) {
      ctx.addIssue({ code: "custom", path: ["customDays"], message: "Pilih minimal satu hari aktif." });
    }
  });

const BUDGET_PRESETS = [
  { id: "30d", label: "30 Hari", durationDays: 29, activeDaysType: "EVERY_DAY", allocationMode: "CARRY_FORWARD" },
  { id: "weekly", label: "Mingguan", durationDays: 6, activeDaysType: "EVERY_DAY", allocationMode: "REBALANCE" },
  { id: "weekdays", label: "Hari Kerja", durationDays: 29, activeDaysType: "WEEKDAYS", allocationMode: "CARRY_FORWARD" },
] as const;

const BUDGET_RANGE_PRESETS: readonly DateRangePreset[] = [
  { label: "7 hari", resolve: (today) => ({ start: today, end: addDays(today, 6) }) },
  { label: "30 hari", resolve: (today) => ({ start: today, end: addDays(today, 29) }) },
  { label: "Akhir bulan", resolve: (today) => ({ start: today, end: monthEnd(today) }) },
];

type BudgetValues = z.infer<typeof budgetSchema>;

interface BudgetFormModalProps {
  open: boolean;
  budget?: Budget | null;
  onClose: () => void;
  onSubmit: (input: BudgetCreateInput) => Promise<void>;
}

export function BudgetFormModal({ open, budget, onClose, onSubmit }: BudgetFormModalProps) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const [appliedTemplate, setAppliedTemplate] = useState<string | null>(null);
  const isEdit = Boolean(budget);
  const {
    control,
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<BudgetValues>({
    resolver: zodResolver(budgetSchema),
    mode: "onTouched",
    defaultValues: {
      name: "",
      amount: 3_000_000,
      startDate: todayLocalDate(),
      endDate: addDays(todayLocalDate(), 29),
      activeDaysType: "EVERY_DAY",
      customDays: [],
      allocationMode: "CARRY_FORWARD",
    },
  });

  useEffect(() => {
    if (!open) {
      return;
    }
    setServerError(null);
    setAppliedTemplate(budget ? null : "30d");
    if (budget) {
      reset({
        name: budget.name,
        amount: budget.amount,
        startDate: budget.startDate,
        endDate: budget.endDate,
        activeDaysType: budget.activeDays.type,
        customDays: budget.activeDays.custom ?? [],
        allocationMode: budget.allocationMode,
      });
      return;
    }
    const today = todayLocalDate();
    reset({
      name: "",
      amount: 3_000_000,
      startDate: today,
      endDate: addDays(today, 29),
      activeDaysType: "EVERY_DAY",
      customDays: [],
      allocationMode: "CARRY_FORWARD",
    });
  }, [open, budget, reset]);

  const activeDaysType = watch("activeDaysType");

  const applyPreset = (preset: (typeof BUDGET_PRESETS)[number]) => {
    const today = todayLocalDate();
    setAppliedTemplate(preset.id);
    setValue("startDate", today, { shouldValidate: true, shouldDirty: true });
    setValue("endDate", addDays(today, preset.durationDays), { shouldValidate: true, shouldDirty: true });
    setValue("activeDaysType", preset.activeDaysType, { shouldValidate: true, shouldDirty: true });
    setValue("customDays", [], { shouldValidate: true, shouldDirty: true });
    setValue("allocationMode", preset.allocationMode, { shouldValidate: true, shouldDirty: true });
  };

  const submit = handleSubmit(async (values) => {
    setServerError(null);
    const activeDays: ActiveDays = { type: values.activeDaysType };
    if (values.activeDaysType === "CUSTOM") {
      activeDays.custom = [...values.customDays].sort((a, b) => a - b);
    }
    try {
      await onSubmit({
        name: values.name.trim(),
        amount: values.amount,
        startDate: values.startDate,
        endDate: values.endDate,
        activeDays,
        allocationMode: values.allocationMode as AllocationMode,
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
      title={isEdit ? "Ubah Anggaran" : "Buat Anggaran"}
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
            {isSubmitting ? "Menyimpan..." : isEdit ? "Simpan Perubahan" : "Buat Anggaran"}
          </NeoButton>
        </>
      }
    >
      <Box
        component="form"
        noValidate
        onSubmit={submit}
        sx={{ display: "grid", gridTemplateColumns: "minmax(0, 1fr)", gap: 2 }}
      >
        {serverError ? (
          <Alert severity="error" role="alert">
            {serverError}
          </Alert>
        ) : null}
        {!isEdit ? (
          <Box sx={{ minWidth: 0 }}>
            <Typography variant="overline" color="text.secondary" component="p" sx={{ mb: 0.75 }}>
              Template awal
            </Typography>
            <Box
              sx={{
                display: "flex",
                gap: 1,
                flexWrap: "wrap",
                minWidth: 0,
                maxWidth: "100%",
              }}
            >
              {BUDGET_PRESETS.map((preset) => (
                <NeoButton
                  key={preset.id}
                  tone={appliedTemplate === preset.id ? "primary" : "outline"}
                  size="small"
                  aria-pressed={appliedTemplate === preset.id}
                  onClick={() => applyPreset(preset)}
                  sx={{ flexShrink: 0, whiteSpace: "nowrap" }}
                >
                  {preset.label}
                </NeoButton>
              ))}
            </Box>
          </Box>
        ) : null}
        <TextField
          label="Nama anggaran"
          {...register("name")}
          error={Boolean(errors.name)}
          helperText={errors.name?.message ?? (isEdit ? undefined : "Misalnya: Dana Bulanan Desember.")}
          slotProps={{ formHelperText: { role: errors.name ? "alert" : undefined } }}
        />
        <Controller
          control={control}
          name="startDate"
          render={({ field: startField }) => (
            <Controller
              control={control}
              name="endDate"
              render={({ field: endField }) => (
                <NeoDateRangePicker
                  labelStart="Tanggal mulai"
                  labelEnd="Tanggal selesai"
                  value={{ start: startField.value, end: endField.value }}
                  onChange={(range) => {
                    startField.onChange(range.start);
                    endField.onChange(range.end);
                  }}
                  error={Boolean(errors.startDate || errors.endDate)}
                  helperText={
                    errors.startDate?.message ??
                    errors.endDate?.message ??
                    "Periode inklusif, maksimal 366 hari. Hari tidak aktif tetap boleh punya pengeluaran."
                  }
                  required
                  presets={BUDGET_RANGE_PRESETS}
                />
              )}
            />
          )}
        />
        <Controller
          control={control}
          name="amount"
          render={({ field }) => (
            <NeoCurrencyInput
              label="Total anggaran"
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
          name="activeDaysType"
          render={({ field }) => (
            <TextField
              select
              label="Hari aktif"
              {...field}
              error={Boolean(errors.activeDaysType)}
              helperText={errors.activeDaysType?.message}
              slotProps={{ formHelperText: { role: errors.activeDaysType ? "alert" : undefined } }}
            >
              {Object.entries(ACTIVE_DAYS_LABELS).map(([value, label]) => (
                <MenuItem key={value} value={value}>
                  {label}
                </MenuItem>
              ))}
            </TextField>
          )}
        />
        {activeDaysType === "CUSTOM" ? (
          <Controller
            control={control}
            name="customDays"
            render={({ field }) => (
              <Box>
                <Typography variant="overline" color="text.secondary" component="p" sx={{ mb: 0.5 }}>
                  Pilih hari aktif
                </Typography>
                <FormGroup row>
                  {[1, 2, 3, 4, 5, 6, 7].map((day) => (
                    <FormControlLabel
                      key={day}
                      control={
                        <Checkbox
                          checked={field.value.includes(day)}
                          onChange={(event) => {
                            const next = event.target.checked
                              ? [...field.value, day]
                              : field.value.filter((value) => value !== day);
                            field.onChange(next.sort((a, b) => a - b));
                          }}
                        />
                      }
                      label={DAY_LABELS[day]}
                    />
                  ))}
                </FormGroup>
                {errors.customDays ? (
                  <Typography variant="body2" color="error" role="alert">
                    {errors.customDays.message}
                  </Typography>
                ) : null}
              </Box>
            )}
          />
        ) : null}
        <Controller
          control={control}
          name="allocationMode"
          render={({ field }) => (
            <TextField
              select
              label="Mode alokasi"
              {...field}
              error={Boolean(errors.allocationMode)}
              helperText={
                errors.allocationMode?.message ??
                "Bawa sisa: jatah yang tidak dipakai dibawa ke hari aktif berikutnya. Bagi ulang: sisa anggaran dibagi ke hari aktif tersisa. Bisa diubah selama periode terbuka."
              }
            >
              {Object.entries(ALLOCATION_MODE_LABELS).map(([value, label]) => (
                <MenuItem key={value} value={value}>
                  {label}
                </MenuItem>
              ))}
            </TextField>
          )}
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
