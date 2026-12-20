import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { budgetStateFixture } from "@/test/fixtures";

import { SafeToSpendHero } from "./SafeToSpendHero";

describe("SafeToSpendHero", () => {
  it("shows safe-to-spend amount, status label, and tiles", () => {
    render(<SafeToSpendHero state={budgetStateFixture} canMutate onRecordExpense={() => undefined} />);

    expect(screen.getByTestId("safe-to-spend")).toHaveTextContent("3.334");
    expect(screen.getByText("Aman Berbelanja")).toBeInTheDocument();
    expect(screen.getByText("Jatah hari ini")).toBeInTheDocument();
    expect(screen.getByText("Terpakai hari ini")).toBeInTheDocument();
    expect(screen.getByText("Sisa anggaran")).toBeInTheDocument();
  });

  it("calls onRecordExpense when CTA clicked", async () => {
    const onRecordExpense = vi.fn();
    const user = userEvent.setup();
    render(<SafeToSpendHero state={budgetStateFixture} canMutate onRecordExpense={onRecordExpense} />);

    await user.click(screen.getByRole("button", { name: "Catat Pengeluaran" }));
    expect(onRecordExpense).toHaveBeenCalledTimes(1);
  });

  it("disables CTA and explains closed period", () => {
    render(<SafeToSpendHero state={budgetStateFixture} canMutate={false} onRecordExpense={() => undefined} />);

    expect(screen.getByRole("button", { name: "Catat Pengeluaran" })).toBeDisabled();
    expect(screen.getByText(/Periode sudah ditutup/)).toBeInTheDocument();
  });

  it("shows deficit tile when deficit is positive", () => {
    render(
      <SafeToSpendHero
        state={{ ...budgetStateFixture, status: "ATTENTION", deficit: 5_000, safeToSpendToday: 0 }}
        canMutate
        onRecordExpense={() => undefined}
      />,
    );

    expect(screen.getByText("Perhatian: Defisit")).toBeInTheDocument();
    expect(screen.getByText("Defisit")).toBeInTheDocument();
  });
});
