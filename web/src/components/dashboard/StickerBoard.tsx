"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import type { Badge } from "@/types/api";
import { badgeLabel } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

interface StickerBoardProps {
  badges: Badge[];
}

export function StickerBoard({ badges }: StickerBoardProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const ink = theme.palette.text.primary;
  const mint = isDark ? tokens.colors.mint.dark : tokens.colors.mint.light;
  const surface = theme.palette.background.paper;

  return (
    <Box
      component="section"
      aria-labelledby="sticker-heading"
      sx={{
        border: "2.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        backgroundColor: surface,
        boxShadow: tokens.shadows.lg,
        p: 2.5,
      }}
    >
      <Typography id="sticker-heading" component="h2" variant="h4">
        Stiker review
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.75 }}>
        Bukti kebiasaan meninjau, bukan mata uang dan bukan hadiah karena belanja sedikit.
      </Typography>
      <Box
        component="ul"
        sx={{
          listStyle: "none",
          m: 0,
          p: 0,
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(2, minmax(0, 1fr))", md: "repeat(3, minmax(0, 1fr))" },
          gap: 1.25,
        }}
      >
        {badges.map((badge) => {
          const label = badgeLabel(badge.code);
          const status = badge.earned ? "didapat" : "belum didapat";
          return (
            <Box
              component="li"
              key={badge.code}
              sx={{
                display: "flex",
                alignItems: "center",
                gap: 1.25,
                minHeight: 64,
                p: 1.25,
                border: badge.earned ? "2.5px solid #000000" : "2px dashed",
                borderColor: badge.earned ? "#000000" : "text.secondary",
                borderRadius: "12px",
                backgroundColor: badge.earned ? (isDark ? tokens.colors.warm.dark : "#FFFFFF") : "transparent",
                color: badge.earned ? "#000000" : "text.secondary",
                boxShadow: badge.earned ? tokens.shadows.sm : "none",
                opacity: badge.earned ? 1 : 0.85,
              }}
            >
              <Box
                aria-hidden="true"
                sx={{
                  flexShrink: 0,
                  display: "inline-flex",
                  alignItems: "center",
                  justifyContent: "center",
                  width: 40,
                  height: 40,
                  borderRadius: "50%",
                  border: `2px solid ${badge.earned ? "#000000" : "currentColor"}`,
                  backgroundColor: badge.earned ? mint : "transparent",
                  color: badge.earned ? "#000000" : "inherit",
                  fontSize: "1.15rem",
                  fontWeight: 900,
                  lineHeight: 1,
                }}
              >
                {badge.earned ? "★" : "☆"}
              </Box>
              <Box sx={{ minWidth: 0 }}>
                <Typography component="span" sx={{ display: "block", fontWeight: 800, fontSize: "0.9rem", lineHeight: 1.2 }}>
                  {label}
                </Typography>
                <Typography component="span" sx={{ display: "block", fontSize: "0.78rem", fontWeight: 700, mt: 0.25 }}>
                  {status}
                </Typography>
              </Box>
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
