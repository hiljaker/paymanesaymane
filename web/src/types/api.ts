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

export type PlannedDirection = "expense" | "income";
export type PlannedFrequency = "FIXED" | "WEEKLY" | "MONTHLY" | "YEARLY";
export type OccurrenceStatus = "PLANNED" | "PAID" | "SKIPPED" | "OVERDUE";

export interface PlannedItem {
  id: string;
  budgetId: string | null;
  direction: PlannedDirection;
  name: string;
  amount: number;
  category: ExpenseCategory;
  note: string;
  frequency: PlannedFrequency;
  interval: number;
  startDate: string;
  endDate: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface PlannedItemCreateInput {
  direction: PlannedDirection;
  budgetId?: string | null;
  name: string;
  amount: number;
  category?: ExpenseCategory;
  note?: string;
  frequency: PlannedFrequency;
  interval: number;
  startDate: string;
  endDate?: string | null;
}

export interface PlannedItemUpdateInput {
  direction?: PlannedDirection;
  budgetId?: string | null;
  name?: string;
  amount?: number;
  category?: ExpenseCategory;
  note?: string;
  frequency?: PlannedFrequency;
  interval?: number;
  startDate?: string;
  endDate?: string | null;
}

export interface Occurrence {
  plannedItemId: string;
  budgetId: string | null;
  direction: PlannedDirection;
  name: string;
  amount: number;
  category: ExpenseCategory;
  note: string;
  date: string;
  status: OccurrenceStatus;
  expenseId: string | null;
}

export type GoalStatus = "ACTIVE" | "ARCHIVED";

export interface GoalProgress {
  savedAmount: number;
  remainingAmount: number;
  progressBps: number;
  achieved: boolean;
  overdue: boolean;
  shortfallAmount: number;
}

export interface Goal {
  id: string;
  name: string;
  targetAmount: number;
  targetDate: string;
  contributionPerPeriod: number;
  budgetId: string | null;
  status: GoalStatus;
  progress: GoalProgress;
  createdAt: string;
  updatedAt: string;
}

export interface GoalCreateInput {
  name: string;
  targetAmount: number;
  targetDate: string;
  contributionPerPeriod?: number;
  budgetId?: string | null;
}

export interface GoalUpdateInput {
  name?: string;
  targetAmount?: number;
  targetDate?: string;
  contributionPerPeriod?: number;
  budgetId?: string | null;
  status?: GoalStatus;
}

export interface Contribution {
  id: string;
  goalId: string;
  amount: number;
  occurredOn: string;
  note: string;
  createdAt: string;
}

export interface ContributionMutation {
  contribution: Contribution;
  progress: GoalProgress;
}

export type PreviewPace = "ON_TRACK" | "AT_RISK" | "OVER";

export interface PreviewResult {
  referenceDate: string;
  before: StateSnapshot;
  after: StateSnapshot;
  nextActiveDay?: NextActiveDayImpact;
  pace: PreviewPace;
}

export type ImportAmountMode = "SINGLE_AMOUNT" | "DEBIT_CREDIT";
export type ImportDateFormat = "DD/MM/YYYY" | "DD-MM-YYYY" | "YYYY-MM-DD" | "MM/DD/YYYY";
export type ImportNumberFormat = "id" | "en";
export type ImportBatchStatus = "uploaded" | "previewed" | "committed" | "undone";
export type ImportPreviewStatus = "valid" | "error" | "duplicate" | "ignored";

export interface ImportMapping {
  dateColumn: string;
  descriptionColumn: string;
  amountMode: ImportAmountMode;
  amountColumn?: string;
  debitColumn?: string;
  creditColumn?: string;
  dateFormat: ImportDateFormat;
  numberFormat: ImportNumberFormat;
}

export interface ImportUploadResponse {
  id: string;
  budgetId: string;
  filename: string;
  status: ImportBatchStatus;
  columns: string[];
  rowCount: number;
  sampleRows: string[][];
  createdAt: string;
}

export interface ImportPreviewRow {
  rowNumber: number;
  date: string;
  amount: number;
  description: string;
  normalizedDescription: string;
  status: ImportPreviewStatus;
  errorCode?: string;
  errorMessage?: string;
  fingerprint?: string;
}

export interface ImportPreviewResponse {
  batchId: string;
  columns: string[];
  rows: ImportPreviewRow[];
  validCount: number;
  errorCount: number;
  duplicateCount: number;
  ignoredCount: number;
}

export interface ImportCommitSummary {
  batchId: string;
  status: string;
  createdCount: number;
  skippedCount: number;
  totalSelected: number;
  expenseIds: string[];
}

export interface ImportUndoSummary {
  batchId: string;
  status: string;
  deletedCount: number;
}

export interface ImportBatch {
  id: string;
  budgetId: string;
  filename: string;
  status: ImportBatchStatus;
  columns: string[];
  rowCount: number;
  createdAt: string;
  updatedAt: string;
  committedAt: string | null;
  undoneAt: string | null;
}

export interface ImportListResponse {
  items: ImportBatch[];
  nextCursor: string;
}

export interface NotificationPreferences {
  dailyCloseEnabled: boolean;
  dailyCloseTime: string;
  billReminderEnabled: boolean;
  billReminderDays: number;
  weeklyRecapEnabled: boolean;
  quietHoursStart: string;
  quietHoursEnd: string;
  timezone: string;
  updatedAt: string;
}

export interface PushSubscriptionInfo {
  id: string;
  endpoint: string;
  active: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface PushTestResult {
  sent: number;
  failed: number;
}
