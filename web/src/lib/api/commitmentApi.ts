import type { ExpenseMutation, Occurrence, PlannedItem, PlannedItemCreateInput, PlannedItemUpdateInput } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function listPlannedItems(): Promise<PlannedItem[]> {
  const response = await apiClient.get<Envelope<PlannedItem[]>>("/api/v1/planned-items");
  return response.data.data;
}

export async function createPlannedItem(input: PlannedItemCreateInput): Promise<PlannedItem> {
  const response = await apiClient.post<Envelope<PlannedItem>>("/api/v1/planned-items", input);
  return response.data.data;
}

export async function updatePlannedItem(itemId: string, input: PlannedItemUpdateInput): Promise<PlannedItem> {
  const response = await apiClient.patch<Envelope<PlannedItem>>(`/api/v1/planned-items/${itemId}`, input);
  return response.data.data;
}

export async function deletePlannedItem(itemId: string): Promise<void> {
  await apiClient.delete(`/api/v1/planned-items/${itemId}`);
}

export async function listOccurrences(from: string, to: string, date: string): Promise<Occurrence[]> {
  const response = await apiClient.get<Envelope<Occurrence[]>>("/api/v1/planned-items/occurrences", {
    params: { from, to, date },
  });
  return response.data.data;
}

export async function payOccurrence(itemId: string, date: string, referenceDate: string): Promise<ExpenseMutation> {
  const response = await apiClient.post<Envelope<ExpenseMutation>>(
    `/api/v1/planned-items/${itemId}/occurrences/${date}/pay`,
    { referenceDate },
  );
  return response.data.data;
}

export async function skipOccurrence(itemId: string, date: string): Promise<void> {
  await apiClient.post(`/api/v1/planned-items/${itemId}/occurrences/${date}/skip`);
}

export async function unskipOccurrence(itemId: string, date: string): Promise<void> {
  await apiClient.delete(`/api/v1/planned-items/${itemId}/occurrences/${date}/skip`);
}
