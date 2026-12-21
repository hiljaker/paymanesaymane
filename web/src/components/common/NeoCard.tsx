"use client";

import type { ReactNode } from "react";

import Card, { type CardProps } from "@mui/material/Card";
import { useTheme } from "@mui/material/styles";

import { ON_COLOR_INK, tokens } from "@/theme/tokens";

export type CardTone = "paper" | "warm" | "yellow" | "mint" | "coral" | "blue" | "subtle";

interface NeoCardProps extends Omit<CardProps, "children"> {
  tone?: CardTone;
  children?: ReactNode;
}

export function NeoCard({ tone = "paper", sx, children, ...props }: NeoCardProps) {
  const theme = useTheme();
  const mode = theme.palette.mode;

  const backgroundByTone: Record<CardTone, string> = {
    paper: mode === "dark" ? tokens.colors.surface.dark : tokens.colors.surface.light,
    warm: mode === "dark" ? tokens.colors.warm.dark : tokens.colors.warm.light,
    yellow: mode === "dark" ? tokens.colors.yellow.dark : tokens.colors.yellow.light,
    mint: mode === "dark" ? tokens.colors.mint.dark : tokens.colors.mint.light,
    coral: mode === "dark" ? tokens.colors.coral.dark : tokens.colors.coral.light,
    blue: mode === "dark" ? tokens.colors.blue.dark : tokens.colors.blue.light,
    subtle: mode === "dark" ? tokens.colors.subtle.dark : tokens.colors.subtle.light,
  };
  const colored = tone === "yellow" || tone === "mint" || tone === "coral" || tone === "blue";

  return (
    <Card
      sx={[
        {
          backgroundColor: backgroundByTone[tone],
          ...(colored ? { color: ON_COLOR_INK, borderColor: ON_COLOR_INK } : {}),
        },
        ...(Array.isArray(sx) ? sx : [sx]),
      ]}
      {...props}
    >
      {children}
    </Card>
  );
}
