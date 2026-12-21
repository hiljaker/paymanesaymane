"use client";

import NextLink from "next/link";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { useMe } from "@/lib/hooks/useMe";
import { formatIDR } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const differentiators = [
  {
    number: "01",
    title: "Komitmen dihitung lebih dulu.",
    body: "Tagihan berulang dan target tabungan mengurangi dana yang bisa dibagi sebelum angka harian dihitung. Saat kamu menandai komitmen dibayar, cadangannya berubah menjadi pengeluaran aktual tanpa hitung ganda.",
  },
  {
    number: "02",
    title: "Lihat konsekuensi sebelum belanja.",
    body: "Masukkan nominal yang ingin dibelanjakan dan lihat dampaknya ke jatah hari ini serta hari aktif berikutnya. Kalau sudah yakin, catat sebagai pengeluaran; kalau tidak, tutup tanpa jejak.",
  },
  {
    number: "03",
    title: "Ritme meninjau, bukan lomba.",
    body: "Tutup Buku harian, strip tujuh hari, rapor mingguan, dan stiker milestone. Tidak ada leaderboard, poin, atau hadiah karena pengeluaran rendah; yang dirayakan adalah kebiasaan meninjau uang sendiri.",
  },
];

const sampleTimeline = [
  { day: "Sen", allocation: 33_334, isToday: true, spent: 30_000 },
  { day: "Sel", allocation: 36_667, isToday: false, spent: 0 },
  { day: "Rab", allocation: 33_333, isToday: false, spent: 0 },
];

