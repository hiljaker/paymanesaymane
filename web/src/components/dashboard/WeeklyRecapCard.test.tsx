import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { progressFixture } from "@/test/fixtures";

import { WeeklyRecapCard } from "./WeeklyRecapCard";

describe("WeeklyRecapCard", () => {
  it("shows a three-line summary and can collapse/reopen it without losing it", async () => {
    const user = userEvent.setup();
    render(<WeeklyRecapCard progress={progressFixture} />);

    expect(screen.getByText(/1 dari 5 hari ditinjau/)).toBeInTheDocument();
    expect(screen.getByText("Rentetan terpanjang 1 minggu.")).toBeInTheDocument();
    expect(screen.queryByText(/Rentetan mingguan saat ini 0 minggu/)).not.toBeInTheDocument();
    expect(screen.getByText(/Total 1 hari ditinjau/)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Sembunyikan" }));
    expect(screen.queryByText(/1 dari 5 hari ditinjau/)).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Rapor mingguan" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Tampilkan" }));
    expect(screen.getByText(/1 dari 5 hari ditinjau/)).toBeInTheDocument();
  });

  it("hides when week is not applicable", () => {
    const { container } = render(
      <WeeklyRecapCard
        progress={{ ...progressFixture, week: { ...progressFixture.week, applicable: false } }}
      />,
    );
    expect(container).toBeEmptyDOMElement();
  });
});
