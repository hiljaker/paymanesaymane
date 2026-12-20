"use client";

import type { HTMLAttributes } from "react";

import { ON_COLOR_INK, tokens } from "@/theme/tokens";

export type BadgeTone = "yellow" | "mint" | "coral" | "blue" | "gray" | "dark";

interface NeoBadgeProps extends HTMLAttributes<HTMLSpanElement> {
  tone?: BadgeTone;
}

const backgroundByTone: Record<BadgeTone, string> = {
  yellow: tokens.colors.yellow.light,
  mint: tokens.colors.mint.light,
  coral: tokens.colors.coral.light,
  blue: tokens.colors.blue.light,
  gray: tokens.colors.gray.light,
  dark: "#000000",
};

export function NeoBadge({ tone = "yellow", style, children, ...props }: NeoBadgeProps) {
  const dark = tone === "dark";
  return (
    <span
      style={{
        display: "inline-flex",
        alignItems: "center",
        gap: 4,
        padding: "2px 10px",
        borderRadius: tokens.radius.pill,
        border: `2px solid ${dark ? "#FFFFFF" : "#000000"}`,
        backgroundColor: backgroundByTone[tone],
        color: dark ? "#FFFFFF" : ON_COLOR_INK,
        boxShadow: tokens.shadows.xs,
        fontSize: "0.72rem",
        fontWeight: 800,
        letterSpacing: "0.01em",
        lineHeight: 1.4,
        whiteSpace: "nowrap",
        ...style,
      }}
      {...props}
    >
      {children}
    </span>
  );
}
