import { create } from "zustand";

export type ThemeMode = "light" | "dark";

function storedMode(): ThemeMode {
  if (typeof window === "undefined") {
    return "light";
  }
  return window.localStorage.getItem("pmsm_theme") === "dark" ? "dark" : "light";
}

interface ThemeState {
  mode: ThemeMode;
  setMode: (mode: ThemeMode) => void;
  toggleMode: () => void;
}

export const useThemeStore = create<ThemeState>((set, get) => ({
  mode: storedMode(),
  setMode: (mode) => {
    set({ mode });
    if (typeof window !== "undefined") {
      window.localStorage.setItem("pmsm_theme", mode);
    }
  },
  toggleMode: () => {
    get().setMode(get().mode === "dark" ? "light" : "dark");
  },
}));
