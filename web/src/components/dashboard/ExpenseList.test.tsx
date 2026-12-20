import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import type { Expense } from "@/types/api";

import { ExpenseList } from "./ExpenseList";

function makeExpense(index: number, overrides: Partial<Expense> = {}): Expense {
  return {
    id: `00000000-0000-4000-8000-${String(index).padStart(12, "0")}`,
    budgetId: "22222222-2222-4222-8222-222222222222",
    amount: index * 1_000,
    occurredOn: `2026-12-${String(Math.min(index, 28)).padStart(2, "0")}`,
    category: index % 2 === 0 ? "Food" : "Transport",
    note: `Catatan ${index}`,
    createdAt: `2026-12-${String(Math.min(index, 28)).padStart(2, "0")}T10:00:00Z`,
    updatedAt: `2026-12-${String(Math.min(index, 28)).padStart(2, "0")}T10:00:00Z`,
    ...overrides,
  };
}

describe("ExpenseList", () => {
  it("shows the latest five by default and loads more", async () => {
    const user = userEvent.setup();
    const expenses = Array.from({ length: 7 }, (_, index) => makeExpense(index + 1, { note: `Pengeluaran ${index + 1}` }));
    render(<ExpenseList expenses={expenses} canMutate onEdit={vi.fn()} onDelete={vi.fn()} />);

    expect(screen.getByText("Pengeluaran 7")).toBeInTheDocument();
    expect(screen.queryByText("Pengeluaran 1")).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Muat 2 lagi (2 tersisa)" }));
    expect(screen.getByText("Pengeluaran 1")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Muat .* lagi/ })).not.toBeInTheDocument();
  });

  it("filters by search and category and resets", async () => {
    const user = userEvent.setup();
    const expenses = [
      makeExpense(1, { note: "Kopi kantor", category: "Food" }),
      makeExpense(2, { note: "Bensin motor", category: "Transport" }),
    ];
    render(<ExpenseList expenses={expenses} canMutate onEdit={vi.fn()} onDelete={vi.fn()} />);

    await user.click(screen.getByRole("button", { name: "Cari & filter" }));
    await user.type(screen.getByLabelText("Cari pengeluaran"), "bensin");
    expect(screen.getByText("Bensin motor")).toBeInTheDocument();
    expect(screen.queryByText("Kopi kantor")).not.toBeInTheDocument();
    expect(screen.getByText("1 dari 2 catatan")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Reset filter" }));
    expect(screen.getByText("Kopi kantor")).toBeInTheDocument();
    expect(screen.getByText("2 catatan")).toBeInTheDocument();
  });

  it("filters by date range and supports clearing it", async () => {
    const user = userEvent.setup();
    const expenses = [
      makeExpense(1, { note: "Awal bulan", occurredOn: "2026-12-02" }),
      makeExpense(2, { note: "Tengah bulan", occurredOn: "2026-12-15" }),
      makeExpense(3, { note: "Akhir bulan", occurredOn: "2026-12-28" }),
    ];
    render(
      <ExpenseList
        expenses={expenses}
        canMutate
        periodStartDate="2026-12-01"
        periodEndDate="2026-12-31"
        onEdit={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Cari & filter" }));
    await user.click(screen.getByRole("button", { name: "Filter tanggal" }));
    await user.click(screen.getByRole("button", { name: /Dari tanggal/ }));
    await user.click(screen.getByRole("button", { name: "Bulan ini" }));
    expect(screen.getByText("Awal bulan")).toBeInTheDocument();
    expect(screen.getByText("Akhir bulan")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Dari tanggal/ }));
    await user.click(screen.getByRole("button", { name: "Hapus tanggal" }));
    expect(screen.getByText("3 catatan")).toBeInTheDocument();
  });
});
