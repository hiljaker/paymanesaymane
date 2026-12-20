export type ActiveDaysType = "EVERY_DAY" | "WEEKDAYS" | "WEEKENDS" | "CUSTOM";
export type AllocationMode = "CARRY_FORWARD" | "REBALANCE";
export type BudgetStatus = "NOT_STARTED" | "ACTIVE" | "ATTENTION" | "COMPLETED";
export type ExpenseCategory =
  | "Food"
  | "Transport"
  | "Shopping"
  | "Entertainment"
  | "Bills"
  | "Health"
  | "Education"
  | "Other";

export interface User {
  id: string;
  email: string;
  createdAt: string;
  updatedAt: string;
}

export interface ActiveDays {
  type: ActiveDaysType;
  custom?: number[];
}

export interface Budget {
  id: string;
  name: string;
  amount: number;
  startDate: string;
  endDate: string;
  activeDays: ActiveDays;
  allocationMode: AllocationMode;
  closedAt: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface BudgetCreateInput {
  name: string;
  amount: number;
  startDate: string;
  endDate: string;
  activeDays: ActiveDays;
  allocationMode: AllocationMode;
}

export type BudgetUpdateInput = Partial<BudgetCreateInput>;

export interface AllocationDay {
  date: string;
  isEligible: boolean;
  baseAllocation: number;
  carryAdjustment: number;
  allocation: number;
  spent: number;
  remainingAfterDay: number;
}

export interface BudgetState {
  totalBudget: number;
  reservedAmount: number;
  disposablePool: number;
  allocatablePool: number;
  totalSpent: number;
  remainingBudget: number;
  status: BudgetStatus;
  referenceDate: string;
  todayAllocation: number;
  todaySpent: number;
  safeToSpendToday: number;
  deficit: number;
  timeline: AllocationDay[];
}

export interface Expense {
  id: string;
  budgetId: string;
  amount: number;
  occurredOn: string;
  category: ExpenseCategory;
  note: string;
  createdAt: string;
  updatedAt: string;
}

export interface ExpenseCreateInput {
  amount: number;
  occurredOn: string;
  category: ExpenseCategory;
  note?: string;
  referenceDate?: string;
}

export interface ExpenseUpdateInput {
  amount?: number;
  occurredOn?: string;
  category?: ExpenseCategory;
  note?: string;
  referenceDate?: string;
}

export interface StateSnapshot {
  safeToSpendToday: number;
  todayAllocation: number;
  todaySpent: number;
  remainingBudget: number;
  deficit: number;
}

export interface NextActiveDayImpact {
  date: string;
  allocationBefore: number;
  allocationAfter: number;
}

export interface ExpenseImpact {
  referenceDate: string;
  before: StateSnapshot;
  after: StateSnapshot;
  nextActiveDay?: NextActiveDayImpact;
}

export interface ExpenseMutation {
  expense?: Expense;
  state: BudgetState;
  impact?: ExpenseImpact;
}

export interface DayState {
  date: string;
  isEligible: boolean;
  closed: boolean;
  hasExpense: boolean;
}

export interface Week {
  startDate: string;
  endDate: string;
  days: DayState[];
  eligibleDays: number;
  targetDays: number;
  closedCount: number;
  achieved: boolean;
  applicable: boolean;
}

export interface Badge {
  code: string;
  earned: boolean;
}

export interface Progress {
  referenceDate: string;
  week: Week;
  currentWeeklyStreak: number;
  longestWeeklyStreak: number;
  lastClosureDate: string;
  totalClosedDays: number;
  totalNoSpendDays: number;
  badges: Badge[];
  hasActiveBudget: boolean;
}

export interface ExportClosure {
  date: string;
}

export interface ExportData {
  exportedAt: string;
  user: User;
  budgets: Budget[];
  expenses: Expense[];
  dayClosures: ExportClosure[];
}

export interface LoginResult {
  user: User;
  expiresAt: string;
}

export interface MessageResult {
  message: string;
}
