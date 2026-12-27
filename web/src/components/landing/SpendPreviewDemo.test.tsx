import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { SpendPreviewDemo } from "./SpendPreviewDemo";

describe("SpendPreviewDemo", () => {
  it("menampilkan preset awal Rp 50.000 beserta dampaknya", () => {
    render(<SpendPreviewDemo />);

    expect(screen.getByRole("button", { name: "Rp 50.000" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByText("Rp 70.000")).toBeInTheDocument();
    expect(screen.getByText("Rp 220.000")).toBeInTheDocument();
    expect(screen.getByText("Sisa anggaran setelah dicatat: Rp 1.020.000.")).toBeInTheDocument();
  });

  it("menampilkan defisit saat nominal melewati jatah", async () => {
    const user = userEvent.setup();
    render(<SpendPreviewDemo />);

    await user.click(screen.getByRole("button", { name: "Rp 200.000" }));

    expect(screen.getByRole("button", { name: "Rp 200.000" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByText(/^Pengeluaran ini melewati jatah hari ini/)).toBeInTheDocument();
    expect(screen.getByText(/defisit Rp 80.000 dibawa ke hari berikutnya/)).toBeInTheDocument();
    expect(screen.getByText("Rp 70.000")).toBeInTheDocument();
  });
});
