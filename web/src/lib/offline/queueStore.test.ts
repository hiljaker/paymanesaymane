import "fake-indexeddb/auto";

import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from "vitest";

import { listQueuedMutations } from "./db";
import { useOfflineQueueStore } from "./queueStore";

const server = setupServer(
  http.post("http://localhost:8080/api/v1/budgets/b1/expenses", ({ request }) => {
    const key = request.headers.get("idempotency-key");
    if (key === "conflict-key") {
      return HttpResponse.json(
        { error: { code: "EXPENSE_OUTSIDE_PERIOD", message: "Tanggal di luar periode.", requestId: "req-off-1" } },
        { status: 400 },
      );
    }
    return HttpResponse.json({ data: { state: {}, expense: { id: "exp-1" } } }, { status: 201 });
  }),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

async function clearDb() {
  await new Promise<void>((resolve) => {
    const request = indexedDB.deleteDatabase("pmsm_offline");
    request.onsuccess = () => resolve();
    request.onerror = () => resolve();
    request.onblocked = () => resolve();
  });
}

beforeEach(async () => {
  await clearDb();
  useOfflineQueueStore.setState({ items: [], hydrated: false, syncing: false, syncError: null });
});

describe("offline queue store", () => {
  it("persists queued mutation in IndexedDB and removes it on discard", async () => {
    const store = useOfflineQueueStore.getState();
    const item = await store.enqueue({
      id: "offline-1",
      kind: "expense.create",
      method: "POST",
      url: "/api/v1/budgets/b1/expenses",
      body: { amount: 15_000, occurredOn: "2026-12-21", category: "Food" },
      label: "Catat pengeluaran Rp 15.000",
    });
    expect(item.id).toBe("offline-1");
    expect(useOfflineQueueStore.getState().items).toHaveLength(1);
    expect(await listQueuedMutations()).toHaveLength(1);

    await useOfflineQueueStore.getState().discard("offline-1");
    expect(useOfflineQueueStore.getState().items).toHaveLength(0);
    expect(await listQueuedMutations()).toHaveLength(0);
  });

  it("replays queued mutation with Idempotency-Key and clears it on success", async () => {
    let seenKey: string | null = null;
    server.use(
      http.post("http://localhost:8080/api/v1/budgets/b1/expenses", ({ request }) => {
        seenKey = request.headers.get("idempotency-key");
        return HttpResponse.json({ data: { state: {}, expense: { id: "exp-1" } } }, { status: 201 });
      }),
    );
    await useOfflineQueueStore.getState().enqueue({
      id: "replay-key",
      kind: "expense.create",
      method: "POST",
      url: "/api/v1/budgets/b1/expenses",
      body: { amount: 20_000 },
      label: "Catat pengeluaran",
    });
    const synced = await useOfflineQueueStore.getState().sync();
    expect(synced).toBe(1);
    expect(seenKey).toBe("replay-key");
    expect(useOfflineQueueStore.getState().items).toHaveLength(0);
    expect(await listQueuedMutations()).toHaveLength(0);
  });

  it("keeps conflicted mutation with error until user discards it", async () => {
    await useOfflineQueueStore.getState().enqueue({
      id: "conflict-key",
      kind: "expense.create",
      method: "POST",
      url: "/api/v1/budgets/b1/expenses",
      body: { amount: 20_000 },
      label: "Catat pengeluaran bentrok",
    });
    const synced = await useOfflineQueueStore.getState().sync();
    expect(synced).toBe(0);
    const items = useOfflineQueueStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].error).toContain("Tanggal pengeluaran harus berada di dalam periode anggaran");
    expect(await listQueuedMutations()).toHaveLength(1);
    await useOfflineQueueStore.getState().discard("conflict-key");
    expect(useOfflineQueueStore.getState().items).toHaveLength(0);
  });
});
