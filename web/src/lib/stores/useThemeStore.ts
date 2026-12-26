import { create } from "zustand";

export type ThemeMode = "light" | "dark";
export type ThemePreference = ThemeMode | "system";

const THEME_STORAGE_KEY = "pmsm_theme";
const DARK_QUERY = "(prefers-color-scheme: dark)";

function systemMode(): ThemeMode {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return "light";
  }
  return window.matchMedia(DARK_QUERY).matches ? "dark" : "light";
}

function storedPreference(): ThemePreference {
  if (typeof window === "undefined") {
    return "system";
  }
  const stored = window.localStorage.getItem(THEME_STORAGE_KEY);
  if (stored === "dark") {
    return "dark";
  }
  if (stored === "light") {
    return "light";
  }
  return "system";
}

function resolveMode(preference: ThemePreference): ThemeMode {
  return preference === "system" ? systemMode() : preference;
}

interface ThemeState {
  preference: ThemePreference;
  mode: ThemeMode;
  hydratePreference: () => void;
  setPreference: (preference: ThemePreference) => void;
  setMode: (mode: ThemeMode) => void;
  refreshSystemMode: () => void;
  toggleMode: () => void;
}

export const useThemeStore = create<ThemeState>((set, get) => ({
  // State awal harus sama di server dan hidrasi; preferensi tersimpan dibaca setelah mount.
  preference: "system",
  mode: "light",
  hydratePreference: () => {
    const preference = storedPreference();
    set({ preference, mode: resolveMode(preference) });
  },
  setPreference: (preference) => {
    set({ preference, mode: resolveMode(preference) });
    if (typeof window !== "undefined") {
      window.localStorage.setItem(THEME_STORAGE_KEY, preference);
    }
  },
  setMode: (mode) => {
    get().setPreference(mode);
  },
  refreshSystemMode: () => {
    if (get().preference === "system") {
      set({ mode: systemMode() });
    }
  },
  toggleMode: () => {
    get().setPreference(get().mode === "dark" ? "light" : "dark");
  },
}));
