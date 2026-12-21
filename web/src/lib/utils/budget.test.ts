import { describe, expect, it } from "vitest";

import type { Budget } from "@/types/api";

import { budgetOptionLabel, isBudgetOpenForUse, pickOpenBudget } from "./budget";

const baseBudget: Budget = {
  id: "11111111-1111-4111-8111-111111111111",
  name: "Dana Bulanan",
  amount: 1_000_000,
  startDate: "2026-12-01",
  endDate: "2026-12-31",
  activeDays: { type: "EVERY_DAY" },
  allocationMode: "CARRY_FORWARD",
  closedAt: null,
  createdAt: "2026-12-01T00:00:00Z",
  updatedAt: "2026-12-01T00:00:00Z",
};

describe("budget availability", () => {
  it("accepts an open budget that has not ended", () => {
    expect(isBudgetOpenForUse(baseBudget, "2026-12-21")).toBe(true);
    expect(budgetOptionLabel(baseBudget, "2026-12-21")).toBe("Dana Bulanan");
  });

  it("rejects a closed budget and labels it ditutup", () => {
    const closed = { ...baseBudget, closedAt: "2026-12-10T00:00:00Z" };
    expect(isBudgetOpenForUse(closed, "2026-12-21")).toBe(false);
    expect(budgetOptionLabel(closed, "2026-12-21")).toBe("Dana Bulanan (ditutup)");
  });

  it("rejects an ended budget and labels it berakhir", () => {
    expect(isBudgetOpenForUse(baseBudget, "2027-01-01")).toBe(false);
    expect(budgetOptionLabel(baseBudget, "2027-01-01")).toBe("Dana Bulanan (berakhir)");
  });

  it("prefers a running budget when the default is a future budget", () => {
    const future = {
      ...baseBudget,
      id: "22222222-2222-4222-8222-222222222222",
      name: "Belum Mulai",
      startDate: "2026-12-25",
      endDate: "2027-01-05",
    };
    expect(pickOpenBudget([future, baseBudget], "2026-12-21", { preferredId: future.id, preferRunning: true })?.id).toBe(baseBudget.id);
  });

  it("honors a preferred open budget unless running preference is required", () => {
    const future = {
      ...baseBudget,
      id: "22222222-2222-4222-8222-222222222222",
      name: "Belum Mulai",
      startDate: "2026-12-25",
      endDate: "2027-01-05",
    };
    expect(pickOpenBudget([future, baseBudget], "2026-12-21", { preferredId: future.id })?.id).toBe(future.id);
  });
});
