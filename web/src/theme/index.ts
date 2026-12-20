import { createTheme, type Theme } from "@mui/material/styles";

import { ON_COLOR_INK, tokens, type ThemeMode } from "./tokens";

export function createNeoTheme(mode: ThemeMode): Theme {
  const isDark = mode === "dark";
  const ink = isDark ? tokens.colors.ink.dark : tokens.colors.ink.light;
  const canvas = isDark ? tokens.colors.canvas.dark : tokens.colors.canvas.light;
  const surface = isDark ? tokens.colors.surface.dark : tokens.colors.surface.light;
  const subtle = isDark ? tokens.colors.subtle.dark : tokens.colors.subtle.light;
  const secondary = isDark ? tokens.colors.textSecondary.dark : tokens.colors.textSecondary.light;
  const hairline = isDark ? tokens.colors.hairline.dark : tokens.colors.hairline.light;
  const yellow = isDark ? tokens.colors.yellow.dark : tokens.colors.yellow.light;
  const yellowHover = isDark ? tokens.colors.yellowHover.dark : tokens.colors.yellowHover.light;
  const mint = isDark ? tokens.colors.mint.dark : tokens.colors.mint.light;
  const mintHover = isDark ? tokens.colors.mintHover.dark : tokens.colors.mintHover.light;
  const coral = isDark ? tokens.colors.coral.dark : tokens.colors.coral.light;
  const coralHover = isDark ? tokens.colors.coralHover.dark : tokens.colors.coralHover.light;
  const blue = isDark ? tokens.colors.blue.dark : tokens.colors.blue.light;
  const gray = isDark ? tokens.colors.gray.dark : tokens.colors.gray.light;
  const danger = isDark ? tokens.colors.danger.dark : tokens.colors.danger.light;
  const focusShadow = isDark ? yellow : ink;

  const liftTransition = "transform 120ms ease, box-shadow 120ms ease, background-color 120ms ease";

  return createTheme({
    palette: {
      mode,
      primary: { main: yellow, contrastText: ON_COLOR_INK },
      secondary: { main: mint, contrastText: ON_COLOR_INK },
      error: { main: danger, contrastText: ON_COLOR_INK },
      background: { default: canvas, paper: surface },
      text: { primary: ink, secondary },
      divider: hairline,
    },
    shape: { borderRadius: tokens.radius.md },
    typography: {
      fontFamily: tokens.fonts.sans,
      h1: { fontSize: "clamp(2.1rem, 5vw, 3.4rem)", fontWeight: 800, lineHeight: 1.08, letterSpacing: "-0.03em" },
      h2: { fontSize: "clamp(1.6rem, 3vw, 2.3rem)", fontWeight: 800, lineHeight: 1.15, letterSpacing: "-0.02em" },
      h3: { fontSize: "1.35rem", fontWeight: 800, lineHeight: 1.25, letterSpacing: "-0.02em" },
      h4: { fontSize: "1.1rem", fontWeight: 800, lineHeight: 1.3 },
      body1: { fontSize: "0.95rem", lineHeight: 1.55 },
      body2: { fontSize: "0.85rem", lineHeight: 1.5 },
      button: { fontWeight: 700, textTransform: "none", letterSpacing: "0.01em" },
      overline: { fontSize: "0.72rem", fontWeight: 800, letterSpacing: "0.06em", lineHeight: 1.3 },
    },
    components: {
      MuiCssBaseline: {
        styleOverrides: {
          ":root": { "--pmsm-shadow": "#000000" },
          "[data-theme='dark']": { "--pmsm-shadow": "#FFFFFF" },
          "html, body": { backgroundColor: canvas, color: ink },
          body: { WebkitFontSmoothing: "antialiased", overflowX: "hidden" },
          "*:focus-visible": { outline: `3px solid ${focusShadow}`, outlineOffset: "2px" },
          "a, button, input, select, textarea, [tabindex]": {
            "&:focus-visible": { outline: `3px solid ${focusShadow}`, outlineOffset: "2px" },
          },
          "::selection": { backgroundColor: yellow, color: ON_COLOR_INK },
          ".skip-link": {
            position: "absolute",
            left: 12,
            top: -60,
            zIndex: 2000,
            padding: "10px 16px",
            backgroundColor: yellow,
            color: ON_COLOR_INK,
            border: "2.5px solid #000000",
            borderRadius: 10,
            fontWeight: 800,
            textDecoration: "none",
          },
          ".skip-link:focus": { top: 12 },
          "@media (prefers-reduced-motion: reduce)": {
            "*, *::before, *::after": {
              animationDuration: "0.01ms !important",
              animationIterationCount: "1 !important",
              transitionDuration: "0.01ms !important",
              scrollBehavior: "auto !important",
            },
          },
        },
      },
      MuiButtonBase: {
        styleOverrides: {
          root: {
            "&:focus-visible": {
              outline: `3px solid ${focusShadow}`,
              outlineOffset: "2px",
            },
          },
        },
      },
      MuiButton: {
        styleOverrides: {
          root: {
            border: `${tokens.borders.card} ${ink}`,
            borderRadius: tokens.radius.md,
            boxShadow: tokens.shadows.lg,
            fontWeight: 700,
            minHeight: 44,
            padding: "8px 20px",
            transition: liftTransition,
            "&:hover": { transform: "translate(-1.5px, -1.5px)", boxShadow: tokens.shadows.xl },
            "&:active": { transform: "translate(2px, 2px)", boxShadow: tokens.shadows.xs },
            "&.Mui-disabled": {
              borderColor: "#888888",
              boxShadow: tokens.shadows.sm,
              opacity: 0.6,
            },
            "&.MuiButton-contained.MuiButton-colorPrimary": {
              backgroundColor: yellow,
              color: ON_COLOR_INK,
              borderColor: ON_COLOR_INK,
              "&:hover": { backgroundColor: yellowHover },
            },
            "&.MuiButton-contained.MuiButton-colorSecondary": {
              backgroundColor: mint,
              color: ON_COLOR_INK,
              borderColor: ON_COLOR_INK,
              "&:hover": { backgroundColor: mintHover },
            },
            "&.MuiButton-contained.MuiButton-colorError": {
              backgroundColor: coral,
              color: ON_COLOR_INK,
              borderColor: ON_COLOR_INK,
              "&:hover": { backgroundColor: coralHover },
            },
            "&.MuiButton-outlined": {
              backgroundColor: surface,
              color: ink,
              "&:hover": { backgroundColor: subtle, borderColor: ink },
            },
            "&.MuiButton-text": {
              border: "none",
              boxShadow: "none",
              color: ink,
              minHeight: 44,
              "&:hover": { transform: "none", boxShadow: "none", backgroundColor: subtle },
              "&:active": { transform: "none", boxShadow: "none" },
            },
          },
        },
      },
      MuiIconButton: {
        styleOverrides: {
          root: {
            width: 44,
            height: 44,
            border: `2px solid ${ink}`,
            borderRadius: tokens.radius.sm,
            backgroundColor: surface,
            color: ink,
            boxShadow: tokens.shadows.xs,
            transition: liftTransition,
            "&:hover": {
              backgroundColor: subtle,
              transform: "translate(-1px, -1px)",
              boxShadow: tokens.shadows.sm,
            },
            "&:active": { transform: "translate(1px, 1px)", boxShadow: "none" },
          },
        },
      },
      MuiCard: {
        styleOverrides: {
          root: {
            border: `${tokens.borders.card} ${ink}`,
            borderRadius: tokens.radius.lg,
            boxShadow: tokens.shadows.lg,
            backgroundColor: surface,
            backgroundImage: "none",
            color: ink,
          },
        },
      },
      MuiPaper: {
        styleOverrides: {
          root: { backgroundImage: "none" },
        },
      },
      MuiDialog: {
        styleOverrides: {
          paper: {
            border: `${tokens.borders.thick} ${ink}`,
            borderRadius: tokens.radius.lg,
            boxShadow: tokens.shadows.xl,
            backgroundColor: surface,
            backgroundImage: "none",
            color: ink,
            margin: 16,
          },
          root: {
            "& .MuiBackdrop-root": { backgroundColor: "rgba(0, 0, 0, 0.6)" },
          },
        },
      },
      MuiDialogTitle: {
        styleOverrides: {
          root: {
            fontWeight: 800,
            fontSize: "1.25rem",
            padding: "20px 24px 8px",
            color: ink,
          },
        },
      },
      MuiDialogContent: {
        styleOverrides: { root: { padding: "16px 24px 20px" } },
      },
      MuiDialogActions: {
        styleOverrides: { root: { padding: "8px 24px 20px", gap: 12, flexWrap: "wrap" } },
      },
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: tokens.radius.md,
            backgroundColor: surface,
            fontWeight: 500,
            color: ink,
            "& .MuiOutlinedInput-notchedOutline": {
              border: `${tokens.borders.card} ${ink}`,
            },
            "&:hover .MuiOutlinedInput-notchedOutline": { borderColor: ink },
            "&.Mui-focused": {
              boxShadow: `3px 3px 0 ${focusShadow}`,
              "& .MuiOutlinedInput-notchedOutline": { borderWidth: "2.5px", borderColor: ink },
            },
            "&.Mui-error": {
              boxShadow: `3px 3px 0 ${danger}`,
              "& .MuiOutlinedInput-notchedOutline": { borderColor: danger },
            },
            "& input, & textarea": { padding: "12px 16px", minHeight: 44, boxSizing: "border-box" },
            "& input[type='date']": { minHeight: 24 },
          },
        },
      },
      MuiSelect: {
        styleOverrides: {
          select: {
            minHeight: 44,
            boxSizing: "border-box",
            display: "flex",
            alignItems: "center",
            paddingTop: 0,
            paddingBottom: 0,
          },
        },
      },
      MuiInputLabel: {
        styleOverrides: {
          root: {
            color: secondary,
            fontWeight: 700,
            "&.Mui-focused": { color: ink },
            "&.Mui-error": { color: danger },
            backgroundColor: surface,
            padding: "0 4px",
          },
        },
      },
      MuiFormHelperText: {
        styleOverrides: {
          root: {
            fontWeight: 700,
            fontSize: "0.78rem",
            marginLeft: 4,
            marginTop: 4,
            "&.Mui-error": { color: danger },
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: {
            border: "2px solid #000000",
            borderRadius: tokens.radius.pill,
            fontWeight: 700,
            color: ON_COLOR_INK,
            boxShadow: tokens.shadows.sm,
            backgroundColor: yellow,
          },
        },
      },
      MuiMenu: {
        styleOverrides: {
          paper: {
            border: `${tokens.borders.card} ${ink}`,
            borderRadius: tokens.radius.timeline,
            boxShadow: tokens.shadows.lg,
            backgroundColor: surface,
            color: ink,
            marginTop: 6,
          },
        },
      },
      MuiMenuItem: {
        styleOverrides: {
          root: {
            minHeight: 44,
            borderRadius: tokens.radius.sm,
            margin: "2px 6px",
            fontWeight: 600,
            color: ink,
            "&:hover": { backgroundColor: subtle },
            "&.Mui-selected": { backgroundColor: yellow, color: ON_COLOR_INK },
          },
        },
      },
      MuiCheckbox: {
        styleOverrides: {
          root: {
            padding: 10,
            color: ink,
            "&.Mui-checked, &.MuiCheckbox-colorPrimary.Mui-checked": { color: ink },
          },
        },
      },
      MuiAlert: {
        styleOverrides: {
          root: {
            border: `2.5px solid ${ON_COLOR_INK}`,
            borderRadius: tokens.radius.md,
            boxShadow: tokens.shadows.sm,
            fontWeight: 600,
            color: ON_COLOR_INK,
            "& .MuiAlert-icon": { color: ON_COLOR_INK },
            "& .MuiAlert-message": { color: ON_COLOR_INK },
            "&.MuiAlert-colorError, &.MuiAlert-standardError": { backgroundColor: coral, color: ON_COLOR_INK },
            "&.MuiAlert-colorSuccess, &.MuiAlert-standardSuccess": { backgroundColor: mint, color: ON_COLOR_INK },
            "&.MuiAlert-colorWarning, &.MuiAlert-standardWarning": { backgroundColor: yellow, color: ON_COLOR_INK },
            "&.MuiAlert-colorInfo, &.MuiAlert-standardInfo": { backgroundColor: blue, color: ON_COLOR_INK },
            "& .MuiAlert-action .MuiIconButton-root": { border: "none", boxShadow: "none", backgroundColor: "transparent" },
          },
        },
      },
      MuiTooltip: {
        styleOverrides: {
          tooltip: {
            backgroundColor: ink,
            color: isDark ? tokens.colors.canvas.dark : tokens.colors.surface.light,
            border: `2px solid ${isDark ? tokens.colors.surface.light : "#000000"}`,
            borderRadius: tokens.radius.sm,
            fontWeight: 600,
          },
        },
      },
      MuiDivider: {
        styleOverrides: {
          root: { borderColor: hairline },
        },
      },
      MuiSkeleton: {
        styleOverrides: {
          root: { backgroundColor: gray, borderRadius: tokens.radius.sm },
        },
      },
      MuiTabs: {
        styleOverrides: {
          indicator: { backgroundColor: ink, height: 3 },
        },
      },
      MuiTab: {
        styleOverrides: {
          root: { fontWeight: 700, textTransform: "none", color: ink, minHeight: 44 },
        },
      },
    },
  });
}

export { ON_COLOR_INK, tokens };
export type { ThemeMode };
