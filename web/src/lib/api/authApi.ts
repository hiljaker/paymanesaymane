import type { LoginResult, MessageResult, User } from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function registerUser(email: string, password: string): Promise<User> {
  const response = await apiClient.post<Envelope<{ user: User }>>("/api/v1/auth/register", { email, password });
  return response.data.data.user;
}

export async function loginUser(email: string, password: string): Promise<LoginResult> {
  const response = await apiClient.post<Envelope<LoginResult>>("/api/v1/auth/login", { email, password });
  return response.data.data;
}

export async function logoutUser(): Promise<void> {
  await apiClient.post("/api/v1/auth/logout");
}

export async function fetchMe(): Promise<User> {
  const response = await apiClient.get<Envelope<{ user: User }>>("/api/v1/me");
  return response.data.data.user;
}

export async function fetchSession(): Promise<User | null> {
  const response = await apiClient.get<Envelope<{ authenticated: boolean; user: User | null }>>(
    "/api/v1/auth/session",
  );
  return response.data.data.authenticated ? response.data.data.user : null;
}

export async function changePassword(currentPassword: string, newPassword: string): Promise<MessageResult> {
  const response = await apiClient.post<Envelope<MessageResult>>("/api/v1/auth/change-password", {
    currentPassword,
    newPassword,
  });
  return response.data.data;
}

export async function requestPasswordReset(email: string): Promise<MessageResult> {
  const response = await apiClient.post<Envelope<MessageResult>>("/api/v1/auth/password-reset/request", { email });
  return response.data.data;
}

export async function confirmPasswordReset(token: string, newPassword: string): Promise<MessageResult> {
  const response = await apiClient.post<Envelope<MessageResult>>("/api/v1/auth/password-reset/confirm", {
    token,
    newPassword,
  });
  return response.data.data;
}
