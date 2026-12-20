import type {
  ImportBatch,
  ImportCommitSummary,
  ImportListResponse,
  ImportMapping,
  ImportPreviewResponse,
  ImportUndoSummary,
  ImportUploadResponse,
} from "@/types/api";

import { apiClient, type Envelope } from "./client";

export async function uploadImport(budgetId: string, file: File): Promise<ImportUploadResponse> {
  const form = new FormData();
  form.append("budgetId", budgetId);
  form.append("file", file);
  const response = await apiClient.post<Envelope<ImportUploadResponse>>("/api/v1/imports", form, {
    headers: { "Content-Type": "multipart/form-data" },
    timeout: 60000,
  });
  return response.data.data;
}

export async function resumeImport(batchId: string): Promise<ImportUploadResponse> {
  const response = await apiClient.get<Envelope<ImportUploadResponse>>(`/api/v1/imports/${batchId}`);
  return response.data.data;
}

export async function previewImport(batchId: string, mapping: ImportMapping): Promise<ImportPreviewResponse> {
  const response = await apiClient.post<Envelope<ImportPreviewResponse>>(
    `/api/v1/imports/${batchId}/preview`,
    mapping,
  );
  return response.data.data;
}

export interface ImportCommitInput {
  mapping: ImportMapping;
  rowNumbers: number[];
  category: string;
  categoryByRow?: Record<string, string>;
  referenceDate?: string;
}

export async function commitImport(
  batchId: string,
  input: ImportCommitInput,
  idempotencyKey: string,
): Promise<ImportCommitSummary> {
  const response = await apiClient.post<Envelope<ImportCommitSummary>>(
    `/api/v1/imports/${batchId}/commit`,
    input,
    { headers: { "Idempotency-Key": idempotencyKey } },
  );
  return response.data.data;
}

export async function discardImport(batchId: string): Promise<void> {
  await apiClient.delete(`/api/v1/imports/${batchId}`);
}

export async function undoImport(batchId: string): Promise<ImportUndoSummary> {
  const response = await apiClient.post<Envelope<ImportUndoSummary>>(`/api/v1/imports/${batchId}/undo`);
  return response.data.data;
}

export async function listImports(budgetId?: string, limit = 20, cursor = ""): Promise<ImportListResponse> {
  const params: Record<string, string | number> = { limit };
  if (budgetId) {
    params.budgetId = budgetId;
  }
  if (cursor) {
    params.cursor = cursor;
  }
  const response = await apiClient.get<Envelope<ImportListResponse>>("/api/v1/imports", { params });
  return response.data.data;
}

export async function listAllImportBatches(budgetId?: string): Promise<ImportBatch[]> {
  const first = await listImports(budgetId, 100, "");
  return first.items;
}
