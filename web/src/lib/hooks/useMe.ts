"use client";

import { useQuery } from "@tanstack/react-query";

import { fetchMe } from "@/lib/api/authApi";
import { ApiError } from "@/lib/api/client";

export const meQueryKey = ["me"] as const;

export function useMe() {
  return useQuery({
    queryKey: meQueryKey,
    queryFn: fetchMe,
    retry: false,
    staleTime: 30_000,
  });
}

export function isUnauthorizedError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401;
}
