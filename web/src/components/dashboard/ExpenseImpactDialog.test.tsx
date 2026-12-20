import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { impactFixture } from "@/test/fixtures";

import { ExpenseImpactDialog } from "./ExpenseImpactDialog";

describe("ExpenseImpactDialog", () => {
  it("renders before/after snapshots and next active day impact", () => {
    render(<ExpenseImpactDialog open impact={impactFixture} onClose={() => undefined} />);

    expect(screen.getByText("Tersimpan. Ini dampaknya.")).toBeInTheDocument();
    expect(screen.getByText(/Sebelum: Rp 33\.334/)).toBeInTheDocument();
    expect(screen.getByText(/Sesudah: Rp 3\.334/)).toBeInTheDocument();
    expect(screen.getByText(/Jatah hari aktif berikutnya/)).toHaveTextContent("66.667");
    expect(screen.getByText(/Jatah hari aktif berikutnya/)).toHaveTextContent("36.667");
  });

  it("calls onClose when Tutup clicked", async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    render(<ExpenseImpactDialog open impact={impactFixture} onClose={onClose} />);

    await user.click(screen.getByRole("button", { name: "Tutup" }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("offers Catat Lagi when onRecordAnother is provided", async () => {
    const onRecordAnother = vi.fn();
    const user = userEvent.setup();
    render(
      <ExpenseImpactDialog
        open
        impact={impactFixture}
        onClose={() => undefined}
        onRecordAnother={onRecordAnother}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Catat Lagi" }));
    expect(onRecordAnother).toHaveBeenCalledTimes(1);
  });

  it("uses deletion wording after a delete without Catat Lagi", () => {
    render(<ExpenseImpactDialog open impact={impactFixture} onClose={() => undefined} variant="deleted" />);

    expect(screen.getByText("Dihapus. Ini dampaknya.")).toBeInTheDocument();
    expect(screen.queryByText("Tersimpan. Ini dampaknya.")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Catat Lagi" })).not.toBeInTheDocument();
  });

  it("renders nothing without impact", () => {
    const { container } = render(<ExpenseImpactDialog open impact={null} onClose={() => undefined} />);
    expect(container).toBeEmptyDOMElement();
  });
});
