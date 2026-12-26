"use client";

import { type ReactNode, useEffect, useMemo } from "react";

import CssBaseline from "@mui/material/CssBaseline";
import { ThemeProvider } from "@mui/material/styles";

import { useIsClient } from "@/lib/hooks/useIsClient";
import { useThemeStore } from "@/lib/stores/useThemeStore";

import { createNeoTheme } from "./index";

interface ThemeRegistryProps {
  children: ReactNode;
}

export function ThemeRegistry({ children }: ThemeRegistryProps) {
  const isClient = useIsClient();
  const { mode, hydratePreference, refreshSystemMode } = useThemeStore();
  const activeMode = isClient ? mode : "light";
  const theme = useMemo(() => createNeoTheme(activeMode), [activeMode]);

  useEffect(() => {
    if (!isClient) {
      return;
    }
    document.documentElement.style.colorScheme = activeMode;
    document.documentElement.dataset.theme = activeMode;
  }, [activeMode, isClient]);

  useEffect(() => {
    hydratePreference();
    if (typeof window.matchMedia !== "function") {
      return;
    }
    const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    const handleChange = () => refreshSystemMode();
    handleChange();
    mediaQuery.addEventListener("change", handleChange);
    return () => mediaQuery.removeEventListener("change", handleChange);
  }, [hydratePreference, refreshSystemMode]);

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      {children}
    </ThemeProvider>
  );
}
