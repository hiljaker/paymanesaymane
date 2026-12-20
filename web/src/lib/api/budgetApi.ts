import type { Budget, BudgetCreateInput, BudgetState, BudgetUpdateInput, PreviewResult } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function listBudgets(): Promise<Budget[]> {
  const response = await apiClient.get<Envelope<Budget[]>>("/api/v1/budgets");
  return response.data.data;
}

export async function getBudget(budgetId: string): Promise<Budget> {
  const response = await apiClient.get<Envelope<Budget>>(`/api/v1/budgets/${budgetId}`);
  return response.data.data;
}

export async function createBudget(input: BudgetCreateInput): Promise<Budget> {
  const response = await apiClient.post<Envelope<Budget>>("/api/v1/budgets", input);
  return response.data.data;
}

export async function updateBudget(budgetId: string, input: BudgetUpdateInput): Promise<Budget> {
  const response = await apiClient.patch<Envelope<Budget>>(`/api/v1/budgets/${budgetId}`, input);
  return response.data.data;
}

export async function deleteBudget(budgetId: string): Promise<void> {
  await apiClient.delete(`/api/v1/budgets/${budgetId}`);
}

export async function completeBudget(budgetId: string, date: string): Promise<Budget> {
  const response = await apiClient.post<Envelope<Budget>>(`/api/v1/budgets/${budgetId}/complete`, null, {
    params: { date },
  });
  return response.data.data;
}

export async function getBudgetState(budgetId: string, date: string): Promise<BudgetState> {
  const response = await apiClient.get<Envelope<BudgetState>>(`/api/v1/budgets/${budgetId}/state`, {
    params: { date },
  });
  return response.data.data;
}

export async function previewExpense(budgetId: string, amount: number, date: string): Promise<PreviewResult> {
  const response = await apiClient.post<Envelope<PreviewResult>>(`/api/v1/budgets/${budgetId}/preview`, {
    amount,
    date,
  });
  return response.data.data;
}
