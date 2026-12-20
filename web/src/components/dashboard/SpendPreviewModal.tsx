"use client";

import { useRef, useState } from "react";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCurrencyInput } from "@/components/common/NeoCurrencyInput";
import { NeoModal } from "@/components/common/NeoModal";
import { previewExpense } from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import { PACE_LABELS, formatIDR, formatLongDate, formatShortDate, todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";
import type { PreviewPace, PreviewResult } from "@/types/api";

interface SpendPreviewModalProps {
  open: boolean;
  budgetId: string | null;
  referenceDate: string;
  initialAmount?: number;
  onClose: () => void;
  onRecord: (amount: number) => void;
}

const paceTone: Record<PreviewPace, BadgeTone> = {
  ON_TRACK: "mint",
  AT_RISK: "yellow",
  OVER: "coral",
};

function PreviewContent({
  budgetId,
  referenceDate,
  initialAmount,
  onClose,
  onRecord,
}: Omit<SpendPreviewModalProps, "open">) {
  const [amount, setAmount] = useState<number | undefined>(initialAmount);
  const [preview, setPreview] = useState<{ amount: number; result: PreviewResult } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [amountError, setAmountError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const inputRef = useRef<HTMLInputElement | null>(null);

  const hasValidAmount = typeof amount === "number" && Number.isFinite(amount) && amount > 0;

  const handlePreview = async () => {
    if (!budgetId) {
      setError("Pilih anggaran aktif terlebih dahulu.");
      return;
    }
    if (!hasValidAmount) {
      setPreview(null);
      setAmountError("Nominal pratinjau harus lebih dari 0.");
      inputRef.current?.focus();
      return;
    }
    setAmountError(null);
    setLoading(true);
    setError(null);
    try {
      const response = await previewExpense(budgetId, amount, referenceDate);
      setPreview({ amount, result: response });
    } catch (caught) {
      setPreview(null);
      setError(getErrorMessage(caught));
    } finally {
      setLoading(false);
    }
  };

  const canRecord = preview !== null && preview.amount === amount;

  return (
    <NeoModal
      open
      title="Boleh Belanja?"
      onClose={onClose}
      maxWidth="sm"
      fullScreenOnMobile
      actions={
        <>
          <NeoButton tone="outline" onClick={onClose} disabled={loading}>
            Tutup
          </NeoButton>
          {canRecord && typeof amount === "number" ? (
            <NeoButton onClick={() => onRecord(amount)} disabled={loading}>
              Lanjut Catat Pengeluaran
            </NeoButton>
          ) : (
            <NeoButton onClick={() => void handlePreview()} disabled={loading}>
              {loading ? "Menghitung..." : "Lihat Dampak"}
            </NeoButton>
          )}
        </>
      }
    >
      <Box sx={{ display: "grid", gap: 2 }}>
        <Typography variant="body2" color="text.secondary">
          {referenceDate !== todayLocalDate()
            ? `Pratinjau untuk ${formatLongDate(referenceDate)}. `
            : ""}
          Masukkan nominal yang ingin dibelanjakan. Pratinjau memakai cara hitung yang sama tanpa menyimpan data.
        </Typography>
        {error ? (
          <Alert severity="error" role="alert">
            {error}
          </Alert>
        ) : null}
        <NeoCurrencyInput
          label="Nominal yang ingin dicek"
          name="previewAmount"
          value={amount}
          inputRef={inputRef}
          onValueChange={(value) => {
            setAmount(value);
            setAmountError(null);
            setPreview(null);
            setError(null);
          }}
          onBlur={() => {
            setAmountError(hasValidAmount ? null : "Nominal pratinjau harus lebih dari 0.");
          }}
          error={Boolean(amountError)}
          helperText={amountError ?? "Nominal Rupiah utuh."}
          required
          autoFocus
        />
        <Box aria-live="polite" role="status" sx={{ minHeight: 24 }}>
          {preview ? <PreviewResultPanel result={preview.result} /> : null}
          {preview && canRecord ? (
            <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
              Pengeluaran belum tersimpan. Lengkapi tanggal dan kategori di formulir berikutnya.
            </Typography>
          ) : null}
        </Box>
      </Box>
    </NeoModal>
  );
}

function PreviewResultPanel({ result }: { result: PreviewResult }) {
  const isToday = result.referenceDate === todayLocalDate();
  return (
    <Box
      sx={{
        border: "2px solid",
        borderColor: "text.primary",
        borderRadius: "12px",
        boxShadow: tokens.shadows.sm,
        p: 1.5,
        display: "grid",
        gap: 1,
        backgroundColor: "background.default",
      }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h4" component="h3">
          Dampak pratinjau{isToday ? "" : ` ${formatLongDate(result.referenceDate)}`}
        </Typography>
        <NeoBadge tone={paceTone[result.pace]}>{PACE_LABELS[result.pace] ?? result.pace}</NeoBadge>
      </Box>
      <Typography variant="body2">
        {isToday ? "Sisa aman hari ini" : `Sisa aman ${formatLongDate(result.referenceDate)}`}:{" "}
        {formatIDR(result.before.safeToSpendToday)} →{" "}
        <strong>{formatIDR(result.after.safeToSpendToday)}</strong>
      </Typography>
      <Typography variant="body2">
        Sisa anggaran: {formatIDR(result.before.remainingBudget)} →{" "}
        <strong>{formatIDR(result.after.remainingBudget)}</strong>
      </Typography>
      {result.nextActiveDay &&
      result.nextActiveDay.allocationBefore !== result.nextActiveDay.allocationAfter ? (
        <Typography variant="body2">
          Jatah hari aktif berikutnya ({formatShortDate(result.nextActiveDay.date)}):{" "}
          {formatIDR(result.nextActiveDay.allocationBefore)} →{" "}
          <strong>{formatIDR(result.nextActiveDay.allocationAfter)}</strong>
        </Typography>
      ) : (
        <Typography variant="body2" color="text.secondary">
          Tidak ada hari aktif berikutnya dalam periode ini.
        </Typography>
      )}
    </Box>
  );
}

export function SpendPreviewModal({ open, ...props }: SpendPreviewModalProps) {
  if (!open) {
    return null;
  }
  return <PreviewContent {...props} />;
}
