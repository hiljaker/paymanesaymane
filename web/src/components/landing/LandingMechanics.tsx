"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { SpendPreviewDemo } from "@/components/landing/SpendPreviewDemo";
import {
  formatRupiah,
  landingScenario,
  landingTimelinePreview,
} from "@/lib/landing/sampleScenario";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const { budget, today, reserves, modes } = landingScenario;

const ledgerRows = [
  { label: "Uang dianggarkan", value: formatRupiah(budget.totalBudget) },
  { label: "Cadangan tagihan & target", value: `− ${formatRupiah(budget.reservedAmount)}` },
  { label: `Bisa dibagi ke ${budget.activeDayCount} hari aktif`, value: formatRupiah(budget.disposablePool) },
  { label: "Jatah dasar per hari", value: formatRupiah(budget.baseAllocation) },
  {
    label: `Hari ini: jatah dasar + sisa dibawa ${formatRupiah(today.carryAdjustment)}`,
    value: formatRupiah(today.allocation),
  },
  { label: "Dikurangi pengeluaran hari ini", value: `− ${formatRupiah(today.spent)}` },
] as const;

const sectionContainerSx = {
  maxWidth: 1120,
  mx: "auto",
  px: { xs: 2, sm: 3 },
  pt: { xs: 6, md: 9 },
} as const;