export default function LandingPage() {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const warmSurface = isDark ? tokens.colors.warm.dark : tokens.colors.warm.light;
  const warmInk = isDark ? theme.palette.text.primary : ON_COLOR_INK;
  const { data: user } = useMe();

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 4, md: 7 }, pb: 4 }}
    >
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "1fr", md: "1.08fr 0.92fr" },
          gap: { xs: 4, md: 6 },
          alignItems: "center",
        }}
      >
        <Box>
          <Box
            component="span"
            sx={{
              display: "inline-block",
              backgroundColor: "#000000",
              color: "#FFFFFF",
              px: 1.5,
              py: 0.5,
              borderRadius: "9999px",
              fontWeight: 800,
              fontSize: "0.72rem",
              letterSpacing: "0.06em",
              boxShadow: tokens.shadows.sm,
            }}
          >
            ANGGARAN HARIAN ANTI-BONCOS
          </Box>
          <Typography component="h1" variant="h1" sx={{ mt: 2.5 }}>
            Atur uangmu. Kami hitungkan{" "}
            <Box
              component="span"
              sx={{
                display: "inline-block",
                backgroundColor: isDark ? tokens.colors.yellow.dark : tokens.colors.yellow.light,
                color: ON_COLOR_INK,
                border: "2.5px solid #000000",
                borderRadius: "12px",
                boxShadow: tokens.shadows.lg,
                px: 1.25,
                transform: "rotate(-1.2deg)",
              }}
            >
              sisa aman hari ini
            </Box>{" "}
            setiap hari.
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 3, maxWidth: 580 }}>
            PayManeSayMane membagi anggaran ke hari-hari aktif, mengurangi komitmen mendatang dan setoran target lebih
            dulu, lalu menghitung ulang setiap kali kamu mencatat pengeluaran. Satu angka: sisa aman hari ini.
          </Typography>
          <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap", mt: 4 }}>
            <NeoButton component={NextLink} href={user ? "/dashboard" : "/auth/register"} size="large">
              {user ? "Buka Beranda" : "Mulai Anggaran Pertama"}
            </NeoButton>
            {!user ? (
              <NeoButton
                component={NextLink}
                href="/auth/login"
                tone="outline"
                size="large"
                sx={{ "@media (max-width: 340px)": { display: "none" } }}
              >
                Masuk
              </NeoButton>
            ) : null}
          </Box>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
            Nominal Rupiah utuh, tanpa integrasi rekening bank. Datamu bisa diekspor dan dihapus kapan saja.
          </Typography>
        </Box>

        <Box
          component="aside"
          aria-label="Contoh tampilan kartu aman dibelanjakan hari ini dengan data sintetis"
          sx={{
            backgroundColor: theme.palette.primary.main,
            color: ON_COLOR_INK,
            border: "2.5px solid #000000",
            borderRadius: "16px",
            boxShadow: tokens.shadows.xl,
            p: { xs: 2.5, sm: 3.5 },
            transform: { md: "rotate(1deg)" },
          }}
        >
          <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2, alignItems: "center" }}>
            <Typography variant="overline" sx={{ color: ON_COLOR_INK }}>
              CONTOH TAMPILAN · HARI KE-3
            </Typography>
            <NeoBadge tone="mint">Sisa aman</NeoBadge>
          </Box>
          <Typography variant="body2" sx={{ mt: 2, fontWeight: 700, color: ON_COLOR_INK }}>
            Sisa aman hari ini
          </Typography>
          <Typography
            component="p"
            sx={{
              fontFamily: tokens.fonts.mono,
              fontWeight: 700,
              fontSize: "clamp(2.4rem, 6vw, 3.6rem)",
              letterSpacing: "-0.04em",
              lineHeight: 1.05,
              mt: 0.5,
              color: ON_COLOR_INK,
              wordBreak: "break-word",
            }}
          >
            {formatIDR(3_334)}
          </Typography>
          <Box
            sx={{
              mt: 2,
              border: "2px dashed #000000",
              borderRadius: "10px",
              p: 1.5,
              fontWeight: 600,
              fontSize: "0.85rem",
              backgroundColor: "rgba(0, 0, 0, 0.04)",
            }}
          >
            Jatah Rp 33.334 hari ini dikurangi pengeluaran Rp 30.000. Sisa anggaran Rp 70.000 untuk 2 hari aktif tersisa.
            Defisit tidak pernah membuat angka aman negatif.
          </Box>
          <Box
            sx={{
              display: "grid",
              gridTemplateColumns: { xs: "repeat(2, minmax(0, 1fr))", sm: "repeat(3, minmax(0, 1fr))" },
              gap: 1,
              mt: 2,
            }}
          >
            {[
              { label: "Jatah", value: 33_334 },
              { label: "Terpakai", value: 30_000 },
              { label: "Sisa anggaran", value: 70_000 },
            ].map((tile, index) => (
              <Box
                key={tile.label}
                sx={{
                  gridColumn: index === 2 ? { xs: "1 / -1", sm: "auto" } : undefined,
                  backgroundColor: isDark ? tokens.colors.surface.dark : "#FFFFFF",
                  color: isDark ? theme.palette.text.primary : ON_COLOR_INK,
                  border: `2px solid ${isDark ? "#FFFFFF" : "#000000"}`,
                  borderRadius: "12px",
                  boxShadow: tokens.shadows.sm,
                  p: 1.25,
                }}
              >
                <Typography component="span" sx={{ display: "block", fontSize: "0.75rem", fontWeight: 800, letterSpacing: "0.03em" }}>
                  {tile.label.toUpperCase()}
                </Typography>
                <Typography
                  component="span"
                  sx={{
                    fontFamily: tokens.fonts.mono,
                    fontWeight: 700,
                    fontSize: { xs: "0.82rem", sm: "0.9rem" },
                    whiteSpace: "nowrap",
                  }}
                >
                  {formatIDR(tile.value)}
                </Typography>
              </Box>
            ))}
          </Box>
          <Box
            sx={{
              display: "grid",
              gridTemplateColumns: "repeat(3, minmax(0, 1fr))",
              gap: 1,
              mt: 2,
            }}
          >
            {sampleTimeline.map((day) => (
              <Box
                key={day.day}
                sx={{
                  backgroundColor: isDark
                    ? tokens.colors.surface.dark
                    : day.isToday
                      ? "#FFFFFF"
                      : "rgba(255, 255, 255, 0.55)",
                  color: isDark ? theme.palette.text.primary : ON_COLOR_INK,
                  border: isDark
                    ? day.isToday
                      ? "3px solid #FFFFFF"
                      : "2px solid #FFFFFF"
                    : day.isToday
                      ? "3px solid #000000"
                      : "2px solid #000000",
                  borderRadius: "12px",
                  p: { xs: 0.5, sm: 1 },
                  textAlign: "center",
                  boxShadow: day.isToday ? tokens.shadows.md : tokens.shadows.xs,
                }}
              >
                <Typography component="span" sx={{ display: "block", fontWeight: 800, fontSize: "0.75rem" }}>
                  {day.day}
                </Typography>
                <Typography
                  component="span"
                  sx={{
                    display: "block",
                    fontFamily: tokens.fonts.mono,
                    fontSize: { xs: "0.7rem", sm: "0.75rem" },
                    fontWeight: 700,
                    whiteSpace: "nowrap",
                  }}
                >
                  {formatIDR(day.allocation)}
                </Typography>
              </Box>
            ))}
          </Box>
        </Box>
      </Box>

      <Box
        component="section"
        aria-labelledby="beda-heading"
        sx={{ mt: { xs: 8, md: 12 }, pt: 4, borderTop: "2.5px solid", borderColor: "text.primary" }}
      >
        <Typography variant="overline" color="text.secondary">
          KENAPA BEDA
        </Typography>
        <Typography id="beda-heading" variant="h2" sx={{ mt: 1, maxWidth: 520 }}>
          Tiga hal yang dihitung jujur.
        </Typography>
        <Box sx={{ mt: 4 }}>
          {differentiators.map((item) => (
            <Box
              key={item.number}
              sx={{
                display: "grid",
                gridTemplateColumns: { xs: "44px minmax(0, 1fr)", md: "80px 300px minmax(0, 1fr)" },
                gap: { xs: 1.5, md: 4 },
                alignItems: "start",
                py: 3,
                borderTop: "1.5px solid",
                borderColor: "divider",
              }}
            >
              <Typography
                component="span"
                sx={{ fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: { xs: "1.2rem", md: "1.6rem" } }}
              >
                {item.number}
              </Typography>
              <Typography component="h3" variant="h3">
                {item.title}
              </Typography>
              <Typography
                variant="body1"
                color="text.secondary"
                sx={{ gridColumn: { xs: "1 / -1", md: "auto" }, maxWidth: 560 }}
              >
                {item.body}
              </Typography>
            </Box>
          ))}
        </Box>
      </Box>

      <Box
        component="section"
        aria-labelledby="mulai-heading"
        sx={{
          mt: { xs: 8, md: 10 },
          p: { xs: 3, sm: 5 },
          backgroundColor: warmSurface,
          color: warmInk,
          border: `2.5px solid ${warmInk}`,
          borderRadius: "16px",
          boxShadow: tokens.shadows.lg,
          display: "grid",
          gridTemplateColumns: { xs: "1fr", sm: "1fr auto" },
          gap: 3,
          alignItems: "center",
        }}
      >
        <Box>
          <Typography id="mulai-heading" variant="h2" sx={{ color: warmInk }}>
            Mulai dari satu anggaran.
          </Typography>
          <Typography variant="body1" sx={{ mt: 1, color: warmInk, maxWidth: 640 }}>
            Tentukan total uang, periode, dan hari aktif. Kami hitungkan jatah aman pertamamu, lalu kamu cukup
            mencatat pengeluaran dan menutup buku.
          </Typography>
        </Box>
        <NeoButton component={NextLink} href={user ? "/dashboard" : "/auth/register"} size="large">
          {user ? "Buka Beranda" : "Mulai Anggaran Pertama"}
        </NeoButton>
      </Box>
    </Box>
  );
}
