import type { ExportData } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function exportAccountData(): Promise<ExportData> {
  const response = await apiClient.get<Envelope<ExportData>>("/api/v1/export");
  return response.data.data;
}

export async function exportBudgetCsv(budgetId: string): Promise<Blob> {
  const response = await apiClient.get<Blob>(`/api/v1/budgets/${budgetId}/export.csv`, {
    responseType: "blob",
  });
  return response.data;
}

export async function deleteAccount(password: string): Promise<void> {
  await apiClient.delete("/api/v1/me", { data: { password } });
}
