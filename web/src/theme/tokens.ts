export type ThemeMode = "light" | "dark";

export const tokens = {
  colors: {
    canvas: { light: "#FFFDF7", dark: "#121214" },
    surface: { light: "#FFFFFF", dark: "#1E1E24" },
    subtle: { light: "#F9FAFB", dark: "#18181C" },
    warm: { light: "#FFFBE6", dark: "#25241E" },
    yellow: { light: "#FFE15D", dark: "#FFD233" },
    yellowHover: { light: "#FFD233", dark: "#F5C518" },
    mint: { light: "#A8E6CF", dark: "#7EE787" },
    mintHover: { light: "#8CE0C3", dark: "#6ED877" },
    coral: { light: "#FF8BA7", dark: "#FF7597" },
    coralHover: { light: "#FF7092", dark: "#F4587E" },
    blue: { light: "#89CFF0", dark: "#79C0FF" },
    gray: { light: "#F3F4F6", dark: "#2A2A33" },
    ink: { light: "#000000", dark: "#FFFFFF" },
    textSecondary: { light: "#475569", dark: "#A1A1AA" },
    hairline: { light: "#E5E7EB", dark: "#3F3F46" },
    danger: { light: "#B91C1C", dark: "#FF6B7A" },
  },
  borders: {
    thin: "1.5px solid",
    card: "2.5px solid",
    thick: "3px solid",
  },
  shadows: {
    xs: "1px 1px 0 var(--pmsm-shadow, #000000)",
    sm: "2px 2px 0 var(--pmsm-shadow, #000000)",
    md: "3px 3px 0 var(--pmsm-shadow, #000000)",
    lg: "4px 4px 0 var(--pmsm-shadow, #000000)",
    xl: "6px 6px 0 var(--pmsm-shadow, #000000)",
  },
  radius: {
    sm: 8,
    md: 12,
    timeline: 14,
    lg: 16,
    pill: 9999,
  },
  fonts: {
    sans: "var(--font-plus-jakarta), system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    mono: "var(--font-jetbrains-mono), 'Fira Code', monospace",
  },
} as const;

export const ON_COLOR_INK = "#000000";
