import axios, { isAxiosError } from "axios";

interface ErrorEnvelope {
  error?: {
    code?: string;
    message?: string;
    requestId?: string;
  };
}

export interface Envelope<T> {
  data: T;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly requestId?: string;

  constructor(status: number, code: string, message: string, requestId?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.requestId = requestId;
  }
};

const API_ERROR_MESSAGES: Record<string, string> = {
  PERIOD_EXCLUDES_EXPENSES:
    "Periode baru tidak mencakup semua pengeluaran yang sudah tercatat. Perluas tanggal mulai atau selesai dulu.",
  BUDGET_ALREADY_CLOSED: "Periode anggaran sudah ditutup. Data hanya bisa dibaca dan diekspor.",
  BUDGET_NOT_STARTED: "Periode anggaran belum dimulai.",
  BUDGET_PERIOD_ELAPSED: "Periode anggaran sudah berakhir.",
  EXPENSE_OUTSIDE_PERIOD: "Tanggal pengeluaran harus berada di dalam periode anggaran.",
};

export const apiClient = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080",
  withCredentials: true,
  headers: { "Content-Type": "application/json" },
  timeout: 15000,
});

apiClient.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    if (isAxiosError<ErrorEnvelope>(error)) {
      const status = error.response?.status ?? 0;
      const payload = error.response?.data?.error;
      const code = payload?.code ?? (status === 0 ? "NETWORK_ERROR" : "REQUEST_FAILED");
      const message =
        API_ERROR_MESSAGES[code] ??
        payload?.message ??
        (status === 0 ? "Tidak dapat terhubung ke server. Periksa koneksi internetmu." : "Permintaan gagal diproses.");
      return Promise.reject(new ApiError(status, code, message, payload?.requestId));
    }
    return Promise.reject(error);
  },
);

export function getErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return "Terjadi kesalahan. Coba lagi.";
}
