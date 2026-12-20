import type {
  NotificationPreferences,
  PushSubscriptionInfo,
  PushTestResult,
} from "@/types/api";

import { apiClient, type Envelope } from "./client";

export interface PushSubscribeInput {
  endpoint: string;
  keys: { p256dh: string; auth: string };
  userAgent?: string;
}

export async function getNotificationPreferences(): Promise<NotificationPreferences> {
  const response = await apiClient.get<Envelope<NotificationPreferences>>("/api/v1/notification-preferences");
  return response.data.data;
}

export async function updateNotificationPreferences(input: Omit<NotificationPreferences, "updatedAt">): Promise<NotificationPreferences> {
  const response = await apiClient.put<Envelope<NotificationPreferences>>("/api/v1/notification-preferences", input);
  return response.data.data;
}

export async function getVapidPublicKey(): Promise<string> {
  const response = await apiClient.get<Envelope<{ publicKey: string }>>("/api/v1/push/vapid-public-key");
  return response.data.data.publicKey;
}

export async function subscribePush(input: PushSubscribeInput): Promise<PushSubscriptionInfo> {
  const response = await apiClient.post<Envelope<PushSubscriptionInfo>>("/api/v1/push/subscriptions", input);
  return response.data.data;
}

export async function unsubscribePush(subscriptionId: string): Promise<void> {
  await apiClient.delete(`/api/v1/push/subscriptions/${subscriptionId}`);
}

export async function sendTestPush(): Promise<PushTestResult> {
  const response = await apiClient.post<Envelope<PushTestResult>>("/api/v1/push/test");
  return response.data.data;
}
