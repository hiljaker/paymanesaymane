import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { addDays, todayLocalDate } from "@/lib/utils/format";

import { BudgetFormModal } from "./BudgetFormModal";

describe("BudgetFormModal", () => {
  it("validates required name and shows a clear error", async () => {
    const user = userEvent.setup();
    render(<BudgetFormModal open onClose={() => undefined} onSubmit={vi.fn()} />);

    await user.click(screen.getByRole("button", { name: "Buat Anggaran" }));

    expect(await screen.findByText("Nama anggaran wajib diisi.")).toBeInTheDocument();
  });

  it("applies the weekly template and submits a valid budget", async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<BudgetFormModal open onClose={() => undefined} onSubmit={onSubmit} />);

    await user.click(screen.getByRole("button", { name: "Template Mingguan" }));
    await user.type(screen.getByLabelText("Nama anggaran"), "Dana Mingguan");
    await user.click(screen.getByRole("button", { name: "Buat Anggaran" }));

    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1));
    expect(onSubmit).toHaveBeenCalledWith({
      name: "Dana Mingguan",
      amount: 3_000_000,
      startDate: todayLocalDate(),
      endDate: addDays(todayLocalDate(), 6),
      activeDays: { type: "EVERY_DAY" },
      allocationMode: "REBALANCE",
    });
  });

  it("shows API errors returned by onSubmit", async () => {
    const onSubmit = vi.fn().mockRejectedValue(new Error("Periode baru tidak mencakup semua pengeluaran yang sudah tercatat."));
    const user = userEvent.setup();
    render(<BudgetFormModal open onClose={() => undefined} onSubmit={onSubmit} />);

    await user.type(screen.getByLabelText("Nama anggaran"), "Dana Bulanan");
    await user.click(screen.getByRole("button", { name: "Buat Anggaran" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("Periode baru tidak mencakup semua pengeluaran");
  });

  it("loads existing budget values in edit mode without templates", () => {
    render(
      <BudgetFormModal
        open
        budget={{
          id: "22222222-2222-4222-8222-222222222222",
          name: "Dana Bulanan",
          amount: 3_000_000,
          startDate: "2026-12-01",
          endDate: "2026-12-31",
          activeDays: { type: "WEEKDAYS" },
          allocationMode: "CARRY_FORWARD",
          closedAt: null,
          createdAt: "2026-12-01T00:00:00Z",
          updatedAt: "2026-12-01T00:00:00Z",
        }}
        onClose={() => undefined}
        onSubmit={vi.fn()}
      />,
    );

    expect(screen.getByRole("heading", { name: "Ubah Anggaran" })).toBeInTheDocument();
    expect(screen.getByLabelText("Nama anggaran")).toHaveValue("Dana Bulanan");
    expect(screen.queryByRole("button", { name: "Template 30 Hari" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Simpan Perubahan" })).toBeInTheDocument();
  });
});
