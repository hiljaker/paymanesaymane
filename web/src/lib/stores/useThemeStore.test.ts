import { beforeEach, describe, expect, it } from "vitest";

import { useThemeStore } from "./useThemeStore";

describe("useThemeStore", () => {
  beforeEach(() => {
    useThemeStore.setState({ preference: "system", mode: "light" });
  });

  it("memakai snapshot awal yang sama dengan server sebelum hidrasi", () => {
    window.localStorage.setItem("pmsm_theme", "dark");

    expect(useThemeStore.getInitialState()).toMatchObject({ preference: "system", mode: "light" });
  });

  it("membaca preferensi tersimpan saat hidrasi", () => {
    window.localStorage.setItem("pmsm_theme", "dark");

    useThemeStore.getState().hydratePreference();

    expect(useThemeStore.getState()).toMatchObject({ preference: "dark", mode: "dark" });
  });

  it("kembali ke mode sistem bila preferensi tersimpan tidak dikenal", () => {
    window.localStorage.setItem("pmsm_theme", "tidak-dikenal");

    useThemeStore.getState().hydratePreference();

    expect(useThemeStore.getState().preference).toBe("system");
  });
});
