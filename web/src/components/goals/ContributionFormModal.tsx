"use client";

import { useState } from "react";

import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCurrencyInput } from "@/components/common/NeoCurrencyInput";
import { NeoDatePicker } from "@/components/common/NeoDatePicker";
import { NeoModal } from "@/components/common/NeoModal";
import { DiscardChangesConfirm } from "@/components/common/DiscardChangesConfirm";
import { getErrorMessage } from "@/lib/api/client";
import { formatIDR, suggestedMonthlyContribution } from "@/lib/utils/format";
import type { Goal } from "@/types/api";

const schema = z.object({
  amount: z.custom<number>(
    (value) => typeof value === "number" && Number.isFinite(value) && value > 0,
    "Jumlah setoran harus lebih dari 0.",
  ),
  occurredOn: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Tanggal setoran tidak valid."),
  note: z.string().max(200, "Catatan maksimal 200 karakter."),
});

type FormValues = z.infer<typeof schema>;

interface ContributionInput {
  amount: number;
  occurredOn: string;
  note: string;
  referenceDate: string;
}

interface ContributionFormModalProps {
  open: boolean;
  goal: Goal | null;
  referenceDate: string;
  onClose: () => void;
  onSubmit: (input: ContributionInput, idempotencyKey: string) => Promise<void>;
}

function newIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `goal-${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function ContributionContent({
  goal,
  referenceDate,
  onClose,
  onSubmit,
}: Omit<ContributionFormModalProps, "open" | "goal"> & { goal: Goal }) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  const [idempotencyKey] = useState(newIdempotencyKey);
  const suggestion = suggestedMonthlyContribution(
    goal.progress.remainingAmount,
    goal.targetDate,
    referenceDate,
  );
  const {
    control,
    register,
    handleSubmit,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    mode: "onTouched",
    defaultValues: {
      amount: suggestion > 0 ? suggestion : undefined,
      occurredOn: referenceDate,
      note: "",
    },
  });

  const submit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      await onSubmit(
        {
          amount: values.amount,
          occurredOn: values.occurredOn,
          note: values.note.trim(),
          referenceDate,
        },
        idempotencyKey,
      );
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
      open
      title={`Catat Setoran — ${goal.name}`}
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
            {isSubmitting ? "Menyimpan..." : "Simpan Setoran"}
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
        <Typography variant="body2" color="text.secondary">
          Sisa target {formatIDR(goal.progress.remainingAmount)}.
          {suggestion > 0
            ? ` Saran setoran bulanan ${formatIDR(suggestion)} sudah diisi dan bisa diubah.`
            : " Target sudah tercapai."}
        </Typography>
        <Controller
          control={control}
          name="amount"
          render={({ field }) => (
            <NeoCurrencyInput
              label="Jumlah setoran"
              name="amount"
              inputRef={field.ref}
              value={field.value}
              onValueChange={field.onChange}
              error={Boolean(errors.amount)}
              helperText={errors.amount?.message}
              required
              autoFocus
            />
          )}
        />
        <Controller
          control={control}
          name="occurredOn"
          render={({ field }) => (
            <NeoDatePicker
              label="Tanggal setoran"
              name="occurredOn"
              value={field.value}
              onValueChange={field.onChange}
              max={referenceDate}
              error={Boolean(errors.occurredOn)}
              helperText={errors.occurredOn?.message}
              required
            />
          )}
        />
        <TextField
          label="Catatan (opsional)"
          multiline
          minRows={2}
          {...register("note")}
          error={Boolean(errors.note)}
          helperText={errors.note?.message ?? "Maksimal 200 karakter."}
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

export function ContributionFormModal({ open, goal, ...props }: ContributionFormModalProps) {
  if (!open || !goal) {
    return null;
  }
  return <ContributionContent goal={goal} {...props} />;
}
