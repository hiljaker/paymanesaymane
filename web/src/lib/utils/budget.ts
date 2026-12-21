import type { Budget } from "@/types/api";

export function isBudgetOpenForUse(budget: Budget, today: string): boolean {
  return budget.closedAt === null && budget.endDate >= today;
}

export function budgetOptionLabel(budget: Budget, today: string): string {
  if (budget.closedAt) {
    return `${budget.name} (ditutup)`;
  }
  if (budget.endDate < today) {
    return `${budget.name} (berakhir)`;
  }
  return budget.name;
}

interface OpenBudgetOptions {
  preferredId?: string | null;
  preferRunning?: boolean;
}

export function pickOpenBudget(
  budgets: Budget[],
  today: string,
  options: OpenBudgetOptions = {},
): Budget | null {
  const open = budgets.filter((budget) => isBudgetOpenForUse(budget, today));
  const preferred = options.preferredId
    ? open.find((budget) => budget.id === options.preferredId)
    : undefined;
  const running = open.find((budget) => budget.startDate <= today && budget.endDate >= today);
  if (preferred && (!options.preferRunning || preferred.startDate <= today)) {
    return preferred;
  }
  return running ?? preferred ?? open[0] ?? null;
}
