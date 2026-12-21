import { useState } from "react";

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { formatLongDate } from "@/lib/utils/format";

import { NeoDatePicker } from "./NeoDatePicker";

function Harness({ min, max }: { min?: string; max?: string }) {
  const [value, setValue] = useState("2026-12-10");
  return (
    <div>
      <span data-testid="date-value">{value}</span>
      <NeoDatePicker label="Tanggal" value={value} onValueChange={setValue} min={min} max={max} />
    </div>
  );
}

describe("NeoDatePicker", () => {
  it("opens the Indonesian calendar and selects a date", async () => {
    const user = userEvent.setup();
    render(<Harness />);

    await user.click(screen.getByRole("button", { name: /Tanggal/ }));
    await user.click(screen.getByRole("button", { name: formatLongDate("2026-12-20") }));

    expect(screen.getByTestId("date-value")).toHaveTextContent("2026-12-20");
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("honors min and max bounds", async () => {
    const user = userEvent.setup();
    render(<Harness min="2026-12-05" max="2026-12-20" />);

    await user.click(screen.getByRole("button", { name: /Tanggal/ }));
    expect(screen.getByRole("button", { name: formatLongDate("2026-12-04") })).toBeDisabled();
    expect(screen.getByRole("button", { name: formatLongDate("2026-12-21") })).toBeDisabled();
  });
});
