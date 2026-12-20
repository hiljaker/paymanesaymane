export type OfflineMutationKind =
  | "expense.create"
  | "expense.update"
  | "expense.delete"
  | "closure.create"
  | "closure.delete";

export interface QueuedMutation {
  id: string;
  kind: OfflineMutationKind;
  method: "POST" | "PATCH" | "DELETE";
  url: string;
  body?: unknown;
  label: string;
  createdAt: string;
  error?: string;
}

const DB_NAME = "pmsm_offline";
const STORE_NAME = "mutations";

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === "undefined") {
      reject(new Error("IndexedDB tidak tersedia"));
      return;
    }
    const request = indexedDB.open(DB_NAME, 1);
    request.onupgradeneeded = () => {
      const db = request.result;
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        db.createObjectStore(STORE_NAME, { keyPath: "id" });
      }
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new Error("Gagal membuka IndexedDB"));
  });
}

async function withStore<T>(mode: IDBTransactionMode, action: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await openDatabase();
  try {
    return await new Promise<T>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, mode);
      const request = action(tx.objectStore(STORE_NAME));
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => reject(request.error ?? new Error("Operasi IndexedDB gagal"));
      tx.onerror = () => reject(tx.error ?? new Error("Transaksi IndexedDB gagal"));
    });
  } finally {
    db.close();
  }
}

export async function putQueuedMutation(item: QueuedMutation): Promise<void> {
  await withStore("readwrite", (store) => store.put(item));
}

export async function listQueuedMutations(): Promise<QueuedMutation[]> {
  const items = await withStore<QueuedMutation[]>("readonly", (store) => store.getAll());
  return items.sort((a, b) => a.createdAt.localeCompare(b.createdAt));
}

export async function deleteQueuedMutation(id: string): Promise<void> {
  await withStore("readwrite", (store) => store.delete(id));
}
