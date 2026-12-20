"use client";

import { Suspense, useState } from "react";

import NextLink from "next/link";
import { useSearchParams } from "next/navigation";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import MuiButton from "@mui/material/Button";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { AuthShell } from "@/components/auth/AuthShell";
import { NeoButton } from "@/components/common/NeoButton";
import { confirmPasswordReset } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";

const resetSchema = z
  .object({
    password: z
      .string()
      .min(12, "Kata sandi minimal 12 karakter.")
      .max(128, "Kata sandi maksimal 128 karakter.")
      .regex(/[A-Za-z]/, "Kata sandi harus memuat huruf.")
      .regex(/[0-9]/, "Kata sandi harus memuat angka."),
    confirmPassword: z.string().min(1, "Ulangi kata sandi."),
  })
  .refine((values) => values.password === values.confirmPassword, {
    message: "Ulangi kata sandi yang sama.",
    path: ["confirmPassword"],
  });

type ResetValues = z.infer<typeof resetSchema>;

function ResetPasswordForm() {
  const searchParams = useSearchParams();
  const token = searchParams.get("token") ?? "";
  const [serverError, setServerError] = useState<string | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ResetValues>({
    resolver: zodResolver(resetSchema),
    defaultValues: { password: "", confirmPassword: "" },
  });

  const mutation = useMutation({
    mutationFn: (values: ResetValues) => confirmPasswordReset(token, values.password),
    onSuccess: (result) => setSuccessMessage(result.message),
    onError: (error) => setServerError(getErrorMessage(error)),
  });

  if (!token) {
    return (
      <Alert severity="error" role="alert">
        Tautan reset tidak lengkap.{" "}
        <MuiButton component={NextLink} href="/auth/forgot-password" variant="text" size="small">
          Minta tautan baru
        </MuiButton>
      </Alert>
    );
  }

  if (successMessage) {
    return (
      <Box sx={{ display: "grid", gap: 2 }}>
        <Alert severity="success" role="status">
          {successMessage}
        </Alert>
        <NeoButton component={NextLink} href="/auth/login" fullWidth>
          Masuk dengan Kata Sandi Baru
        </NeoButton>
      </Box>
    );
  }

  return (
    <Box component="form" noValidate onSubmit={handleSubmit((values) => mutation.mutate(values))} sx={{ display: "grid", gap: 2 }}>
      {serverError ? (
        <Alert severity="error" role="alert">
          {serverError}
        </Alert>
      ) : null}
      <TextField
        label="Kata sandi baru"
        type="password"
        autoComplete="new-password"
        fullWidth
        {...register("password")}
        error={Boolean(errors.password)}
        helperText={errors.password?.message}
      />
      <TextField
        label="Ulangi kata sandi baru"
        type="password"
        autoComplete="new-password"
        fullWidth
        {...register("confirmPassword")}
        error={Boolean(errors.confirmPassword)}
        helperText={errors.confirmPassword?.message}
      />
      <NeoButton type="submit" disabled={mutation.isPending} fullWidth>
        {mutation.isPending ? "Menyimpan..." : "Simpan Kata Sandi Baru"}
      </NeoButton>
    </Box>
  );
}

export default function ResetPasswordPage() {
  return (
    <AuthShell title="Buat kata sandi baru" description="Tautan reset hanya berlaku sekali dan kedaluwarsa dalam 30 menit.">
      <Suspense fallback={<Typography variant="body2">Memuat...</Typography>}>
        <ResetPasswordForm />
      </Suspense>
    </AuthShell>
  );
}
