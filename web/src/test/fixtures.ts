import type { BudgetState, ExpenseImpact, Progress } from "@/types/api";

export const budgetStateFixture: BudgetState = {
  totalBudget: 100_000,
  reservedAmount: 0,
  disposablePool: 100_000,
  allocatablePool: 100_000,
  totalSpent: 30_000,
  remainingBudget: 70_000,
  status: "ACTIVE",
  referenceDate: "2026-12-21",
  todayAllocation: 33_334,
  todaySpent: 30_000,
  safeToSpendToday: 3_334,
  deficit: 0,
  timeline: [
    {
      date: "2026-12-21",
      isEligible: true,
      baseAllocation: 33_334,
      carryAdjustment: 0,
      allocation: 33_334,
      spent: 30_000,
      remainingAfterDay: 70_000,
    },
    {
      date: "2026-12-22",
      isEligible: true,
      baseAllocation: 33_333,
      carryAdjustment: 3_334,
      allocation: 36_667,
      spent: 0,
      remainingAfterDay: 70_000,
    },
  ],
};

export const impactFixture: ExpenseImpact = {
  referenceDate: "2026-12-21",
  before: {
    safeToSpendToday: 33_334,
    todayAllocation: 33_334,
    todaySpent: 0,
    remainingBudget: 100_000,
    deficit: 0,
  },
  after: {
    safeToSpendToday: 3_334,
    todayAllocation: 33_334,
    todaySpent: 30_000,
    remainingBudget: 70_000,
    deficit: 0,
  },
  nextActiveDay: {
    date: "2026-12-22",
    allocationBefore: 66_667,
    allocationAfter: 36_667,
  },
};

export const progressFixture: Progress = {
  referenceDate: "2026-12-23",
  week: {
    startDate: "2026-12-21",
    endDate: "2026-12-27",
    days: [
      { date: "2026-12-21", isEligible: true, closed: true, hasExpense: true },
      { date: "2026-12-22", isEligible: true, closed: false, hasExpense: false },
      { date: "2026-12-23", isEligible: true, closed: false, hasExpense: false },
      { date: "2026-12-24", isEligible: true, closed: false, hasExpense: false },
      { date: "2026-12-25", isEligible: true, closed: false, hasExpense: false },
      { date: "2026-12-26", isEligible: false, closed: false, hasExpense: false },
      { date: "2026-12-27", isEligible: false, closed: false, hasExpense: false },
    ],
    eligibleDays: 5,
    targetDays: 5,
    closedCount: 1,
    achieved: false,
    applicable: true,
  },
  currentWeeklyStreak: 0,
  longestWeeklyStreak: 1,
  lastClosureDate: "2026-12-21",
  totalClosedDays: 1,
  totalNoSpendDays: 0,
  badges: [
    { code: "first_closure", earned: true },
    { code: "rhythm_week", earned: false },
    { code: "streak_3", earned: false },
    { code: "streak_8", earned: false },
    { code: "closed_50", earned: false },
  ],
  hasActiveBudget: true,
};
