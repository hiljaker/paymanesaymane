import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { progressFixture } from "@/test/fixtures";

import { WeeklyRecapCard } from "./WeeklyRecapCard";

describe("WeeklyRecapCard", () => {
  it("shows three-line summary and can be dismissed with Nanti", async () => {
    const user = userEvent.setup();
    render(<WeeklyRecapCard progress={progressFixture} />);

    expect(screen.getByText(/1 dari 5 hari ditinjau/)).toBeInTheDocument();
    expect(screen.getByText(/Streak mingguan saat ini 0 minggu/)).toBeInTheDocument();
    expect(screen.getByText(/Total 1 hari ditinjau/)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Nanti" }));
    expect(screen.queryByRole("heading", { name: "Rapor mingguan" })).not.toBeInTheDocument();
  });

  it("expands rincian badge details", async () => {
    const user = userEvent.setup();
    render(<WeeklyRecapCard progress={progressFixture} />);

    await user.click(screen.getByRole("button", { name: "Lihat rincian" }));
    expect(screen.getByText(/Langkah Pertama \(didapat\)/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Tutup rincian" })).toHaveAttribute("aria-expanded", "true");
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
