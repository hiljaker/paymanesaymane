"use client";

import NextLink from "next/link";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { useMe } from "@/lib/hooks/useMe";
import { tokens } from "@/theme/tokens";

export function NotFoundView() {
  const { data: user } = useMe();
  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 640, mx: "auto", px: { xs: 2, sm: 3 }, py: { xs: 6, md: 10 } }}
    >
      <NeoCard tone="warm" sx={{ p: { xs: 3, sm: 5 }, boxShadow: tokens.shadows.xl }}>
        <Typography variant="overline" color="text.secondary">
          HALAMAN TIDAK DITEMUKAN
        </Typography>
        <Typography component="h1" variant="h2" sx={{ mt: 1 }}>
          Alamat ini tidak ada di bukumu.
        </Typography>
        <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5 }}>
          Periksa kembali tautan yang kamu buka, lalu kembali ke halaman utama atau buka Beranda untuk mulai dari
          ringkasan harian.
        </Typography>
        <Box sx={{ mt: 3, display: "flex", gap: 1.5, flexWrap: "wrap" }}>
          <NeoButton component={NextLink} href="/">
            Kembali ke Halaman Utama
          </NeoButton>
          {user ? (
            <NeoButton component={NextLink} href="/dashboard" tone="outline">
              Buka Beranda
            </NeoButton>
          ) : (
            <NeoButton component={NextLink} href="/auth/login" tone="outline">
              Masuk
            </NeoButton>
          )}
          <NeoButton component={NextLink} href="/privacy" tone="outline">
            Kebijakan Privasi
          </NeoButton>
        </Box>
      </NeoCard>
    </Box>
  );
}
