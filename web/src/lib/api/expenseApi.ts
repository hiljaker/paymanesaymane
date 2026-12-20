import type { Expense, ExpenseCreateInput, ExpenseMutation, ExpenseUpdateInput } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function listExpenses(budgetId: string): Promise<Expense[]> {
  const response = await apiClient.get<Envelope<Expense[]>>(`/api/v1/budgets/${budgetId}/expenses`);
  return response.data.data;
}

export async function createExpense(budgetId: string, input: ExpenseCreateInput): Promise<ExpenseMutation> {
  const response = await apiClient.post<Envelope<ExpenseMutation>>(`/api/v1/budgets/${budgetId}/expenses`, input);
  return response.data.data;
}

export async function updateExpense(expenseId: string, input: ExpenseUpdateInput): Promise<ExpenseMutation> {
  const response = await apiClient.patch<Envelope<ExpenseMutation>>(`/api/v1/expenses/${expenseId}`, input);
  return response.data.data;
}

export async function deleteExpense(expenseId: string, date: string): Promise<ExpenseMutation> {
  const response = await apiClient.delete<Envelope<ExpenseMutation>>(`/api/v1/expenses/${expenseId}`, {
    params: { date },
  });
  return response.data.data;
}