export function LandingMechanics() {
  return (
    <>
      <Box component="section" aria-labelledby="landing-derivation-heading" sx={sectionContainerSx}>
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 0.85fr) minmax(0, 1.15fr)" },
            gap: { xs: 3, md: 6 },
            alignItems: "start",
          }}
        >
          <Box>
            <Typography id="landing-derivation-heading" component="h2" variant="h2">
              Dari uang yang kamu punya ke angka hari ini.
            </Typography>
            <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5, maxWidth: 460 }}>
              Anggaran dimulai dari satu jumlah dan satu periode. Sebelum dibagi, tagihan mendatang dan setoran target
              dikurangkan sebagai cadangan. Sisa yang bisa dibagi itulah yang menjadi jatah dasar tiap hari aktif.
            </Typography>
          </Box>

          <Box
            sx={{
              border: "1.5px solid",
              borderColor: "text.primary",
              borderRadius: "16px",
              backgroundColor: "background.paper",
              p: { xs: 2, sm: 2.5 },
            }}
          >
            <Box component="dl" sx={{ m: 0 }}>
            {ledgerRows.map((row, index) => (
              <Box
                key={row.label}
                sx={{
                  display: "grid",
                  gridTemplateColumns: "minmax(0, 1fr) auto",
                  alignItems: "baseline",
                  gap: 2,
                  py: 1.25,
                  borderTop: index === 0 ? "none" : "1.5px solid",
                  borderColor: "divider",
                }}
              >
                <Typography component="dt" variant="body2" color="text.secondary" sx={{ fontWeight: 600 }}>
                  {row.label}
                </Typography>
                <Typography
                  component="dd"
                  sx={{
                    m: 0,
                    fontFamily: tokens.fonts.mono,
                    fontWeight: 700,
                    fontSize: { xs: "0.88rem", sm: "0.95rem" },
                    fontVariantNumeric: "tabular-nums",
                    whiteSpace: "nowrap",
                  }}
                >
                  {row.value}
                </Typography>
              </Box>
            ))}
            <Box
              sx={{
                display: "grid",
                gridTemplateColumns: "minmax(0, 1fr) auto",
                alignItems: "baseline",
                gap: 2,
                pt: 1.5,
                mt: 0.5,
                borderTop: "2px solid",
                borderColor: "text.primary",
              }}
            >
              <Typography component="dt" sx={{ fontWeight: 800, fontSize: "0.95rem" }}>
                Sisa aman hari ini
              </Typography>
              <Typography
                component="dd"
                sx={{
                  m: 0,
                  fontFamily: tokens.fonts.mono,
                  fontWeight: 700,
                  fontSize: { xs: "1.2rem", sm: "1.45rem" },
                  letterSpacing: "-0.02em",
                  fontVariantNumeric: "tabular-nums",
                  whiteSpace: "nowrap",
                }}
              >
                {formatRupiah(today.safeToSpend)}
              </Typography>
            </Box>
            </Box>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 2, fontSize: "0.78rem" }}>
              Jumlah jatah dasar seluruh hari aktif sama dengan {formatRupiah(budget.disposablePool)}; sisa pembagian
              tidak hilang karena pembulatan.
            </Typography>
          </Box>
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-preview-heading" sx={sectionContainerSx}>
        <Box sx={{ maxWidth: 720 }}>
          <Typography id="landing-preview-heading" component="h2" variant="h2">
            Lihat akibatnya sebelum mencatat.
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5 }}>
            Pilih nominal untuk melihat sisa aman hari ini dan jatah besok sebelum dan sesudah pengeluaran. Angka di
            bawah memakai contoh yang sama dengan bagian sebelumnya.
          </Typography>
        </Box>
        <Box sx={{ mt: 3 }}>
          <SpendPreviewDemo />
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-modes-heading" sx={sectionContainerSx}>
        <Box sx={{ maxWidth: 760 }}>
          <Typography id="landing-modes-heading" component="h2" variant="h2">
            Bawa sisa atau bagi ulang, besoknya bisa beda jauh.
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5 }}>
            Dua mode memakai uang dan pengeluaran yang sama, tapi menjawab pertanyaan berapa jatah besok dengan cara
            berbeda. Mode bisa diubah selama periode masih terbuka.
          </Typography>
        </Box>

        <Box sx={{ mt: 3 }}>
          <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700, mb: 1 }}>
            Jatah harian contoh di mode Bawa sisa
          </Typography>
          <Box
            component="ol"
            aria-label="Strip jatah harian contoh"
            tabIndex={0}
            sx={{
              listStyle: "none",
              m: 0,
              p: 0.25,
              "&:focus-visible": { outline: "3px solid", outlineColor: "text.primary", outlineOffset: "2px" },
              display: "grid",
              gridTemplateColumns: { xs: "repeat(4, minmax(168px, 1fr))", md: "repeat(4, minmax(0, 1fr))" },
              gap: 1.25,
              overflowX: { xs: "auto", md: "visible" },
              pb: { xs: 1, md: 0.25 },
            }}
          >
            {landingTimelinePreview.map((day) => (
              <Box
                component="li"
                key={day.date}
                sx={{
                  border: day.isToday ? "2.5px solid #000000" : "1.5px solid",
                  borderColor: day.isToday ? "#000000" : "text.primary",
                  borderRadius: "12px",
                  backgroundColor: day.isToday ? "primary.main" : "background.paper",
                  color: day.isToday ? ON_COLOR_INK : "text.primary",
                  p: 1.25,
                }}
              >
                <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 1 }}>
                  <Typography component="span" sx={{ fontWeight: 800, fontSize: "0.8rem" }}>
                    {day.label}
                  </Typography>
                  {day.isToday ? <NeoBadge tone="coral">Hari ini</NeoBadge> : null}
                </Box>
                <Typography
                  component="span"
                  sx={{
                    display: "block",
                    mt: 0.75,
                    fontFamily: tokens.fonts.mono,
                    fontWeight: 700,
                    fontSize: "0.95rem",
                    fontVariantNumeric: "tabular-nums",
                  }}
                >
                  {formatRupiah(day.allocation)}
                </Typography>
                <Typography
                  component="span"
                  sx={{
                    display: "block",
                    mt: 0.25,
                    fontSize: "0.75rem",
                    color: day.isToday ? ON_COLOR_INK : "text.secondary",
                    fontWeight: 600,
                  }}
                >
                  {day.spent > 0 ? `Terpakai ${formatRupiah(day.spent)}` : "Belum terpakai"}
                </Typography>
              </Box>
            ))}
          </Box>
        </Box>

        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(2, minmax(0, 1fr))" },
            gap: 2,
            mt: 3,
          }}
        >
          {modes.map((mode) => (
            <Box
              key={mode.id}
              sx={{
                border: "1.5px solid",
                borderColor: "text.primary",
                borderRadius: "16px",
                backgroundColor: "background.paper",
                p: { xs: 2, sm: 2.5 },
              }}
            >
              <Typography component="h3" variant="h4">
                {mode.label}
              </Typography>
              <Box component="dl" sx={{ m: 0, mt: 1.25 }}>
                <Box
                  sx={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "baseline",
                    flexWrap: "wrap",
                    gap: 1,
                    py: 1.25,
                    borderTop: "1.5px solid",
                    borderColor: "divider",
                  }}
                >
                  <Typography component="dt" variant="body2" color="text.secondary" sx={{ fontWeight: 700 }}>
                    Sisa aman hari ini
                  </Typography>
                  <Typography
                    component="dd"
                    sx={{
                      m: 0,
                      fontFamily: tokens.fonts.mono,
                      fontWeight: 700,
                      fontSize: { xs: "clamp(1rem, 5vw, 1.3rem)", sm: "1.5rem" },
                      letterSpacing: "-0.02em",
                      fontVariantNumeric: "tabular-nums",
                    }}
                  >
                    {formatRupiah(mode.safeToday)}
                  </Typography>
                </Box>
                <Box
                  sx={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "baseline",
                    flexWrap: "wrap",
                    gap: 1,
                    py: 1.25,
                    borderTop: "1.5px solid",
                    borderColor: "divider",
                  }}
                >
                  <Typography component="dt" variant="body2" color="text.secondary" sx={{ fontWeight: 700 }}>
                    Jatah besok
                  </Typography>
                  <Typography
                    component="dd"
                    sx={{
                      m: 0,
                      fontFamily: tokens.fonts.mono,
                      fontWeight: 700,
                      fontSize: { xs: "clamp(1rem, 5vw, 1.3rem)", sm: "1.5rem" },
                      letterSpacing: "-0.02em",
                      fontVariantNumeric: "tabular-nums",
                    }}
                  >
                    {formatRupiah(mode.tomorrowAllocation)}
                  </Typography>
                </Box>
              </Box>
              <Typography variant="body2" color="text.secondary" sx={{ mt: 1.25 }}>
                {mode.description}
              </Typography>
            </Box>
          ))}
        </Box>
      </Box>

      <Box component="section" aria-labelledby="landing-reserves-heading" sx={sectionContainerSx}>
        <Box
          sx={{
            display: "grid",
            gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 0.85fr) minmax(0, 1.15fr)" },
            gap: { xs: 3, md: 6 },
            alignItems: "start",
          }}
        >
          <Box>
            <Typography id="landing-reserves-heading" component="h2" variant="h2">
              Tagihan dan target dihitung lebih dulu.
            </Typography>
            <Typography variant="body1" color="text.secondary" sx={{ mt: 1.5, maxWidth: 460 }}>
              Cadangan untuk tagihan mendatang dan setoran target dikurangkan dari uang yang bisa dibagi. Yang tersisa
              itulah yang dibagi menjadi jatah harian, jadi kamu tidak menghabiskan uang yang sudah punya tujuan lain.
            </Typography>
          </Box>

          <Box
            sx={{
              border: "1.5px solid",
              borderColor: "text.primary",
              borderRadius: "16px",
              backgroundColor: "background.paper",
              p: { xs: 2, sm: 2.5 },
            }}
          >
            <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0 }}>
              {reserves.map((reserve, index) => (
                <Box
                  component="li"
                  key={reserve.name}
                  sx={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "baseline",
                    gap: 2,
                    flexWrap: "wrap",
                    py: 1.25,
                    borderTop: index === 0 ? "none" : "1.5px solid",
                    borderColor: "divider",
                  }}
                >
                  <Box sx={{ minWidth: 0 }}>
                    <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.9rem" }}>
                      {reserve.name}
                    </Typography>
                    <Typography component="p" variant="body2" color="text.secondary">
                      {reserve.timing}
                    </Typography>
                  </Box>
                  <Typography
                    component="p"
                    sx={{
                      fontFamily: tokens.fonts.mono,
                      fontWeight: 700,
                      fontSize: "0.95rem",
                      fontVariantNumeric: "tabular-nums",
                      whiteSpace: "nowrap",
                    }}
                  >
                    {formatRupiah(reserve.amount)}
                  </Typography>
                </Box>
              ))}
              <Box
                component="li"
                sx={{
                  display: "flex",
                  justifyContent: "space-between",
                  flexWrap: "wrap",
                  gap: 2,
                  pt: 1.5,
                  mt: 0.5,
                  borderTop: "2px solid",
                  borderColor: "text.primary",
                }}
              >
                <Typography component="span" sx={{ fontWeight: 800, fontSize: "0.92rem" }}>
                  Total cadangan
                </Typography>
                <Typography
                  component="span"
                  sx={{
                    fontFamily: tokens.fonts.mono,
                    fontWeight: 700,
                    fontSize: "1.05rem",
                    fontVariantNumeric: "tabular-nums",
                    overflowWrap: "anywhere",
                  }}
                >
                  {formatRupiah(budget.reservedAmount)}
                </Typography>
              </Box>
            </Box>
            <Typography
              variant="body2"
              sx={{
                mt: 2,
                pt: 1.5,
                borderTop: "1.5px dashed",
                borderColor: "text.secondary",
                color: "text.secondary",
              }}
            >
              Saat Internet ditandai dibayar, cadangan {formatRupiah(reserves[0].amount)} dilepas dan pengeluaran{" "}
              {formatRupiah(reserves[0].amount)} tercatat sekaligus, jadi uang yang sama tidak dihitung dua kali.
            </Typography>
          </Box>
        </Box>
      </Box>
    </>
  );
}
