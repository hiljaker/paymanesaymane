import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { PreviewResult } from "@/types/api";

import { SpendPreviewModal } from "./SpendPreviewModal";

const previewFixture: PreviewResult = {
  referenceDate: "2026-12-21",
  before: {
    safeToSpendToday: 33_334,
    todayAllocation: 33_334,
    todaySpent: 0,
    remainingBudget: 100_000,
    deficit: 0,
  },
  after: {
    safeToSpendToday: 13_334,
    todayAllocation: 33_334,
    todaySpent: 20_000,
    remainingBudget: 80_000,
    deficit: 0,
  },
  nextActiveDay: { date: "2026-12-22", allocationBefore: 66_667, allocationAfter: 46_667 },
  pace: "ON_TRACK",
};

const server = setupServer(
  http.post("http://localhost:8080/api/v1/budgets/budget-1/preview", async ({ request }) => {
    const body = (await request.json()) as { amount: number };
    if (body.amount > 100_000) {
      return HttpResponse.json(
        { error: { code: "BUDGET_ALREADY_CLOSED", message: "closed", requestId: "req-preview-1" } },
        { status: 409 },
      );
    }
    return HttpResponse.json({ data: previewFixture });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("SpendPreviewModal", () => {
  it("shows before/after impact without side effect and records chosen amount", async () => {
    const onRecord = vi.fn();
    const user = userEvent.setup();
    render(
      <SpendPreviewModal
        open
        budgetId="budget-1"
        referenceDate="2026-12-21"
        initialAmount={20_000}
        onClose={() => undefined}
        onRecord={onRecord}
      />,
    );

    expect(screen.queryByRole("button", { name: "Catat sebagai Pengeluaran" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Lihat Dampak" }));
    expect(await screen.findByText("Dampak pratinjau")).toBeInTheDocument();
    expect(screen.getByText(/Aman dibelanjakan hari ini/)).toHaveTextContent("33.334");
    expect(screen.getByText(/Aman dibelanjakan hari ini/)).toHaveTextContent("13.334");
    expect(screen.getByText("Sesuai Laju")).toBeInTheDocument();
    expect(screen.getByText(/Jatah hari aktif berikutnya/)).toHaveTextContent("22 Des");
    expect(screen.getByText(/Jatah hari aktif berikutnya/)).toHaveTextContent("46.667");

    await user.click(screen.getByRole("button", { name: "Catat sebagai Pengeluaran" }));
    expect(onRecord).toHaveBeenCalledWith(20_000);
  });

  it("shows validation error for empty amount and API errors clearly", async () => {
    const user = userEvent.setup();
    render(
      <SpendPreviewModal
        open
        budgetId="budget-1"
        referenceDate="2026-12-21"
        onClose={() => undefined}
        onRecord={() => undefined}
      />,
    );

    await user.click(screen.getByRole("button", { name: "Lihat Dampak" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Nominal pratinjau harus lebih dari 0.");

    await user.type(screen.getByLabelText(/Nominal yang ingin dicek/), "150000");
    await user.click(screen.getByRole("button", { name: "Lihat Dampak" }));
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("Periode anggaran sudah ditutup"));
    expect(screen.queryByRole("button", { name: "Catat sebagai Pengeluaran" })).not.toBeInTheDocument();
  });
});
