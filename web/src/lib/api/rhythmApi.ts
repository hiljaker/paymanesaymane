import type { Progress } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function createDayClosure(date: string, referenceDate: string): Promise<{ date: string }> {
  const response = await apiClient.post<Envelope<{ date: string }>>("/api/v1/day-closures", {
    date,
    referenceDate,
  });
  return response.data.data;
}

export async function deleteDayClosure(date: string): Promise<void> {
  await apiClient.delete(`/api/v1/day-closures/${date}`);
}

export async function getProgress(date: string): Promise<Progress> {
  const response = await apiClient.get<Envelope<Progress>>("/api/v1/progress", { params: { date } });
  return response.data.data;
}
