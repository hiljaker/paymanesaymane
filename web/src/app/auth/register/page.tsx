"use client";

import { useEffect, useState } from "react";

import NextLink from "next/link";
import { useRouter } from "next/navigation";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import MuiButton from "@mui/material/Button";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

import { AuthShell } from "@/components/auth/AuthShell";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoPasswordField } from "@/components/common/NeoPasswordField";
import { loginUser, registerUser } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";
import { meQueryKey, useMe } from "@/lib/hooks/useMe";
import { resolveNextPath } from "@/lib/utils/authRedirect";

const registerSchema = z
  .object({
    email: z.string().trim().min(1, "Email wajib diisi.").email("Format email tidak valid."),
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

type RegisterValues = z.infer<typeof registerSchema>;

export default function RegisterPage() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const me = useMe();
  const [nextSearch, setNextSearch] = useState("");

  useEffect(() => {
    if (me.data) {
      router.replace(resolveNextPath(window.location.search));
    }
  }, [me.data, router]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (new URLSearchParams(window.location.search).get("next")) {
        setNextSearch(window.location.search);
      }
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);
  const [serverError, setServerError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: { email: "", password: "", confirmPassword: "" },
  });

  const mutation = useMutation({
    mutationFn: async (values: RegisterValues) => {
      await registerUser(values.email, values.password);
      return loginUser(values.email, values.password);
    },
    onSuccess: (result) => {
      queryClient.setQueryData(meQueryKey, result.user);
      router.replace(resolveNextPath(window.location.search));
    },
    onError: (error) => setServerError(getErrorMessage(error)),
  });

  if (me.data) {
    return (
      <AuthShell title="Kamu sudah masuk" description="Sesi aktif ditemukan. Membuka halaman berikutnya...">
        <NeoButton component={NextLink} href="/dashboard" fullWidth>
          Buka Beranda
        </NeoButton>
      </AuthShell>
    );
  }

  return (
    <AuthShell
      title="Buat akun PayManeSayMane"
      description="Gunakan email dan kata sandi minimal 12 karakter berisi huruf dan angka."
    >
      <Box component="form" noValidate onSubmit={handleSubmit((values) => mutation.mutate(values))} sx={{ display: "grid", gap: 2 }}>
        {serverError ? (
          <Alert severity="error" role="alert">
            {serverError}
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
          slotProps={{ formHelperText: { role: errors.email ? "alert" : undefined } }}
        />
        <NeoPasswordField
          label="Kata sandi"
          autoComplete="new-password"
          fullWidth
          {...register("password")}
          error={Boolean(errors.password)}
          helperText={errors.password?.message}
        />
        <NeoPasswordField
          label="Ulangi kata sandi"
          autoComplete="new-password"
          fullWidth
          {...register("confirmPassword")}
          error={Boolean(errors.confirmPassword)}
          helperText={errors.confirmPassword?.message}
        />
        <NeoButton type="submit" disabled={mutation.isPending} fullWidth>
          {mutation.isPending ? "Membuat akun..." : "Daftar"}
        </NeoButton>
      </Box>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 2.5 }}>
        Sudah punya akun?{" "}
        <MuiButton component={NextLink} href={`/auth/login${nextSearch}`} variant="text" size="small">
          Masuk
        </MuiButton>
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
        Dengan mendaftar, kamu memahami data disimpan untuk menjalankan aplikasi sesuai kebijakan privasi.
      </Typography>
      <NeoButton
        component={NextLink}
        href="/privacy"
        tone="ghost"
        size="small"
        sx={{ mt: 0.5, px: 0, minHeight: 44, justifyContent: "flex-start", textDecoration: "underline" }}
      >
        Baca kebijakan privasi
      </NeoButton>
    </AuthShell>
  );
}
