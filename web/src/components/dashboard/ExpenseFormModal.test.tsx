import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { ExpenseFormModal } from "./ExpenseFormModal";

describe("ExpenseFormModal", () => {
  it("submits amount-first expense with defaults and clears the draft", async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(
      <ExpenseFormModal open referenceDate="2026-12-21" onClose={() => undefined} onSubmit={onSubmit} />,
    );

    const amountInput = screen.getByLabelText(/Nominal/);
    await user.type(amountInput, "25000");
    await user.click(screen.getByRole("button", { name: "Simpan Pengeluaran" }));

    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1));
    expect(onSubmit).toHaveBeenCalledWith({
      amount: 25_000,
      occurredOn: "2026-12-21",
      category: "Food",
      note: "",
      referenceDate: "2026-12-21",
    });
    await waitFor(() => expect(window.localStorage.getItem("pmsm_expense_draft")).toBeNull());
    expect(window.localStorage.getItem("pmsm_last_category")).toBe("Food");
  });

  it("validates that amount is greater than zero and shows server errors", async () => {
    const onSubmit = vi.fn().mockRejectedValue(new Error("Periode anggaran sudah ditutup."));
    const user = userEvent.setup();
    render(
      <ExpenseFormModal open referenceDate="2026-12-21" onClose={() => undefined} onSubmit={onSubmit} />,
    );

    await user.click(screen.getByRole("button", { name: "Simpan Pengeluaran" }));
    expect(await screen.findByText("Nominal harus lebih dari 0.")).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();

    await user.type(screen.getByLabelText(/Nominal/), "10000");
    await user.click(screen.getByRole("button", { name: "Simpan Pengeluaran" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Periode anggaran sudah ditutup.");
  });

  it("restores a saved draft (including its category) instead of only the last category", () => {
    window.localStorage.setItem("pmsm_last_category", "Health");
    window.localStorage.setItem(
      "pmsm_expense_draft",
      JSON.stringify({ amount: 15_000, occurredOn: "2026-12-20", category: "Transport", note: "Bensin" }),
    );

    render(
      <ExpenseFormModal open referenceDate="2026-12-21" onClose={() => undefined} onSubmit={vi.fn()} />,
    );

    expect(screen.getByLabelText(/Nominal/)).toHaveValue("Rp 15.000");
    expect(screen.getByLabelText("Catatan (opsional)")).toHaveValue("Bensin");
    expect(screen.getByRole("combobox", { name: "Kategori" })).toHaveTextContent("Transport");
  });

  it("uses the last category when there is no draft", () => {
    window.localStorage.setItem("pmsm_last_category", "Health");

    render(
      <ExpenseFormModal open referenceDate="2026-12-21" onClose={() => undefined} onSubmit={vi.fn()} />,
    );

    expect(screen.getByRole("combobox", { name: "Kategori" })).toHaveTextContent("Kesehatan");
  });

  it("validates that the date stays inside the budget period", async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(
      <ExpenseFormModal
        open
        referenceDate="2026-12-21"
        periodStartDate="2026-12-01"
        periodEndDate="2026-12-20"
        onClose={() => undefined}
        onSubmit={onSubmit}
      />,
    );

    await user.type(screen.getByLabelText(/Nominal/), "10000");
    await user.click(screen.getByRole("button", { name: "Simpan Pengeluaran" }));
    expect(await screen.findByText(/Tanggal maksimal 20 Des 2026/)).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: /Tanggal/ })).toBeInTheDocument();
  });

  it("prefills values when editing an existing expense", () => {
    render(
      <ExpenseFormModal
        open
        referenceDate="2026-12-21"
        expense={{
          id: "44444444-4444-4444-8444-444444444444",
          budgetId: "22222222-2222-4222-8222-222222222222",
          amount: 42_000,
          occurredOn: "2026-12-19",
          category: "Shopping",
          note: "Kaos",
          createdAt: "2026-12-19T10:00:00Z",
          updatedAt: "2026-12-19T10:00:00Z",
        }}
        onClose={() => undefined}
        onSubmit={vi.fn()}
      />,
    );

    expect(screen.getByRole("heading", { name: "Ubah Pengeluaran" })).toBeInTheDocument();
    expect(screen.getByLabelText(/Nominal/)).toHaveValue("Rp 42.000");
    expect(screen.getByLabelText("Catatan (opsional)")).toHaveValue("Kaos");
    expect(screen.getByRole("button", { name: "Simpan Perubahan" })).toBeInTheDocument();
  });
});
