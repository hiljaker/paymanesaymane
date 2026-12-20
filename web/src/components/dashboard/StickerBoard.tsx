"use client";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import type { Badge } from "@/types/api";
import { badgeLabel } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

interface StickerBoardProps {
  badges: Badge[];
}

export function StickerBoard({ badges }: StickerBoardProps) {
  return (
    <Box
      component="section"
      aria-labelledby="sticker-heading"
      sx={{
        border: "2.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        backgroundColor: "background.paper",
        boxShadow: tokens.shadows.lg,
        p: 2.5,
      }}
    >
      <Typography id="sticker-heading" component="h2" variant="h4">
        Stiker review
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
        Bukti kebiasaan meninjau, bukan mata uang dan bukan hadiah karena belanja sedikit.
      </Typography>
      <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1.25 }}>
        {badges.map((badge) => {
          const label = badgeLabel(badge.code);
          return (
            <Box
              key={badge.code}
              aria-label={`${label}: ${badge.earned ? "didapat" : "belum didapat"}`}
              sx={{
                border: badge.earned ? "2.5px solid #000000" : "2px dashed",
                borderColor: badge.earned ? "#000000" : "text.secondary",
                borderRadius: "10px",
                backgroundColor: badge.earned ? tokens.colors.mint.light : "transparent",
                color: badge.earned ? ON_COLOR_INK : "text.secondary",
                boxShadow: badge.earned ? tokens.shadows.sm : "none",
                px: 1.25,
                py: 0.75,
                fontSize: "0.78rem",
                fontWeight: 800,
              }}
            >
              {badge.earned ? "★" : "☆"} {label}
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
