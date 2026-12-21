"use client";

import { type DragEvent, type ChangeEvent, useEffect, useRef, useState } from "react";

import NextLink from "next/link";
import { useRouter } from "next/navigation";

import { useQuery, useQueryClient } from "@tanstack/react-query";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Checkbox from "@mui/material/Checkbox";
import MenuItem from "@mui/material/MenuItem";
import Skeleton from "@mui/material/Skeleton";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { NeoConfirmModal } from "@/components/common/NeoConfirmModal";
import { listBudgets } from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import {
  commitImport,
  discardImport,
  listAllImportBatches,
  previewImport,
  resumeImport,
  undoImport,
  uploadImport,
}

from "@/lib/api/importApi";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { isUnauthorizedError, useMe } from "@/lib/hooks/useMe";
import { isBudgetOpenForUse, pickOpenBudget } from "@/lib/utils/budget";
import {
  addDays,
  downloadBlob,
  EXPENSE_CATEGORIES,
  categoryLabel,
  formatCompactDate,
  formatIDR,
  formatNumber,
  formatShortDate,
  todayLocalDate,
} from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";
import type {
  Budget,
  ImportBatch,
  ImportBatchStatus,
  ImportCommitSummary,
  ImportMapping,
  ImportPreviewResponse,
  ImportPreviewRow,
  ImportUploadResponse,
} from "@/types/api";
import { currentLoginPath } from "@/lib/utils/authRedirect";

type Step = 1 | 2 | 3 | 4;
const PREVIEW_PAGE_SIZE = 25;

const statusTone: Record<ImportBatchStatus, BadgeTone> = {
  uploaded: "blue",
  previewed: "yellow",
  committed: "mint",
  undone: "gray",
};

const statusLabel: Record<ImportBatchStatus, string> = {
  uploaded: "Terunggah",
  previewed: "Dipratinjau",
  committed: "Tercatat",
  undone: "Dibatalkan",
};

const rowStatusLabel: Record<ImportPreviewRow["status"], string> = {
  valid: "Valid",
  error: "Tidak valid",
  duplicate: "Duplikat",
  ignored: "Diabaikan",
};

const rowStatusTone: Record<ImportPreviewRow["status"], BadgeTone> = {
  valid: "mint",
  error: "coral",
  duplicate: "gray",
  ignored: "yellow",
};

function newIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `import-${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function guessMapping(columns: string[]): ImportMapping {
  const find = (pattern: RegExp, fallback: string) =>
    columns.find((column) => pattern.test(column)) ?? fallback;
  return {
    dateColumn: find(/tgl|tanggal|date/i, columns[0] ?? ""),
    descriptionColumn: find(/ket|desc|uraian|memo|remark|keterangan/i, columns[1] ?? columns[0] ?? ""),
    amountMode: "SINGLE_AMOUNT",
    amountColumn: find(/nominal|amount|jumlah|mutasi|nilai/i, columns[2] ?? columns[columns.length - 1] ?? ""),
    debitColumn: find(/debit|debet|keluar|db/i, columns[2] ?? columns[0] ?? ""),
    creditColumn: find(/kredit|credit|masuk|cr/i, columns[3] ?? columns[0] ?? ""),
    dateFormat: "DD/MM/YYYY",
    numberFormat: "id",
  };
}

function validRowNumbers(rows: ImportPreviewRow[]): number[] {
  return rows.filter((row) => row.status === "valid").map((row) => row.rowNumber);
}

export function ImportWizardView() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const isClient = useIsClient();
  const theme = useTheme();
  const isCompact = useMediaQuery(theme.breakpoints.down("sm"));
  const today = isClient ? todayLocalDate() : null;
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [selectedBudgetId, setSelectedBudgetId] = useState<string>(() => {
    if (typeof window === "undefined") {
      return "";
    }
    return window.localStorage.getItem("pmsm_selected_budget") ?? "";
  });
  const [step, setStep] = useState<Step>(1);
  const [file, setFile] = useState<File | null>(null);
  const [upload, setUpload] = useState<ImportUploadResponse | null>(null);
  const [mapping, setMapping] = useState<ImportMapping | null>(null);
  const [preview, setPreview] = useState<ImportPreviewResponse | null>(null);
  const [previewPage, setPreviewPage] = useState(0);
  const [selectedRows, setSelectedRows] = useState<Set<number>>(new Set());
  const [category, setCategory] = useState("");
  const [commitKey, setCommitKey] = useState("");
  const [summary, setSummary] = useState<ImportCommitSummary | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [undoBatch, setUndoBatch] = useState<ImportBatch | null>(null);
  const [discardBatch, setDiscardBatch] = useState<ImportBatch | null>(null);
  const [pendingReset, setPendingReset] = useState<"file" | "budget" | null>(null);
  const [historyLimit, setHistoryLimit] = useState(5);
  const [dragActive, setDragActive] = useState(false);
  const [liveMessage, setLiveMessage] = useState("");
  const stepHeadingRef = useRef<HTMLHeadingElement | null>(null);
  const previousStepRef = useRef<Step>(step);

  const me = useMe();
  useEffect(() => {
    if (me.isError && isUnauthorizedError(me.error)) {
      router.replace(currentLoginPath());
    }
  }, [me.isError, me.error, router]);

  useEffect(() => {
    if (previousStepRef.current === step) {
      return;
    }
    previousStepRef.current = step;
    const frame = window.requestAnimationFrame(() => {
      const heading = stepHeadingRef.current;
      if (!heading) {
        return;
      }
      heading.focus({ preventScroll: true });
      const card = heading.closest("[data-import-step]");
      const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      const target = card instanceof HTMLElement ? card : heading;
      target.scrollIntoView({ behavior: prefersReducedMotion ? "auto" : "smooth", block: "start" });
    });
    return () => window.cancelAnimationFrame(frame);
  }, [step]);

  const ready = Boolean(me.data && today);
  const budgetsQuery = useQuery({ queryKey: ["budgets"], queryFn: listBudgets, enabled: ready });
  const budgets = budgetsQuery.data ?? [];
  const todayDate = today ?? todayLocalDate();
  const selectableBudgets = budgets.filter((budget) => isBudgetOpenForUse(budget, todayDate));
  const activeBudget: Budget | null = pickOpenBudget(budgets, todayDate, {
    preferredId: selectedBudgetId,
  });
  const activeBudgetId = activeBudget?.id ?? null;
  const historyQuery = useQuery({
    queryKey: ["imports", activeBudgetId],
    queryFn: () => listAllImportBatches(activeBudgetId ?? undefined),
    enabled: ready && activeBudgetId !== null,
  });

  const invalidateAfterImport = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["imports"] }),
      queryClient.invalidateQueries({ queryKey: ["budgets"] }),
      queryClient.invalidateQueries({ queryKey: ["budget-state"] }),
      queryClient.invalidateQueries({ queryKey: ["expenses"] }),
      queryClient.invalidateQueries({ queryKey: ["progress"] }),
    ]);
  };

  const resetWizard = () => {
    setStep(1);
    setFile(null);
    setUpload(null);
    setMapping(null);
    setPreview(null);
    setPreviewPage(0);
    setSelectedRows(new Set());
    setCategory("");
    setCommitKey("");
    setSummary(null);
    setError(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  };

  const selectFile = (next: File | null) => {
    setError(null);
    if (next && !/\.(csv|xlsx)$/i.test(next.name)) {
      setFile(null);
      setError("Format file harus .csv atau .xlsx. PDF dan format lain tidak didukung.");
      return;
    }
    if (next && next.size > 5 * 1024 * 1024) {
      setFile(null);
      setError("Ukuran file melebihi 5 MB.");
      return;
    }
    setFile(next);
  };

  const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
    selectFile(event.target.files?.[0] ?? null);
  };

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setDragActive(false);
    selectFile(event.dataTransfer.files?.[0] ?? null);
  };

  const handleUpload = async () => {
    if (!activeBudgetId) {
      setError("Pilih anggaran terlebih dahulu.");
      return;
    }
    if (!file) {
      setError("Pilih file CSV atau XLSX terlebih dahulu.");
      return;
    }
    setPending(true);
    setError(null);
    try {
      const result = await uploadImport(activeBudgetId, file);
      setUpload(result);
      setMapping(guessMapping(result.columns));
      setPreview(null);
      setSummary(null);
      setStep(2);
      setLiveMessage(`File ${result.filename} terunggah dengan ${result.rowCount} baris.`);
      await queryClient.invalidateQueries({ queryKey: ["imports"] });
    } catch (caught) {
      setError(getErrorMessage(caught));
    } finally {
      setPending(false);
    }
  };

  const handlePreview = async () => {
    if (!upload || !mapping) {
      return;
    }
    if (!mapping.dateColumn || !mapping.descriptionColumn) {
      setError("Kolom tanggal dan deskripsi wajib dipilih.");
      return;
    }
    if (mapping.amountMode === "SINGLE_AMOUNT" && !mapping.amountColumn) {
      setError("Kolom nominal wajib dipilih untuk mode nominal tunggal.");
      return;
    }
    if (mapping.amountMode === "DEBIT_CREDIT" && (!mapping.debitColumn || !mapping.creditColumn)) {
      setError("Kolom debit dan kredit wajib dipilih.");
      return;
    }
    setPending(true);
    setError(null);
    try {
      const result = await previewImport(upload.id, mapping);
      setPreview(result);
      setPreviewPage(0);
      setSelectedRows(new Set(validRowNumbers(result.rows)));
      setCommitKey(newIdempotencyKey());
      setStep(3);
      setLiveMessage(`Pratinjau siap: ${result.validCount} baris valid, ${result.duplicateCount} duplikat, ${result.errorCount} error.`);
      await queryClient.invalidateQueries({ queryKey: ["imports"] });
    } catch (caught) {
      setError(getErrorMessage(caught));
    } finally {
      setPending(false);
    }
  };

  const handleCommit = async () => {
    if (!upload || !mapping || pending) {
      return;
    }
    const rowNumbers = [...selectedRows].sort((a, b) => a - b);
    if (rowNumbers.length === 0) {
      setError("Pilih minimal satu baris valid untuk dicatat.");
      return;
    }
    if (!category) {
      setError("Pilih kategori baris terpilih terlebih dahulu.");
      return;
    }
    setPending(true);
    setError(null);
    try {
      const result = await commitImport(upload.id, { mapping, rowNumbers, category }, commitKey || newIdempotencyKey());
      setSummary(result);
      setStep(4);
      setLiveMessage(`${result.createdCount} pengeluaran berhasil dibuat dari impor.`);
      await invalidateAfterImport();
    } catch (caught) {
      setError(getErrorMessage(caught));
      await invalidateAfterImport();
    } finally {
      setPending(false);
    }
  };

  const handleUndo = async () => {
    if (!undoBatch) {
      return;
    }
    setPending(true);
    setActionError(null);
    try {
      const result = await undoImport(undoBatch.id);
      setLiveMessage(`Impor ${undoBatch.filename} dibatalkan: ${result.deletedCount} pengeluaran dihapus.`);
      await invalidateAfterImport();
      resetWizard();
      setUndoBatch(null);
    } catch (caught) {
      setActionError(getErrorMessage(caught));
      setUndoBatch(null);
    } finally {
      setPending(false);
    }
  };

  const handleDiscard = async () => {
    if (!discardBatch || pending) {
      return;
    }
    setPending(true);
    setActionError(null);
    try {
      await discardImport(discardBatch.id);
      setLiveMessage(`Impor ${discardBatch.filename} dibuang dari riwayat.`);
      await invalidateAfterImport();
      setDiscardBatch(null);
    } catch (caught) {
      setActionError(getErrorMessage(caught));
      setDiscardBatch(null);
    } finally {
      setPending(false);
    }
  };

  const requestResetWizard = (reason: "file" | "budget") => {
    if (file || upload || preview || step > 1) {
      setPendingReset(reason);
      return;
    }
    resetWizard();
  };

  const handleResume = async (batch: ImportBatch) => {
    if (pending) {
      return;
    }
    setPending(true);
    setError(null);
    try {
      const resumed = await resumeImport(batch.id);
      setSelectedBudgetId(resumed.budgetId);
      window.localStorage.setItem("pmsm_selected_budget", resumed.budgetId);
      setFile(null);
      setUpload(resumed);
      setMapping(guessMapping(resumed.columns));
      setPreview(null);
      setPreviewPage(0);
      setSelectedRows(new Set());
      setCategory("");
      setCommitKey("");
      setSummary(null);
      setStep(2);
      setLiveMessage(`Melanjutkan impor ${resumed.filename} dari langkah pemetaan.`);
    } catch (caught) {
      setError(getErrorMessage(caught));
    } finally {
      setPending(false);
    }
  };

  const toggleRow = (row: ImportPreviewRow) => {
    if (row.status !== "valid") {
      return;
    }
    setSelectedRows((current) => {
      const next = new Set(current);
      if (next.has(row.rowNumber)) {
        next.delete(row.rowNumber);
      } else {
        next.add(row.rowNumber);
      }
      return next;
    });
  };

  const historyItems = historyQuery.data ?? [];
  const visibleHistory = historyItems.slice(0, historyLimit);
  const allValidRows = preview ? validRowNumbers(preview.rows) : [];
  const allValidSelected = allValidRows.length > 0 && allValidRows.every((row) => selectedRows.has(row));
  const previewRows = preview
    ? preview.rows.slice(previewPage * PREVIEW_PAGE_SIZE, (previewPage + 1) * PREVIEW_PAGE_SIZE)
    : [];
  const previewPageCount = preview ? Math.max(1, Math.ceil(preview.rows.length / PREVIEW_PAGE_SIZE)) : 1;

  if (!today || me.isLoading) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1100, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Skeleton variant="rounded" height={140} />
        <Skeleton variant="rounded" height={300} sx={{ mt: 2.5 }} />
      </Box>
    );
  }
  if (me.isError && !isUnauthorizedError(me.error)) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1100, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Alert severity="error" role="alert">
          Gagal memuat sesi: {getErrorMessage(me.error)}
        </Alert>
      </Box>
    );
  }
  if (!me.data) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1100, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Typography variant="body1" color="text.secondary">
          Mengarahkan ke halaman masuk...
        </Typography>
      </Box>
    );
  }

  const stepLabel = (n: Step, label: string) => (
    <Box component="li" aria-current={step === n ? "step" : undefined}>
      <NeoBadge tone={step === n ? "yellow" : step > n ? "mint" : "gray"}>
        {n}. {label}
      </NeoBadge>
    </Box>
  );

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1100, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 3, md: 4 }, pb: 3, display: "grid", gap: 2.5, gridTemplateColumns: "minmax(0, 1fr)" }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2, alignItems: "flex-end", flexWrap: "wrap" }}>
        <Box>
          <Typography variant="overline" color="text.secondary">
            IMPOR MUTASI
          </Typography>
          <Typography component="h1" variant="h2">
            Impor Mutasi CSV/XLSX
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, maxWidth: 520 }}>
            Unggah mutasi rekening, petakan kolom, pilih baris pengeluaran, lalu catat menjadi pengeluaran. File tidak
            disimpan permanen dan PDF tidak didukung. Butuh contoh? Unduh template di langkah unggah.
          </Typography>
        </Box>
        <NeoButton component={NextLink} href="/dashboard" tone="outline" size="small" sx={{ display: { md: "none" } }}>
          Kembali ke Beranda
        </NeoButton>
      </Box>

      {actionError ? (
        <Alert severity="error" role="alert" onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      ) : null}
      <Box role="status" aria-live="polite" className="sr-only">
        {liveMessage}
      </Box>

      <NeoCard sx={{ p: 2 }}>
        <Box component="ol" aria-label="Tahapan impor" sx={{ listStyle: "none", m: 0, p: 0, display: "flex", gap: 1, flexWrap: "wrap", alignItems: "center" }}>
          {stepLabel(1, "Unggah")}
          {stepLabel(2, "Pemetaan")}
          {stepLabel(3, "Pratinjau")}
          {stepLabel(4, "Selesai")}
        </Box>
        <Box
          sx={{
            display: "flex",
            gap: 1.5,
            alignItems: "center",
            flexWrap: "wrap",
            mt: { xs: 2.5, sm: 1.75 },
            pt: { xs: 1.5, sm: 0 },
            borderTop: { xs: "1.5px dashed", sm: "none" },
            borderColor: "divider",
          }}
        >
          {step === 1 ? (
            <TextField
              select
              size="small"
              label="Anggaran tujuan impor"
              value={activeBudgetId ?? ""}
              onChange={(event) => {
                setSelectedBudgetId(event.target.value);
                window.localStorage.setItem("pmsm_selected_budget", event.target.value);
                resetWizard();
              }}
              sx={{ minWidth: { xs: "100%", sm: 300 } }}
              disabled={budgetsQuery.isLoading || pending}
              slotProps={{ select: { displayEmpty: true }, inputLabel: { shrink: true } }}
            >
              {selectableBudgets.length === 0 ? (
                <MenuItem value="" disabled>
                  Belum ada anggaran aktif
                </MenuItem>
              ) : null}
              {selectableBudgets.map((budget) => (
                <MenuItem key={budget.id} value={budget.id}>
                  {budget.name}
                </MenuItem>
              ))}
            </TextField>
          ) : activeBudget ? (
            <Box
              sx={{
                display: "flex",
                alignItems: "center",
                gap: 1,
                flexWrap: "wrap",
                minHeight: 44,
                minWidth: 0,
                maxWidth: "100%",
                px: 1.5,
                py: 0.75,
                border: "2px solid",
                borderColor: "text.primary",
                borderRadius: "12px",
                backgroundColor: "background.default",
              }}
            >
              <Typography
                variant="body2"
                sx={{ fontWeight: 800, minWidth: 0, maxWidth: "100%", overflowWrap: "anywhere" }}
              >
                Tujuan: {activeBudget.name}
              </Typography>
              <NeoButton
                tone="outline"
                size="small"
                onClick={() => requestResetWizard("budget")}
                sx={{ ml: "auto", flexShrink: 0 }}
              >
                Ganti anggaran
              </NeoButton>
            </Box>
          ) : null}
          {budgetsQuery.isLoading ? <Skeleton variant="rounded" width={180} height={44} /> : null}
          {budgetsQuery.isError ? (
            <Alert
              severity="error"
              role="alert"
              action={
                <NeoButton tone="outline" size="small" onClick={() => void budgetsQuery.refetch()}>
                  Coba lagi
                </NeoButton>
              }
            >
              Gagal memuat anggaran: {getErrorMessage(budgetsQuery.error)}
            </Alert>
          ) : null}
        </Box>
      </NeoCard>

      {error ? (
        <Alert severity="error" role="alert" onClose={() => setError(null)}>
          {error}
        </Alert>
      ) : null}

      {step === 1 ? (
        <NeoCard data-import-step sx={{ p: 2.5, scrollMarginTop: { xs: 76, sm: 80 } }}>
          <Typography
            ref={stepHeadingRef}
            tabIndex={-1}
            component="h2"
            variant="h4"
            sx={{ mb: 1.5, outline: "none", scrollMarginTop: { xs: 76, sm: 80 } }}
          >
            Unggah file mutasi
          </Typography>
          {budgetsQuery.isLoading ? (
            <Skeleton variant="rounded" height={180} />
          ) : selectableBudgets.length === 0 ? (
            <Box
              sx={{
                border: "2px dashed",
                borderColor: "text.primary",
                borderRadius: "12px",
                p: { xs: 2.5, sm: 3 },
                textAlign: "center",
              }}
            >
              <Typography variant="body1" sx={{ fontWeight: 800 }}>
                {budgets.length === 0
                  ? "Belum ada anggaran untuk tujuan impor."
                  : "Belum ada anggaran aktif untuk tujuan impor."}
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 2 }}>
                {budgets.length === 0
                  ? "Buat anggaran dulu, lalu kembali ke sini untuk mengunggah mutasi."
                  : "Semua anggaran sudah ditutup atau berakhir. Buat anggaran aktif dulu, lalu kembali ke sini untuk mengunggah mutasi."}
              </Typography>
              <NeoButton component={NextLink} href="/dashboard">
                Buat Anggaran di Beranda
              </NeoButton>
            </Box>
          ) : (
          <>
          <Box
            onDragOver={(event) => {
              event.preventDefault();
              setDragActive(true);
            }}
            onDragLeave={() => setDragActive(false)}
            onDrop={handleDrop}
            sx={{
              border: dragActive ? "3px solid #000000" : "2px dashed",
              borderColor: dragActive ? "#000000" : "text.primary",
              borderRadius: "12px",
              p: 3,
              textAlign: "center",
              backgroundColor: dragActive ? "action.hover" : "background.default",
            }}
          >
            <Typography variant="body1" sx={{ fontWeight: 700 }}>
              Seret file ke sini atau pilih dari perangkat
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, mb: 1.5 }}>
              File CSV atau XLSX, maksimal 5 MB dan 5.000 baris.
            </Typography>
            <Box component="details" sx={{ mb: 2, textAlign: "left", maxWidth: 520, mx: "auto" }}>
              <Typography
                component="summary"
                variant="body2"
                sx={{ cursor: "pointer", fontWeight: 700, py: 1.5, minHeight: 44 }}
              >
                Detail format file
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                CSV dengan pemisah koma, titik koma, atau tab; encoding UTF-8 atau Windows-1252. Untuk XLSX, hanya
                lembar pertama yang dibaca.
              </Typography>
            </Box>
            <input
              ref={fileInputRef}
              id="import-file"
              type="file"
              accept=".csv,.xlsx"
              onChange={handleFileChange}
              tabIndex={-1}
              aria-hidden="true"
              style={{ position: "absolute", width: 1, height: 1, overflow: "hidden", clip: "rect(0 0 0 0)" }}
            />
            <Box sx={{ display: "flex", gap: 1, justifyContent: "center", flexWrap: "wrap" }}>
              <NeoButton type="button" tone="outline" onClick={() => fileInputRef.current?.click()} disabled={pending}>
                Pilih File
              </NeoButton>
              <NeoButton
                type="button"
                tone="ghost"
                onClick={() => {
                  const sampleStart = today ?? todayLocalDate();
                  const sampleNext = addDays(sampleStart, 1);
                  const dmy = (iso: string) => {
                    const [year, month, day] = iso.split("-");
                    return `${day}/${month}/${year}`;
                  };
                  const csv = `Tanggal;Keterangan;Nominal\n${dmy(sampleStart)};Makan siang;-25000\n${dmy(sampleNext)};Transport;-15000\n`;
                  downloadBlob(new Blob([csv], { type: "text/csv;charset=utf-8" }), "contoh-mutasi.csv");
                }}
              >
                Unduh contoh CSV
              </NeoButton>
            </Box>
            {file ? (
              <Typography variant="body2" sx={{ mt: 1.5, fontWeight: 700 }}>
                File dipilih: {file.name} ({formatNumber(Math.ceil(file.size / 1024))} KB)
              </Typography>
            ) : null}
          </Box>
          <Box sx={{ mt: 2 }}>
            <NeoButton onClick={() => void handleUpload()} disabled={pending || !file || !activeBudgetId}>
              {pending ? "Mengunggah..." : "Unggah dan Lanjut Petakan"}
            </NeoButton>
          </Box>
          </>
          )}
        </NeoCard>
      ) : null}

      {step === 2 && upload && mapping ? (
        <NeoCard data-import-step sx={{ p: 2.5, display: "grid", gap: 2, scrollMarginTop: { xs: 76, sm: 80 } }}>
          <Typography
            ref={stepHeadingRef}
            tabIndex={-1}
            component="h2"
            variant="h4"
            sx={{ outline: "none", scrollMarginTop: { xs: 76, sm: 80 } }}
          >
            Petakan kolom — {upload.filename}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {upload.rowCount} baris data ditemukan dengan {upload.columns.length} kolom.
          </Typography>
          <Box sx={{ display: "grid", gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" }, gap: 2 }}>
            <TextField
              select
              label="Kolom tanggal"
              value={mapping.dateColumn}
              onChange={(event) => setMapping({ ...mapping, dateColumn: event.target.value })}
            >
              {upload.columns.map((column) => (
                <MenuItem key={column} value={column}>{column}</MenuItem>
              ))}
            </TextField>
            <TextField
              select
              label="Kolom deskripsi"
              value={mapping.descriptionColumn}
              onChange={(event) => setMapping({ ...mapping, descriptionColumn: event.target.value })}
            >
              {upload.columns.map((column) => (
                <MenuItem key={column} value={column}>{column}</MenuItem>
              ))}
            </TextField>
            <TextField
              select
              label="Cara mencatat nominal"
              helperText={mapping.amountMode === "SINGLE_AMOUNT" ? "Nilai negatif dianggap pengeluaran." : "Debit dianggap pengeluaran; kredit diabaikan."}
              value={mapping.amountMode}
              onChange={(event) =>
                setMapping({ ...mapping, amountMode: event.target.value as ImportMapping["amountMode"] })
              }
            >
              <MenuItem value="SINGLE_AMOUNT">Satu kolom nominal</MenuItem>
              <MenuItem value="DEBIT_CREDIT">Kolom debit dan kredit</MenuItem>
            </TextField>
            {mapping.amountMode === "SINGLE_AMOUNT" ? (
              <TextField
                select
                label="Kolom nominal"
                value={mapping.amountColumn ?? ""}
                onChange={(event) => setMapping({ ...mapping, amountColumn: event.target.value })}
              >
                {upload.columns.map((column) => (
                  <MenuItem key={column} value={column}>{column}</MenuItem>
                ))}
              </TextField>
            ) : (
              <>
                <TextField
                  select
                  label="Kolom debit (pengeluaran)"
                  value={mapping.debitColumn ?? ""}
                  onChange={(event) => setMapping({ ...mapping, debitColumn: event.target.value })}
                >
                  {upload.columns.map((column) => (
                    <MenuItem key={column} value={column}>{column}</MenuItem>
                  ))}
                </TextField>
                <TextField
                  select
                  label="Kolom kredit (diabaikan)"
                  value={mapping.creditColumn ?? ""}
                  onChange={(event) => setMapping({ ...mapping, creditColumn: event.target.value })}
                >
                  {upload.columns.map((column) => (
                    <MenuItem key={column} value={column}>{column}</MenuItem>
                  ))}
                </TextField>
              </>
            )}
            <TextField
              select
              label="Format tanggal"
              value={mapping.dateFormat}
              onChange={(event) =>
                setMapping({ ...mapping, dateFormat: event.target.value as ImportMapping["dateFormat"] })
              }
            >
              <MenuItem value="DD/MM/YYYY">DD/MM/YYYY</MenuItem>
              <MenuItem value="DD-MM-YYYY">DD-MM-YYYY</MenuItem>
              <MenuItem value="YYYY-MM-DD">YYYY-MM-DD</MenuItem>
              <MenuItem value="MM/DD/YYYY">MM/DD/YYYY</MenuItem>
            </TextField>
            <TextField
              select
              label="Format angka"
              value={mapping.numberFormat}
              onChange={(event) =>
                setMapping({ ...mapping, numberFormat: event.target.value as ImportMapping["numberFormat"] })
              }
            >
              <MenuItem value="id">1.234,56 (Indonesia)</MenuItem>
              <MenuItem value="en">1,234.56 (Internasional)</MenuItem>
            </TextField>
          </Box>

          <Box sx={{ overflowX: "auto" }}>
            <Typography component="h3" variant="h4" sx={{ mb: 1 }}>
              Contoh data
            </Typography>
            <Box component="table" sx={{ width: "100%", borderCollapse: "collapse", fontSize: "0.8rem" }}>
              <Box component="thead">
                <Box component="tr">
                  {upload.columns.map((column) => (
                    <Box
                      component="th"
                      scope="col"
                      key={column}
                      sx={{ textAlign: "left", borderBottom: "2px solid", borderColor: "text.primary", p: 0.75 }}
                    >
                      {column}
                    </Box>
                  ))}
                </Box>
              </Box>
              <Box component="tbody">
                {upload.sampleRows.map((row, rowIndex) => (
                  <Box component="tr" key={`sample-${rowIndex}`}>
                    {upload.columns.map((column, columnIndex) => (
                      <Box
                        component="td"
                        key={`${rowIndex}-${column}`}
                        sx={{ borderBottom: "1px solid", borderColor: "divider", p: 0.75 }}
                      >
                        {row[columnIndex] ?? ""}
                      </Box>
                    ))}
                  </Box>
                ))}
              </Box>
            </Box>
          </Box>

          <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap" }}>
            <NeoButton tone="outline" onClick={() => requestResetWizard("file")} disabled={pending}>
              Ganti File
            </NeoButton>
            <NeoButton onClick={() => void handlePreview()} disabled={pending}>
              {pending ? "Memproses..." : "Lanjut ke Pratinjau"}
            </NeoButton>
          </Box>
        </NeoCard>
      ) : null}

      {step === 3 && preview ? (
        <NeoCard
          data-import-step
          sx={{ p: 2.5, display: "grid", gap: 2, overflow: "visible", scrollMarginTop: { xs: 76, sm: 80 } }}
        >
          <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1.5, flexWrap: "wrap", alignItems: "center" }}>
            <Typography
              ref={stepHeadingRef}
              tabIndex={-1}
              component="h2"
              variant="h4"
              sx={{ outline: "none", scrollMarginTop: { xs: 76, sm: 80 } }}
            >
              Pratinjau baris{upload ? ` — ${upload.filename}` : ""}
            </Typography>
            <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap", alignItems: "center" }}>
              <NeoBadge tone={preview.validCount > 0 ? "mint" : "gray"}>{preview.validCount} valid</NeoBadge>
              {preview.errorCount > 0 ? <NeoBadge tone="coral">{preview.errorCount} error</NeoBadge> : null}
              {preview.duplicateCount > 0 ? (
                <NeoBadge tone="gray">{preview.duplicateCount} duplikat</NeoBadge>
              ) : null}
              {preview.ignoredCount > 0 ? (
                <NeoBadge tone="yellow">{preview.ignoredCount} diabaikan</NeoBadge>
              ) : null}
              {preview.errorCount === 0 && preview.duplicateCount === 0 && preview.ignoredCount === 0 ? (
                <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700 }}>
                  tanpa error
                </Typography>
              ) : null}
            </Box>
          </Box>
          <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap", alignItems: "center" }}>
            <TextField
              select
              size="small"
              label="Kategori massal baris terpilih"
              value={category}
              onChange={(event) => setCategory(event.target.value)}
              sx={{ minWidth: { xs: "100%", sm: 280 } }}
              slotProps={{ select: { displayEmpty: true }, inputLabel: { shrink: true } }}
              helperText={!category ? "Pilih kategori sebelum mencatat baris terpilih." : undefined}
            >
              <MenuItem value="" disabled>
                Pilih kategori
              </MenuItem>
              {EXPENSE_CATEGORIES.map((item) => (
                <MenuItem key={item} value={item}>{categoryLabel(item)}</MenuItem>
              ))}
            </TextField>
            <Typography variant="body2" color="text.secondary">
              {selectedRows.size} baris dipilih dari {allValidRows.length} baris valid.
            </Typography>
          </Box>
          {preview.rows.length > PREVIEW_PAGE_SIZE ? (
            <Box
              sx={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: 1,
                flexWrap: "wrap",
              }}
            >
              <Typography variant="body2" color="text.secondary">
                Baris {previewPage * PREVIEW_PAGE_SIZE + 1}–
                {Math.min((previewPage + 1) * PREVIEW_PAGE_SIZE, preview.rows.length)} dari {preview.rows.length}
              </Typography>
              <Box sx={{ display: "flex", gap: 1 }}>
                <NeoButton
                  tone="outline"
                  size="small"
                  disabled={previewPage === 0}
                  onClick={() => setPreviewPage((value) => Math.max(0, value - 1))}
                >
                  Sebelumnya
                </NeoButton>
                <NeoButton
                  tone="outline"
                  size="small"
                  disabled={previewPage >= previewPageCount - 1}
                  onClick={() => setPreviewPage((value) => Math.min(previewPageCount - 1, value + 1))}
                >
                  Berikutnya
                </NeoButton>
              </Box>
            </Box>
          ) : null}
          {isCompact ? (
          <>
          <Box
            sx={{
              display: "flex",
              alignItems: "center",
              gap: 1,
              border: "2px solid",
              borderColor: "text.primary",
              borderRadius: "12px",
              p: 0.5,
            }}
          >
            <Checkbox
              checked={allValidSelected}
              disabled={pending || allValidRows.length === 0}
              onChange={() => setSelectedRows(allValidSelected ? new Set() : new Set(allValidRows))}
              slotProps={{ input: { "aria-label": "Pilih semua baris valid" } }}
            />
            <Typography variant="body2" sx={{ fontWeight: 700 }}>
              Pilih semua baris valid
            </Typography>
          </Box>
          <Box
            component="ul"
            aria-label="Daftar pratinjau baris impor"
            sx={{ display: "grid", listStyle: "none", m: 0, p: 0, gap: 1.25 }}
          >
            {previewRows.map((row) => {
              const isSelected = selectedRows.has(row.rowNumber);
              return (
                <Box
                  component="li"
                  key={`${row.rowNumber}-${row.fingerprint}`}
                  sx={{
                    display: "grid",
                    gap: 0.75,
                    border: "2px solid",
                    borderColor: "text.primary",
                    borderRadius: "12px",
                    p: 1,
                    backgroundColor: isSelected ? "rgba(255, 225, 93, 0.18)" : "background.default",
                  }}
                >
                  <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
                    <Checkbox
                      checked={isSelected}
                      disabled={row.status !== "valid" || pending}
                      onChange={() => toggleRow(row)}
                      slotProps={{
                        input: { "aria-label": `Pilih baris ${row.rowNumber} ${row.description}` },
                      }}
                    />
                    <Typography variant="body2" sx={{ fontWeight: 800 }}>
                      Baris {row.rowNumber}
                    </Typography>
                    <Box sx={{ ml: "auto" }}>
                      <NeoBadge tone={rowStatusTone[row.status]}>{rowStatusLabel[row.status]}</NeoBadge>
                    </Box>
                  </Box>
                  <Typography variant="body2" sx={{ fontWeight: 700 }}>
                    {row.description || "—"}
                  </Typography>
                  <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, flexWrap: "wrap" }}>
                    <Typography variant="body2" color="text.secondary">
                      {row.date ? formatShortDate(row.date) : "Tanggal —"}
                    </Typography>
                    <Typography
                      variant="body2"
                      sx={{
                        fontFamily: tokens.fonts.mono,
                        fontWeight: 700,
                        fontVariantNumeric: "tabular-nums",
                      }}
                    >
                      {row.amount > 0 ? formatIDR(row.amount) : "—"}
                    </Typography>
                  </Box>
                  {row.errorMessage ? (
                    <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 600 }}>
                      {row.errorMessage}
                    </Typography>
                  ) : null}
                </Box>
              );
            })}
          </Box>
          </>
          ) : (
          <Box sx={{ overflowX: "auto" }}>
            <Box component="table" aria-label="Tabel pratinjau baris impor" sx={{ width: "100%", borderCollapse: "collapse", fontSize: "0.8rem" }}>
              <Box component="thead">
                <Box component="tr">
                  <Box component="th" scope="col" sx={{ p: 0, textAlign: "center", borderBottom: "2px solid", borderColor: "text.primary" }}>
                    <Checkbox
                      checked={allValidSelected}
                      disabled={pending || allValidRows.length === 0}
                      onChange={() =>
                        setSelectedRows(allValidSelected ? new Set() : new Set(allValidRows))
                      }
                      slotProps={{ input: { "aria-label": "Pilih semua baris valid" } }}
                    />
                  </Box>
                  {["No", "Tanggal", "Deskripsi", "Nominal", "Status", "Alasan"].map((heading) => (
                    <Box
                      component="th"
                      scope="col"
                      key={heading}
                      sx={{ p: 0.75, textAlign: "left", borderBottom: "2px solid", borderColor: "text.primary", whiteSpace: "nowrap" }}
                    >
                      {heading}
                    </Box>
                  ))}
                </Box>
              </Box>
              <Box component="tbody">
                {previewRows.map((row) => (
                  <Box
                    component="tr"
                    key={`${row.rowNumber}-${row.fingerprint}`}
                    sx={{ backgroundColor: selectedRows.has(row.rowNumber) ? "rgba(255, 225, 93, 0.18)" : "transparent" }}
                  >
                    <Box component="td" sx={{ p: 0, textAlign: "center", borderBottom: "1px solid", borderColor: "divider" }}>
                      <Checkbox
                        checked={selectedRows.has(row.rowNumber)}
                        disabled={row.status !== "valid" || pending}
                        onChange={() => toggleRow(row)}
                        slotProps={{
                          input: { "aria-label": `Pilih baris ${row.rowNumber} ${row.description}` },
                        }}
                      />
                    </Box>
                    <Box component="td" sx={{ p: 0.75, borderBottom: "1px solid", borderColor: "divider" }}>{row.rowNumber}</Box>
                    <Box component="td" sx={{ p: 0.75, borderBottom: "1px solid", borderColor: "divider", whiteSpace: "nowrap" }}>
                      {row.date ? formatShortDate(row.date) : "—"}
                    </Box>
                    <Box component="td" sx={{ p: 0.75, borderBottom: "1px solid", borderColor: "divider" }}>{row.description || "—"}</Box>
                    <Box
                      component="td"
                      sx={{
                        p: 0.75,
                        borderBottom: "1px solid",
                        borderColor: "divider",
                        fontFamily: tokens.fonts.mono,
                        textAlign: "right",
                        whiteSpace: "nowrap",
                        fontVariantNumeric: "tabular-nums",
                      }}
                    >
                      {row.amount > 0 ? formatIDR(row.amount) : "—"}
                    </Box>
                    <Box component="td" sx={{ p: 0.75, borderBottom: "1px solid", borderColor: "divider" }}>
                      <NeoBadge tone={rowStatusTone[row.status]}>{rowStatusLabel[row.status]}</NeoBadge>
                    </Box>
                    <Box component="td" sx={{ p: 0.75, borderBottom: "1px solid", borderColor: "divider" }}>
                      {row.errorMessage ?? "—"}
                    </Box>
                  </Box>
                ))}
              </Box>
            </Box>
          </Box>
          )}
          <Box
            sx={{
              display: "flex",
              gap: 1.5,
              flexWrap: "wrap",
              position: "sticky",
              bottom: { xs: "calc(72px + env(safe-area-inset-bottom))", md: 0 },
              backgroundColor: "background.paper",
              py: 1,
              zIndex: 2,
              borderTop: "1.5px dashed",
              borderColor: "divider",
            }}
          >
            <NeoButton
              tone="outline"
              onClick={() => {
                setStep(2);
                setError(null);
              }}
              disabled={pending}
            >
              Kembali ke Pemetaan
            </NeoButton>
            <NeoButton onClick={() => void handleCommit()} disabled={pending || selectedRows.size === 0 || !category}>
              {pending ? "Mencatat..." : `Catat ${selectedRows.size} Baris Terpilih`}
            </NeoButton>
          </Box>
        </NeoCard>
      ) : null}

      {step === 4 && summary ? (
        <NeoCard
          data-import-step
          tone="mint"
          sx={{ p: 2.5, display: "grid", gap: 1.5, color: "#000000", scrollMarginTop: { xs: 76, sm: 80 } }}
        >
          <Typography
            ref={stepHeadingRef}
            tabIndex={-1}
            component="h2"
            variant="h4"
            sx={{ color: "#000000", outline: "none", scrollMarginTop: { xs: 76, sm: 80 } }}
          >
            Impor selesai
          </Typography>
          <Typography variant="body2" sx={{ color: "#000000", fontWeight: 800 }}>
            Tujuan: {activeBudget?.name ?? "—"}{upload ? ` · File: ${upload.filename}` : ""}
          </Typography>
          <Typography variant="body1" sx={{ color: "#000000" }}>
            {summary.createdCount} pengeluaran dibuat dari {summary.totalSelected} baris terpilih
            {summary.skippedCount > 0 ? `; ${summary.skippedCount} baris dilewati` : ""}.
          </Typography>
          <Box sx={{ display: "flex", gap: 1.5, flexWrap: "wrap" }}>
            <NeoButton
              tone="outline"
              onClick={() => {
                const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
                document.getElementById("import-history")?.scrollIntoView({
                  behavior: prefersReducedMotion ? "auto" : "smooth",
                  block: "start",
                });
                window.setTimeout(() => {
                  document.getElementById("import-history-heading")?.focus({ preventScroll: true });
                }, 0);
              }}
            >
              Lihat riwayat impor
            </NeoButton>
            <NeoButton tone="outline" onClick={resetWizard}>
              Impor File Lain
            </NeoButton>
            <NeoButton component={NextLink} href="/dashboard">
              Lihat di Beranda
            </NeoButton>
          </Box>
        </NeoCard>
      ) : null}

      <NeoCard
        component="section"
        id="import-history"
        aria-labelledby="import-history-heading"
        sx={{ p: 2.5, scrollMarginTop: { xs: 76, sm: 84 } }}
      >
        <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "center", mb: 1.5, flexWrap: "wrap" }}>
          <Typography id="import-history-heading" component="h2" variant="h4" tabIndex={-1} sx={{ outline: "none" }}>
            Riwayat impor
          </Typography>
          <NeoBadge tone="gray">{historyQuery.data?.length ?? 0} impor</NeoBadge>
        </Box>
        {historyQuery.isLoading ? (
          <Skeleton variant="rounded" height={120} />
        ) : historyQuery.isError ? (
          <Alert
            severity="error"
            role="alert"
            action={
              <NeoButton tone="outline" size="small" onClick={() => void historyQuery.refetch()}>
                Coba lagi
              </NeoButton>
            }
          >
            Gagal memuat riwayat impor: {getErrorMessage(historyQuery.error)}
          </Alert>
        ) : historyItems.length === 0 ? (
          <Box sx={{ border: "2px dashed", borderColor: "text.primary", borderRadius: "12px", p: 2.5, textAlign: "center" }}>
            <Typography variant="body2" color="text.secondary">
              Belum ada riwayat impor untuk anggaran ini.
            </Typography>
          </Box>
        ) : (
          <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0, display: "grid", gap: 1.25 }}>
            {visibleHistory.map((batch) => (
              <Box
                component="li"
                key={batch.id}
                sx={{
                  border: "2px solid",
                  borderColor: "text.primary",
                  borderRadius: "12px",
                  p: 1.5,
                  display: "flex",
                  justifyContent: "space-between",
                  gap: 1.5,
                  flexWrap: "wrap",
                  alignItems: "center",
                  backgroundColor: "background.default",
                }}
              >
                <Box sx={{ minWidth: 0 }}>
                  <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                    <Typography variant="body1" sx={{ fontWeight: 800, overflowWrap: "anywhere" }}>
                      {batch.filename}
                    </Typography>
                    <NeoBadge tone={statusTone[batch.status]}>{statusLabel[batch.status]}</NeoBadge>
                  </Box>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                    {formatCompactDate(batch.createdAt.slice(0, 10))} · {batch.rowCount} baris ·{" "}
                    {batch.status === "undone" && batch.undoneAt
                      ? `dibatalkan ${formatCompactDate(batch.undoneAt.slice(0, 10))}`
                      : batch.committedAt
                        ? `dicatat ${formatCompactDate(batch.committedAt.slice(0, 10))}`
                        : "belum dicatat"}
                  </Typography>
                </Box>
                {batch.status === "committed" ? (
                  <NeoButton
                    size="small"
                    tone="danger"
                    onClick={() => setUndoBatch(batch)}
                    disabled={pending}
                    aria-label={`Batalkan impor ${batch.filename} (${statusLabel[batch.status]}, ${formatCompactDate(batch.createdAt.slice(0, 10))}, ${batch.id.slice(0, 8)})`}
                  >
                    Batalkan Impor
                  </NeoButton>
                ) : batch.status === "uploaded" || batch.status === "previewed" ? (
                  <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                    <NeoButton
                      size="small"
                      tone="secondary"
                      onClick={() => void handleResume(batch)}
                      disabled={pending || upload?.id === batch.id}
                      aria-label={`Lanjutkan impor ${batch.filename} (${statusLabel[batch.status]}, ${formatCompactDate(batch.createdAt.slice(0, 10))}, ${batch.id.slice(0, 8)})`}
                    >
                      Lanjutkan
                    </NeoButton>
                    <NeoButton
                      size="small"
                      tone="outline"
                      onClick={() => setDiscardBatch(batch)}
                      disabled={pending || upload?.id === batch.id}
                      aria-label={`Hapus impor ${batch.filename} dari riwayat (${statusLabel[batch.status]}, ${formatCompactDate(batch.createdAt.slice(0, 10))}, ${batch.id.slice(0, 8)})`}
                    >
                      Hapus
                    </NeoButton>
                  </Box>
                ) : null}
              </Box>
            ))}
          </Box>
        )}
        {historyItems.length > 5 ? (
          <Box sx={{ mt: 1.5, display: "flex", justifyContent: "center" }}>
            <NeoButton
              tone="outline"
              size="small"
              onClick={() => setHistoryLimit((current) => (current >= historyItems.length ? 5 : historyItems.length))}
            >
              {historyLimit >= historyItems.length
                ? "Tampilkan 5 terbaru"
                : `Tampilkan semua (${historyItems.length})`}
            </NeoButton>
          </Box>
        ) : null}
      </NeoCard>

      <NeoConfirmModal
        open={Boolean(undoBatch)}
        title="Batalkan impor ini?"
        message={
          undoBatch
            ? `Semua pengeluaran hasil impor "${undoBatch.filename}" akan dihapus. Pengeluaran lain tidak berubah. Tindakan ini tidak dapat dibatalkan.`
            : ""
        }
        confirmLabel="Batalkan Impor"
        isLoading={pending}
        onCancel={() => setUndoBatch(null)}
        onConfirm={() => void handleUndo()}
      />
      <NeoConfirmModal
        open={Boolean(discardBatch)}
        title="Hapus impor yang belum dicatat?"
        message={
          discardBatch
            ? `Impor "${discardBatch.filename}" yang belum dicatat akan dihapus dari riwayat. Pengeluaran tidak berubah.`
            : ""
        }
        confirmLabel="Hapus Impor"
        isLoading={pending}
        onCancel={() => setDiscardBatch(null)}
        onConfirm={() => void handleDiscard()}
      />
      <NeoConfirmModal
        open={pendingReset !== null}
        title={pendingReset === "file" ? "Ganti file mutasi?" : "Ganti anggaran?"}
        message={
          pendingReset === "file"
            ? "File, pemetaan, pratinjau, pilihan baris, dan unggahan yang belum dicatat saat ini akan dihapus."
            : "Kembali ke langkah 1 untuk memilih anggaran lain? Semua unggahan yang belum dicatat, pemetaan, dan pratinjau saat ini akan dihapus."
        }
        confirmLabel={pendingReset === "file" ? "Ganti File" : "Ganti Anggaran"}
        isLoading={false}
        onCancel={() => setPendingReset(null)}
        onConfirm={() => {
          const activeUploadId = upload?.id;
          setPendingReset(null);
          void (async () => {
            if (activeUploadId) {
              try {
                await discardImport(activeUploadId);
                await queryClient.invalidateQueries({ queryKey: ["imports"] });
              } catch {
                // Batch mungkin sudah selesai/terhapus; reset wizard tetap berjalan.
              }
            }
            resetWizard();
          })();
        }}
      />
    </Box>
  );
}
