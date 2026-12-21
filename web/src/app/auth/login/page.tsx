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
import { loginUser } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";
import { meQueryKey, useMe } from "@/lib/hooks/useMe";
import { resolveNextPath } from "@/lib/utils/authRedirect";

const loginSchema = z.object({
  email: z.string().trim().min(1, "Email wajib diisi.").email("Format email tidak valid."),
  password: z.string().min(1, "Kata sandi wajib diisi."),
});

type LoginValues = z.infer<typeof loginSchema>;

export default function LoginPage() {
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
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  });

  const mutation = useMutation({
    mutationFn: (values: LoginValues) => loginUser(values.email, values.password),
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
    <AuthShell title="Masuk ke buku kasmu" description="Lanjutkan mencatat dan meninjau anggaran harian.">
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
          autoComplete="current-password"
          fullWidth
          {...register("password")}
          error={Boolean(errors.password)}
          helperText={errors.password?.message}
        />
        <NeoButton type="submit" disabled={mutation.isPending} fullWidth>
          {mutation.isPending ? "Memeriksa..." : "Masuk"}
        </NeoButton>
      </Box>
      <Box sx={{ mt: 2.5, display: "flex", flexDirection: "column", gap: 1 }}>
        <MuiButton
          component={NextLink}
          href="/auth/forgot-password"
          variant="text"
          size="small"
          sx={{ alignSelf: "flex-start", minHeight: 44, px: 0, justifyContent: "flex-start" }}
        >
          Lupa kata sandi?
        </MuiButton>
        <Typography variant="body2" color="text.secondary">
          Belum punya akun?{" "}
          <MuiButton component={NextLink} href={`/auth/register${nextSearch}`} variant="text" size="small">
            Daftar sekarang
          </MuiButton>
        </Typography>
      </Box>
    </AuthShell>
  );
}
