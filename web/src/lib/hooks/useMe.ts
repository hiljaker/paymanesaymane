"use client";

import { useQuery } from "@tanstack/react-query";

import { fetchSession } from "@/lib/api/authApi";
import { ApiError } from "@/lib/api/client";

export const meQueryKey = ["me"] as const;

export function useMe() {
  return useQuery({
    queryKey: meQueryKey,
    queryFn: async () => {
      const user = await fetchSession();
      if (!user) {
        throw new ApiError(401, "UNAUTHENTICATED", "Sesi tidak ditemukan.");
      }
      return user;
    },
    retry: false,
    staleTime: 30_000,
  });
}

export function isUnauthorizedError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401;
}
