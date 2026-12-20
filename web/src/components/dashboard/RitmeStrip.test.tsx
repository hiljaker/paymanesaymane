import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { progressFixture } from "@/test/fixtures";

import { RitmeStrip } from "./RitmeStrip";

describe("RitmeStrip", () => {
  it("shows seven labeled days with visible text status and target progress", () => {
    render(<RitmeStrip week={progressFixture.week} referenceDate="2026-12-23" />);

    expect(screen.getByText("1/5 hari")).toBeInTheDocument();
    expect(screen.getByLabelText(/21 Des.*ditutup/)).toBeInTheDocument();
    expect(screen.getByLabelText(/23 Des.*hari ini/)).toBeInTheDocument();
    expect(screen.getByLabelText(/26 Des.*libur/)).toBeInTheDocument();
    expect(screen.getByLabelText(/22 Des.*terlewat/)).toBeInTheDocument();
    expect(screen.getByLabelText(/25 Des.*akan datang/)).toBeInTheDocument();
    expect(screen.getByText("Tutup")).toBeInTheDocument();
    expect(screen.getByText("Lewat")).toBeInTheDocument();
    expect(screen.getByText("Hari ini")).toBeInTheDocument();
    expect(screen.getAllByText("Libur").length).toBeGreaterThan(0);
    expect(screen.getByText(/4 hari lagi untuk mencapai target/)).toBeInTheDocument();
  });

  it("shows Belanja text for a day with an expense", () => {
    const weekWithExpense = {
      ...progressFixture.week,
      days: progressFixture.week.days.map((day) =>
        day.date === "2026-12-22" ? { ...day, hasExpense: true } : day,
      ),
    };
    render(<RitmeStrip week={weekWithExpense} referenceDate="2026-12-23" />);

    expect(screen.getByLabelText(/22 Des.*ada pengeluaran/)).toBeInTheDocument();
    expect(screen.getByText("Belanja")).toBeInTheDocument();
  });

  it("shows achieved message and empty state when not applicable", () => {
    const { rerender } = render(
      <RitmeStrip
        week={{ ...progressFixture.week, closedCount: 5, achieved: true }}
        referenceDate="2026-12-23"
      />,
    );
    expect(screen.getByText("5/5 hari")).toBeInTheDocument();
    expect(screen.getByText(/Minggu ini rapi/)).toBeInTheDocument();

    rerender(
      <RitmeStrip
        week={{ ...progressFixture.week, applicable: false, eligibleDays: 0, targetDays: 0 }}
        referenceDate="2026-12-23"
      />,
    );
    expect(screen.getByText(/Belum ada minggu aktif/)).toBeInTheDocument();
  });
});
