"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoBadge } from "@/components/common/NeoBadge";
import { LandingCta } from "@/components/landing/LandingCta";
import { formatRupiah, landingScenario } from "@/lib/landing/sampleScenario";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const { today } = landingScenario;

export function LandingHero() {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const heroSurface = isDark ? tokens.colors.yellow.dark : tokens.colors.yellow.light;

  return (
    <Box
      component="section"
      aria-labelledby="landing-hero-heading"
      sx={{ maxWidth: 1120, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 4, md: 6.5 }, pb: { xs: 5, md: 8 } }}
    >
      <Typography
        id="landing-hero-heading"
        component="h1"
        variant="h1"
        sx={{ maxWidth: 1080, fontSize: { xs: "clamp(1.6rem, 10vw, 2.7rem)", md: "clamp(2.6rem, 4.6vw, 3.6rem)" } }}
      >
        Atur uangmu. Kami hitungkan{" "}
        <Box component="span" sx={{ display: "block", mt: 0.5 }}>
          <Box
            component="span"
            sx={{
              display: "inline",
              backgroundColor: heroSurface,
              color: ON_COLOR_INK,
              border: "2px solid #000000",
              borderRadius: "10px",
              px: { xs: 0.75, md: 1 },
              py: 0.1,
              boxDecorationBreak: "clone",
              WebkitBoxDecorationBreak: "clone",
            }}
          >
            sisa aman
          </Box>{" "}
          untuk setiap hari.
        </Box>
      </Typography>

      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 0.92fr) minmax(0, 1.08fr)" },
          gap: { xs: 4, md: 6 },
          alignItems: "center",
          mt: { xs: 3, md: 4 },
        }}
      >
        <Box>
          <Typography variant="body1" color="text.secondary" sx={{ maxWidth: 520, fontSize: { xs: "0.95rem", md: "1rem" } }}>
            PayManeSayMane membagi uang yang kamu punya ke hari-hari aktif sampai tanggal yang kamu tentukan. Tagihan
            dan setoran target dikurangkan lebih dulu, lalu setiap pengeluaran menghitung ulang angka aman besok.
          </Typography>
          <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap", mt: 3 }}>
            <LandingCta />
          </Box>
        </Box>

        <Box
          component="aside"
          aria-label="Contoh ringkasan anggaran dengan data sintetis"
          sx={{
            backgroundColor: heroSurface,
            color: ON_COLOR_INK,
            border: "2.5px solid #000000",
            borderRadius: "16px",
            boxShadow: tokens.shadows.xl,
            p: { xs: 2.5, sm: 3.5 },
            transform: { md: "rotate(0.6deg)" },
            minWidth: 0,
          }}
        >
          <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 1.5, flexWrap: "wrap" }}>
            <Typography
              component="p"
              sx={{
                fontFamily: tokens.fonts.mono,
                fontWeight: 700,
                fontSize: { xs: "clamp(1.75rem, 11vw, 3rem)", sm: "clamp(2.4rem, 6vw, 3.6rem)" },
                letterSpacing: "-0.04em",
                lineHeight: 1.05,
                fontVariantNumeric: "tabular-nums",
                color: ON_COLOR_INK,
                minWidth: 0,
              }}
            >
              {formatRupiah(today.safeToSpend)}
            </Typography>
            <NeoBadge tone="mint">Aman</NeoBadge>
          </Box>
          <Typography component="p" sx={{ mt: 0.75, fontWeight: 800, fontSize: "0.95rem", color: ON_COLOR_INK }}>
            Sisa aman hari ini
          </Typography>
          <Typography component="p" sx={{ mt: 0.75, fontWeight: 600, fontSize: "0.88rem", lineHeight: 1.5, color: ON_COLOR_INK }}>
            Jatah {formatRupiah(today.allocation)} dikurangi pengeluaran hari ini {formatRupiah(today.spent)}.
          </Typography>

          <Box
            component="dl"
            sx={{
              m: 0,
              mt: 2,
              pt: 1.75,
              borderTop: "2px solid #000000",
              display: "grid",
              gridTemplateColumns: "repeat(auto-fit, minmax(120px, 1fr))",
              gap: 1.5,
            }}
          >
            <Box>
              <Typography component="dt" sx={{ fontSize: "0.75rem", fontWeight: 800, color: ON_COLOR_INK }}>
                Sisa anggaran
              </Typography>
              <Typography
                component="dd"
                sx={{ m: 0, mt: 0.25, fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: "1rem", fontVariantNumeric: "tabular-nums", color: ON_COLOR_INK }}
              >
                {formatRupiah(today.remainingBudget)}
              </Typography>
            </Box>
            <Box>
              <Typography component="dt" sx={{ fontSize: "0.75rem", fontWeight: 800, color: ON_COLOR_INK }}>
                Jatah besok
              </Typography>
              <Typography
                component="dd"
                sx={{ m: 0, mt: 0.25, fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: "1rem", fontVariantNumeric: "tabular-nums", color: ON_COLOR_INK }}
              >
                {formatRupiah(today.tomorrowAllocation)}
              </Typography>
            </Box>
          </Box>
          <Typography component="p" sx={{ mt: 1.75, fontSize: "0.75rem", fontWeight: 700, color: ON_COLOR_INK }}>
            Contoh · {today.dayLabel} · data sintetis
          </Typography>
        </Box>
      </Box>
    </Box>
  );
}
