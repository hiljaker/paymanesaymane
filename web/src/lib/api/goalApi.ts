import type {
  Contribution,
  ContributionMutation,
  Goal,
  GoalCreateInput,
  GoalUpdateInput,
} from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function listGoals(date: string): Promise<Goal[]> {
  const response = await apiClient.get<Envelope<Goal[]>>("/api/v1/goals", { params: { date } });
  return response.data.data;
}

export async function createGoal(input: GoalCreateInput): Promise<Goal> {
  const response = await apiClient.post<Envelope<Goal>>("/api/v1/goals", input);
  return response.data.data;
}

export async function updateGoal(goalId: string, input: GoalUpdateInput): Promise<Goal> {
  const response = await apiClient.patch<Envelope<Goal>>(`/api/v1/goals/${goalId}`, input);
  return response.data.data;
}

export async function deleteGoal(goalId: string): Promise<void> {
  await apiClient.delete(`/api/v1/goals/${goalId}`);
}

export async function listGoalContributions(goalId: string): Promise<Contribution[]> {
  const response = await apiClient.get<Envelope<Contribution[]>>(`/api/v1/goals/${goalId}/contributions`);
  return response.data.data;
}

export interface ContributionInput {
  amount: number;
  occurredOn: string;
  note?: string;
  referenceDate: string;
}

export async function createGoalContribution(
  goalId: string,
  input: ContributionInput,
  idempotencyKey: string,
): Promise<ContributionMutation> {
  const response = await apiClient.post<Envelope<ContributionMutation>>(
    `/api/v1/goals/${goalId}/contributions`,
    input,
    { headers: { "Idempotency-Key": idempotencyKey } },
  );
  return response.data.data;
}

export async function deleteGoalContribution(goalId: string, contributionId: string): Promise<void> {
  await apiClient.delete(`/api/v1/goals/${goalId}/contributions/${contributionId}`);
}
