import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Budget, ExpenseMutation } from "@/types/api";
import { budgetStateFixture, impactFixture } from "@/test/fixtures";

import { loginUser } from "./authApi";
import { listBudgets, updateBudget } from "./budgetApi";
import { ApiError, getErrorMessage } from "./client";
import { createExpense } from "./expenseApi";

const budgetFixture: Budget = {
  id: "22222222-2222-4222-8222-222222222222",
  name: "Dana Bulanan",
  amount: 100_000,
  startDate: "2026-12-21",
  endDate: "2026-12-27",
  activeDays: { type: "EVERY_DAY" },
  allocationMode: "CARRY_FORWARD",
  closedAt: null,
  createdAt: "2026-12-20T00:00:00Z",
  updatedAt: "2026-12-20T00:00:00Z",
};

const expenseFixture = {
  id: "55555555-5555-4555-8555-555555555555",
  budgetId: budgetFixture.id,
  amount: 30_000,
  occurredOn: "2026-12-21",
  category: "Food",
  note: "Makan siang",
  createdAt: "2026-12-21T05:00:00Z",
  updatedAt: "2026-12-21T05:00:00Z",
} as const;

const mutationFixture: ExpenseMutation = {
  expense: expenseFixture,
  state: budgetStateFixture,
  impact: impactFixture,
};

const server = setupServer(
  http.post("http://localhost:8080/api/v1/auth/login", async ({ request }) => {
    const body = (await request.json()) as { email: string; password: string };
    if (body.password !== "password-awal-123") {
      return HttpResponse.json(
        { error: { code: "UNAUTHENTICATED", message: "Email atau kata sandi salah.", requestId: "req-test-1" } },
        { status: 401 },
      );
    }
    return HttpResponse.json({
      data: {
        user: {
          id: "11111111-1111-4111-8111-111111111111",
          email: body.email,
          createdAt: "2026-12-20T00:00:00Z",
          updatedAt: "2026-12-20T00:00:00Z",
        },
        expiresAt: "2026-12-21T00:00:00Z",
      },
    });
  }),
  http.get("http://localhost:8080/api/v1/budgets", () => HttpResponse.json({ data: [budgetFixture] })),
  http.post(`http://localhost:8080/api/v1/budgets/${budgetFixture.id}/expenses`, () =>
    HttpResponse.json({ data: mutationFixture }, { status: 201 }),
  ),
  http.patch(`http://localhost:8080/api/v1/budgets/${budgetFixture.id}`, () =>
    HttpResponse.json(
      {
        error: {
          code: "PERIOD_EXCLUDES_EXPENSES",
          message: "pesan server lama",
          requestId: "req-test-2",
        },
      },
      { status: 400 },
    ),
  ),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

describe("API client with MSW", () => {
  it("returns login data envelope", async () => {
    const result = await loginUser("orang@example.test", "password-awal-123");
    expect(result.user.email).toBe("orang@example.test");
    expect(result.expiresAt).toBe("2026-12-21T00:00:00Z");
  });

  it("maps error envelope to ApiError with code, message, requestId", async () => {
    await expect(loginUser("orang@example.test", "salah")).rejects.toMatchObject({
      name: "ApiError",
      status: 401,
      code: "UNAUTHENTICATED",
      message: "Email atau kata sandi salah.",
      requestId: "req-test-1",
    });

    try {
      await loginUser("orang@example.test", "salah");
    } catch (error) {
      expect(error).toBeInstanceOf(ApiError);
      expect(getErrorMessage(error)).toBe("Email atau kata sandi salah.");
    }
  });

  it("lists budgets through the contract shape", async () => {
    const budgets = await listBudgets();
    expect(budgets).toHaveLength(1);
    expect(budgets[0].name).toBe("Dana Bulanan");
    expect(budgets[0].allocationMode).toBe("CARRY_FORWARD");
  });

  it("creates an expense and returns state/impact before-after contract", async () => {
    const result = await createExpense(budgetFixture.id, {
      amount: 30_000,
      occurredOn: "2026-12-21",
      category: "Food",
      note: "Makan siang",
      referenceDate: "2026-12-21",
    });

    expect(result.expense?.amount).toBe(30_000);
    expect(result.state.safeToSpendToday).toBe(3_334);
    expect(result.impact?.before.safeToSpendToday).toBe(33_334);
    expect(result.impact?.after.safeToSpendToday).toBe(3_334);
    expect(result.impact?.nextActiveDay?.date).toBe("2026-12-22");
  });

  it("overrides known error codes with clear Indonesian guidance", async () => {
    await expect(updateBudget(budgetFixture.id, { startDate: "2026-12-22" })).rejects.toMatchObject({
      code: "PERIOD_EXCLUDES_EXPENSES",
      requestId: "req-test-2",
    });

    try {
      await updateBudget(budgetFixture.id, { startDate: "2026-12-22" });
    } catch (error) {
      expect(getErrorMessage(error)).toContain("tidak mencakup semua pengeluaran");
    }
  });
});
