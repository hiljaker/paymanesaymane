"use client";

import { create } from "zustand";

import { ApiError, apiClient, getErrorMessage } from "@/lib/api/client";

import { deleteQueuedMutation, listQueuedMutations, putQueuedMutation, type QueuedMutation } from "./db";

interface EnqueueInput {
  id?: string;
  kind: QueuedMutation["kind"];
  method: QueuedMutation["method"];
  url: string;
  body?: unknown;
  label: string;
}

interface OfflineQueueState {
  items: QueuedMutation[];
  hydrated: boolean;
  syncing: boolean;
  syncError: string | null;
  hydrate: () => Promise<void>;
  enqueue: (input: EnqueueInput) => Promise<QueuedMutation>;
  discard: (id: string) => Promise<void>;
  retry: (id: string) => Promise<void>;
  sync: () => Promise<number>;
}

function createKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `offline-${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export const useOfflineQueueStore = create<OfflineQueueState>((set, get) => ({
  items: [],
  hydrated: false,
  syncing: false,
  syncError: null,
  hydrate: async () => {
    if (get().hydrated) {
      return;
    }
    try {
      const items = await listQueuedMutations();
      set({ items, hydrated: true });
    } catch {
      set({ hydrated: true });
    }
  },
  enqueue: async (input) => {
    const item: QueuedMutation = {
      id: input.id ?? createKey(),
      kind: input.kind,
      method: input.method,
      url: input.url,
      body: input.body,
      label: input.label,
      createdAt: new Date().toISOString(),
    };
    await putQueuedMutation(item);
    set((state) => ({ items: [...state.items.filter((existing) => existing.id !== item.id), item] }));
    return item;
  },
  discard: async (id) => {
    await deleteQueuedMutation(id);
    set((state) => ({ items: state.items.filter((item) => item.id !== id) }));
  },
  retry: async (id) => {
    const item = get().items.find((candidate) => candidate.id === id);
    if (!item) {
      return;
    }
    const updated = { ...item, error: undefined };
    await putQueuedMutation(updated);
    set((state) => ({ items: state.items.map((candidate) => (candidate.id === id ? updated : candidate)) }));
    await get().sync();
  },
  sync: async () => {
    const state = get();
    if (state.syncing) {
      return 0;
    }
    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      return 0;
    }
    set({ syncing: true, syncError: null });
    let synced = 0;
    try {
      await get().hydrate();
      const pending = get().items.filter((item) => !item.error);
      for (const item of pending) {
        try {
          await apiClient.request({
            method: item.method,
            url: item.url,
            data: item.body,
            headers: { "Idempotency-Key": item.id },
          });
          await deleteQueuedMutation(item.id);
          set((current) => ({ items: current.items.filter((candidate) => candidate.id !== item.id) }));
          synced++;
        } catch (error) {
          if (error instanceof ApiError && error.status === 0) {
            set({ syncError: getErrorMessage(error) });
            break;
          }
          const message = getErrorMessage(error);
          const conflicted = { ...item, error: message };
          await putQueuedMutation(conflicted);
          set((current) => ({
            items: current.items.map((candidate) => (candidate.id === item.id ? conflicted : candidate)),
            syncError: message,
          }));
        }
      }
    } catch (error) {
      set({ syncError: getErrorMessage(error) });
    } finally {
      set({ syncing: false });
    }
    return synced;
  },
}));

export async function sendOrQueueMutation<T>(
  input: EnqueueInput,
  options: { retryId?: string } = {},
): Promise<{ queued: boolean; data?: T }> {
  const id = options.retryId ?? input.id ?? createKey();
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    await useOfflineQueueStore.getState().enqueue({ ...input, id });
    return { queued: true };
  }
  try {
    const response = await apiClient.request<{ data: T }>({
      method: input.method,
      url: input.url,
      data: input.body,
      headers: { "Idempotency-Key": id },
    });
    return { queued: false, data: response.data?.data };
  } catch (error) {
    if (error instanceof ApiError && error.status === 0) {
      await useOfflineQueueStore.getState().enqueue({ ...input, id });
      return { queued: true };
    }
    throw error;
  }
}
