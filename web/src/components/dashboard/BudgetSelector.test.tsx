import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import type { Budget } from "@/types/api";

import { BudgetSelector } from "./BudgetSelector";

const openBudget: Budget = {
  id: "22222222-2222-4222-8222-222222222222",
  name: "Dana Bulanan",
  amount: 3_000_000,
  startDate: "2026-12-01",
  endDate: "2026-12-31",
  activeDays: { type: "EVERY_DAY" },
  allocationMode: "CARRY_FORWARD",
  closedAt: null,
  createdAt: "2026-12-01T00:00:00Z",
  updatedAt: "2026-12-01T00:00:00Z",
};

const closedBudget: Budget = {
  ...openBudget,
  id: "33333333-3333-4333-8333-333333333333",
  name: "Periode Lalu",
  closedAt: "2026-11-30T12:00:00Z",
};

describe("BudgetSelector", () => {
  it("shows active budget, selects another budget, and triggers menu actions", async () => {
    const onSelect = vi.fn();
    const onCreate = vi.fn();
    const onEdit = vi.fn();
    const onComplete = vi.fn();
    const onDelete = vi.fn();
    const user = userEvent.setup();

    render(
      <BudgetSelector
        budgets={[openBudget, closedBudget]}
        activeBudgetId={openBudget.id}
        selectedBudget={openBudget}
        periodRunning
        onSelect={onSelect}
        onCreate={onCreate}
        onEdit={onEdit}
        onComplete={onComplete}
        onDelete={onDelete}
      />,
    );

    fireEvent.mouseDown(screen.getByRole("combobox", { name: "Anggaran aktif" }));
    await user.click(await screen.findByRole("option", { name: "Periode Lalu (ditutup)" }));
    expect(onSelect).toHaveBeenCalledWith(closedBudget.id);

    await user.click(screen.getByRole("button", { name: "Anggaran Baru" }));
    expect(onCreate).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole("button", { name: "Kelola" }));
    await user.click(screen.getByRole("menuitem", { name: "Ubah" }));
    await user.click(screen.getByRole("button", { name: "Kelola" }));
    await user.click(screen.getByRole("menuitem", { name: "Tutup Periode" }));
    await user.click(screen.getByRole("button", { name: "Kelola" }));
    await user.click(screen.getByRole("menuitem", { name: "Hapus" }));

    expect(onEdit).toHaveBeenCalledTimes(1);
    expect(onComplete).toHaveBeenCalledTimes(1);
    expect(onDelete).toHaveBeenCalledTimes(1);
  });

  it("disables mutating menu actions and explains read-only state for a closed budget", async () => {
    const user = userEvent.setup();
    render(
      <BudgetSelector
        budgets={[openBudget, closedBudget]}
        activeBudgetId={closedBudget.id}
        selectedBudget={closedBudget}
        periodRunning={false}
        onSelect={() => undefined}
        onCreate={() => undefined}
        onEdit={() => undefined}
        onComplete={() => undefined}
        onDelete={() => undefined}
      />,
    );

    expect(screen.getByText("Periode ditutup")).toBeInTheDocument();
    expect(screen.getByText(/hanya bisa dibaca dan diekspor/)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Kelola" }));
    expect(screen.getByRole("menuitem", { name: "Ubah" })).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByRole("menuitem", { name: "Tutup Periode" })).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByRole("menuitem", { name: "Hapus" })).not.toHaveAttribute("aria-disabled", "true");
  });

  it("disables Tutup Periode when the period is not running", async () => {
    const user = userEvent.setup();
    render(
      <BudgetSelector
        budgets={[openBudget]}
        activeBudgetId={openBudget.id}
        selectedBudget={openBudget}
        periodRunning={false}
        onSelect={() => undefined}
        onCreate={() => undefined}
        onEdit={() => undefined}
        onComplete={() => undefined}
        onDelete={() => undefined}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Kelola" }));
    expect(screen.getByRole("menuitem", { name: "Tutup Periode" })).toHaveAttribute("aria-disabled", "true");
  });
});
