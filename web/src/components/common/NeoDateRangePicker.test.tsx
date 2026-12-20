import { useState } from "react";

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { formatLongDate } from "@/lib/utils/format";

import { NeoDateRangePicker, type DateRangePreset } from "./NeoDateRangePicker";

function Harness({
  initial = { start: "2026-12-10", end: "2026-12-15" },
  onChangeSpy,
  min,
  max,
  allowEmpty = false,
  presets,
}: {
  initial?: { start: string; end: string };
  onChangeSpy?: (range: { start: string; end: string }) => void;
  min?: string;
  max?: string;
  allowEmpty?: boolean;
  presets?: readonly DateRangePreset[];
}) {
  const [value, setValue] = useState(initial);
  return (
    <div>
      <span data-testid="range-value">{`${value.start}|${value.end}`}</span>
      <NeoDateRangePicker
        value={value}
        onChange={(next) => {
          setValue(next);
          onChangeSpy?.(next);
        }}
        min={min}
        max={max}
        allowEmpty={allowEmpty}
        presets={presets}
      />
    </div>
  );
}

describe("NeoDateRangePicker", () => {
  it("selects a range by clicking two dates", async () => {
    const user = userEvent.setup();
    const onChangeSpy = vi.fn();
    render(<Harness onChangeSpy={onChangeSpy} />);

    await user.click(screen.getByRole("button", { name: /Tanggal mulai/ }));
    expect(screen.getByRole("dialog", { name: /Desember 2026/ })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-12")) }));
    expect(screen.getByText("Pilih tanggal akhir.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-18")) }));

    expect(onChangeSpy).toHaveBeenCalledWith({ start: "2026-12-12", end: "2026-12-18" });
    expect(screen.getByTestId("range-value")).toHaveTextContent("2026-12-12|2026-12-18");
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("updates the end date directly when Tanggal selesai is clicked", async () => {
    const user = userEvent.setup();
    const onChangeSpy = vi.fn();
    render(<Harness onChangeSpy={onChangeSpy} />);

    await user.click(screen.getByRole("button", { name: /Tanggal selesai/ }));
    await user.click(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-18")) }));

    expect(onChangeSpy).toHaveBeenCalledWith({ start: "2026-12-10", end: "2026-12-18" });
    expect(screen.getByTestId("range-value")).toHaveTextContent("2026-12-10|2026-12-18");
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("normalizes when the chosen end date is earlier than the start", async () => {
    const user = userEvent.setup();
    const onChangeSpy = vi.fn();
    render(<Harness onChangeSpy={onChangeSpy} />);

    await user.click(screen.getByRole("button", { name: /Tanggal selesai/ }));
    await user.click(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-08")) }));

    expect(onChangeSpy).toHaveBeenCalledWith({ start: "2026-12-08", end: "2026-12-10" });
  });

  it("disables dates outside min and max", async () => {
    const user = userEvent.setup();
    render(<Harness min="2026-12-05" max="2026-12-20" />);

    await user.click(screen.getByRole("button", { name: /Tanggal mulai/ }));
    expect(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-03")) })).toBeDisabled();
    expect(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-25")) })).toBeDisabled();
    expect(screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-10")) })).toBeEnabled();
  });

  it("applies presets and clears an allowed empty range", async () => {
    const user = userEvent.setup();
    const onChangeSpy = vi.fn();
    const presets: DateRangePreset[] = [
      { label: "Rentang uji", resolve: () => ({ start: "2026-12-01", end: "2026-12-07" }) },
    ];
    render(<Harness onChangeSpy={onChangeSpy} allowEmpty presets={presets} />);

    await user.click(screen.getByRole("button", { name: /Tanggal mulai/ }));
    await user.click(screen.getByRole("button", { name: "Rentang uji" }));
    expect(onChangeSpy).toHaveBeenLastCalledWith({ start: "2026-12-01", end: "2026-12-07" });

    await user.click(screen.getByRole("button", { name: /Tanggal mulai/ }));
    await user.click(screen.getByRole("button", { name: "Hapus rentang" }));
    expect(onChangeSpy).toHaveBeenLastCalledWith({ start: "", end: "" });
    expect(screen.getByTestId("range-value")).toHaveTextContent("|");
  });

  it("supports keyboard selection with arrow keys and Enter", async () => {
    const user = userEvent.setup();
    const onChangeSpy = vi.fn();
    render(<Harness onChangeSpy={onChangeSpy} />);

    await user.click(screen.getByRole("button", { name: /Tanggal mulai/ }));
    const selectedDay = screen.getByRole("button", { name: new RegExp(formatLongDate("2026-12-10")) });
    expect(selectedDay).toHaveFocus();
    await user.keyboard("{ArrowRight}{Enter}{ArrowRight}{Enter}");

    expect(onChangeSpy).toHaveBeenCalledWith({ start: "2026-12-11", end: "2026-12-12" });
  });
});
