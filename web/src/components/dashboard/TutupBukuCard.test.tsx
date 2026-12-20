import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { TutupBukuCard } from "./TutupBukuCard";

describe("TutupBukuCard", () => {
  it("closes today with one click", async () => {
    const onCloseToday = vi.fn();
    const user = userEvent.setup();
    render(
      <TutupBukuCard
        closedToday={false}
        enabled
        pending={false}
        onCloseToday={onCloseToday}
        onUndoToday={() => undefined}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Tutup Buku" }));
    expect(onCloseToday).toHaveBeenCalledTimes(1);
  });

  it("offers Buka lagi when closed and shows disabled note when period unavailable", async () => {
    const onUndoToday = vi.fn();
    const user = userEvent.setup();
    const { rerender } = render(
      <TutupBukuCard
        closedToday
        enabled
        pending={false}
        onCloseToday={() => undefined}
        onUndoToday={onUndoToday}
      />,
    );
    expect(screen.getByText("Hari ini tertutup")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Buka lagi" }));
    expect(onUndoToday).toHaveBeenCalledTimes(1);

    rerender(
      <TutupBukuCard
        closedToday={false}
        enabled={false}
        disabledNote="Periode anggaran sudah ditutup."
        pending={false}
        onCloseToday={() => undefined}
        onUndoToday={() => undefined}
      />,
    );
    expect(screen.getByText("Periode anggaran sudah ditutup.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Tutup Buku" })).not.toBeInTheDocument();
  });
});
