"use client";

import { useLayoutEffect, useRef } from "react";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import type { AllocationDay } from "@/types/api";
import { formatIDR, formatShortDate } from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

interface TimelineStripProps {
  timeline: AllocationDay[];
  referenceDate: string;
  completed?: boolean;
}

export function TimelineStrip({ timeline, referenceDate, completed = false }: TimelineStripProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const todayRef = useRef<HTMLLIElement | null>(null);
  const stripRef = useRef<HTMLDivElement | null>(null);
  const didInitialScrollRef = useRef(false);
  const remainingActiveDays = timeline.filter(
    (day) => day.isEligible && day.date >= referenceDate,
  ).length;

  const scrollStrip = (direction: 1 | -1) => {
    const strip = stripRef.current;
    if (!strip) {
      return;
    }
    const prefersReducedMotion =
      typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    strip.scrollBy({
      left: direction * Math.max(strip.clientWidth * 0.8, 240),
      behavior: prefersReducedMotion ? "auto" : "smooth",
    });
  };

  useLayoutEffect(() => {
    const strip = stripRef.current;
    const today = todayRef.current;
    if (!strip || !today) {
      return;
    }
    const prefersReducedMotion =
      typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const target = Math.max(0, today.offsetLeft - 4);
    if (!didInitialScrollRef.current || prefersReducedMotion) {
      strip.scrollLeft = target;
    } else {
      strip.scrollTo({ left: target, behavior: "smooth" });
    }
    didInitialScrollRef.current = true;
  }, [referenceDate]);

  return (
    <Box
      component="section"
      aria-labelledby="timeline-heading"
      sx={{
        border: "2.5px solid",
        borderColor: "text.primary",
        borderRadius: "16px",
        backgroundColor: "background.paper",
        boxShadow: tokens.shadows.lg,
        p: 2.5,
        minWidth: 0,
        maxWidth: "100%",
      }}
    >
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, mb: 0.5 }}>
        <Typography id="timeline-heading" component="h2" variant="h4">
          Timeline jatah harian
        </Typography>
        <Box sx={{ display: { xs: "none", md: "flex" }, gap: 1 }}>
          <NeoButton tone="outline" size="small" aria-label="Geser timeline ke kiri" onClick={() => scrollStrip(-1)}>
            ←
          </NeoButton>
          <NeoButton tone="outline" size="small" aria-label="Geser timeline ke kanan" onClick={() => scrollStrip(1)}>
            →
          </NeoButton>
        </Box>
      </Box>
      <Typography variant="caption" color="text.secondary" component="p" sx={{ display: { xs: "block", md: "none" }, mb: 1 }}>
        {completed
          ? "Riwayat periode ini sudah berakhir dan tidak berubah."
          : `${remainingActiveDays} hari aktif tersisa · geser untuk melihat hari lain.`}
      </Typography>
      <Box
        component="ol"
        ref={stripRef}
        tabIndex={0}
        aria-labelledby="timeline-heading"
        sx={{
          display: "flex",
          gap: 1.25,
          overflowX: "auto",
          pb: 1.25,
          pt: 0.5,
          m: 0,
          pl: 0,
          listStyle: "none",
          scrollbarWidth: "thin",
          scrollSnapType: "x proximity",
          scrollPaddingLeft: 0,
          position: "relative",
          width: "100%",
          maxWidth: "100%",
          minWidth: 0,
        }}
      >
        {timeline.map((day) => {
          const isToday = day.date === referenceDate;
          const mutedBackground = isDark ? tokens.colors.gray.dark : tokens.colors.gray.light;
          const valueColor = isToday ? ON_COLOR_INK : "text.primary";
          const labelColor = isToday ? ON_COLOR_INK : "text.secondary";
          return (
            <Box
              component="li"
              key={day.date}
              ref={isToday ? todayRef : undefined}
              aria-label={`${formatShortDate(day.date)}: ${
                day.isEligible ? `jatah ${formatIDR(day.allocation)}, terpakai ${formatIDR(day.spent)}` : "hari libur"
              }${isToday ? ", hari ini" : ""}`}
              sx={{
                flex: { xs: "0 0 84%", sm: "0 0 200px" },
                scrollSnapAlign: "start",
                minHeight: 150,
                border: isToday ? `3px solid #000000` : "2.5px solid",
                borderColor: isToday ? "#000000" : "text.primary",
                borderRadius: "14px",
                backgroundColor: isToday
                  ? isDark
                    ? tokens.colors.yellow.dark
                    : tokens.colors.yellow.light
                  : day.isEligible
                    ? "background.paper"
                    : mutedBackground,
                color: isToday ? ON_COLOR_INK : "text.primary",
                boxShadow: isToday ? tokens.shadows.md : tokens.shadows.sm,
                p: 1.25,
                display: "flex",
                flexDirection: "column",
                gap: 0.5,
              }}
            >
              <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 1 }}>
                <Typography component="span" sx={{ fontWeight: 800, fontSize: "0.8rem" }}>
                  {formatShortDate(day.date)}
                </Typography>
                {isToday ? (
                  <Box
                    component="span"
                    sx={{
                      backgroundColor: isDark ? tokens.colors.coral.dark : tokens.colors.coral.light,
                      color: ON_COLOR_INK,
                      border: "1.5px solid #000000",
                      borderRadius: "9999px",
                      px: 0.75,
                      fontSize: "0.72rem",
                      fontWeight: 800,
                    }}
                  >
                    Hari ini
                  </Box>
                ) : null}
                {!day.isEligible ? (
                  <Box
                    component="span"
                    sx={{
                      backgroundColor: isDark ? tokens.colors.gray.dark : tokens.colors.gray.light,
                      color: isDark ? theme.palette.text.primary : ON_COLOR_INK,
                      border: isDark ? "1.5px solid #FFFFFF" : "1.5px solid #000000",
                      borderRadius: "9999px",
                      px: 0.75,
                      fontSize: "0.72rem",
                      fontWeight: 700,
                    }}
                  >
                    Libur
                  </Box>
                ) : null}
              </Box>
              <Typography
                component="span"
                sx={{ fontSize: "0.75rem", fontWeight: 800, letterSpacing: "0.03em", color: labelColor, mt: 0.5, textAlign: "right" }}
              >
                JATAH
              </Typography>
              <Typography
                component="span"
                sx={{
                  fontFamily: tokens.fonts.mono,
                  fontWeight: 700,
                  fontSize: "0.95rem",
                  lineHeight: 1.25,
                  color: valueColor,
                  textAlign: "right",
                  fontVariantNumeric: "tabular-nums",
                }}
              >
                {formatIDR(day.allocation)}
              </Typography>
              {day.carryAdjustment !== 0 ? (
                <Typography component="span" sx={{ fontSize: "0.75rem", fontWeight: 700, color: labelColor, textAlign: "right" }}>
                  Dibawa {day.carryAdjustment > 0 ? "+" : "−"}
                  {formatIDR(Math.abs(day.carryAdjustment))}
                </Typography>
              ) : null}
              <Typography component="span" sx={{ fontSize: "0.75rem", fontWeight: 800, letterSpacing: "0.03em", color: labelColor, textAlign: "right" }}>
                TERPAKAI
              </Typography>
              <Typography
                component="span"
                sx={{
                  fontFamily: tokens.fonts.mono,
                  fontWeight: 500,
                  fontSize: "0.82rem",
                  color: valueColor,
                  textAlign: "right",
                  fontVariantNumeric: "tabular-nums",
                }}
              >
                {formatIDR(day.spent)}
              </Typography>
              <Typography
                component="span"
                sx={{
                  mt: "auto",
                  pt: 0.75,
                  borderTop: "1.5px dashed",
                  borderColor: isToday ? ON_COLOR_INK : "divider",
                  fontSize: "0.75rem",
                  fontWeight: 700,
                  color: labelColor,
                  textAlign: "right",
                }}
              >
                Sisa {formatIDR(day.remainingAfterDay)}
              </Typography>
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
