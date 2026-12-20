import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { NeoCurrencyInput } from "./NeoCurrencyInput";

describe("NeoCurrencyInput", () => {
  it("parses integer Rupiah input and reports numeric value", async () => {
    const onValueChange = vi.fn();
    const user = userEvent.setup();
    render(<NeoCurrencyInput label="Nominal" value={undefined} onValueChange={onValueChange} />);

    const input = screen.getByLabelText(/Nominal/);
    await user.type(input, "30000");

    expect(onValueChange).toHaveBeenLastCalledWith(30000);
    expect(input).toHaveValue("Rp 30.000");
  });

  it("shows error helper text", () => {
    render(
      <NeoCurrencyInput
        label="Nominal"
        value={1000}
        onValueChange={() => undefined}
        error
        helperText="Nominal harus lebih dari 0."
      />,
    );

    expect(screen.getByText("Nominal harus lebih dari 0.")).toBeInTheDocument();
  });
});
