"use client";

import { useState } from "react";

import NextLink from "next/link";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import MuiButton from "@mui/material/Button";
import TextField from "@mui/material/TextField";

import { AuthShell } from "@/components/auth/AuthShell";
import { NeoButton } from "@/components/common/NeoButton";
import { requestPasswordReset } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";

const forgotSchema = z.object({
  email: z.string().trim().min(1, "Email wajib diisi.").email("Format email tidak valid."),
});

type ForgotValues = z.infer<typeof forgotSchema>;

export default function ForgotPasswordPage() {
  const [serverError, setServerError] = useState<string | null>(null);
  const [sentMessage, setSentMessage] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ForgotValues>({
    resolver: zodResolver(forgotSchema),
    defaultValues: { email: "" },
  });

  const mutation = useMutation({
    mutationFn: (values: ForgotValues) => requestPasswordReset(values.email),
    onSuccess: (result) => setSentMessage(result.message),
    onError: (error) => setServerError(getErrorMessage(error)),
  });

  return (
    <AuthShell
      title="Lupa kata sandi"
      description="Masukkan email akunmu. Jika email terdaftar, kami kirimkan tautan untuk membuat kata sandi baru."
    >
      <Box component="form" noValidate onSubmit={handleSubmit((values) => mutation.mutate(values))} sx={{ display: "grid", gap: 2 }}>
        {serverError ? (
          <Alert severity="error" role="alert">
            {serverError}
          </Alert>
        ) : null}
        {sentMessage ? (
          <Alert severity="success" role="status">
            {sentMessage}
          </Alert>
        ) : null}
        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          fullWidth
          {...register("email")}
          error={Boolean(errors.email)}
          helperText={errors.email?.message}
        />
        <NeoButton type="submit" disabled={mutation.isPending} fullWidth>
          {mutation.isPending ? "Mengirim..." : "Kirim Tautan Reset"}
        </NeoButton>
      </Box>
      <Box sx={{ mt: 2.5 }}>
        <MuiButton component={NextLink} href="/auth/login" variant="text" size="small">
          Kembali ke halaman masuk
        </MuiButton>
      </Box>
    </AuthShell>
  );
}
