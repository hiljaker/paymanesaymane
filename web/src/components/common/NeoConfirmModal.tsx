"use client";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

import { NeoButton } from "./NeoButton";
import { NeoModal } from "./NeoModal";

interface NeoConfirmModalProps {
  open: boolean;
  title: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
  tone?: "danger" | "primary";
  isLoading?: boolean;
  error?: string | null;
  onConfirm: () => void;
  onCancel: () => void;
}

export function NeoConfirmModal({
  open,
  title,
  message,
  confirmLabel = "Lanjutkan",
  cancelLabel = "Batal",
  tone = "danger",
  isLoading = false,
  error = null,
  onConfirm,
  onCancel,
}: NeoConfirmModalProps) {
  return (
    <NeoModal
      open={open}
      title={title}
      onClose={() => {
        if (!isLoading) {
          onCancel();
        }
      }}
      maxWidth="xs"
      actions={
        <>
          <NeoButton tone="outline" onClick={onCancel} disabled={isLoading} autoFocus>
            {cancelLabel}
          </NeoButton>
          <NeoButton tone={tone} onClick={onConfirm} disabled={isLoading}>
            {isLoading ? "Memproses..." : confirmLabel}
          </NeoButton>
        </>
      }
    >
      <Box sx={{ display: "grid", gap: 1.5 }}>
        {error ? (
          <Alert severity="error" role="alert">
            {error}
          </Alert>
        ) : null}
        <Typography variant="body1" color="text.secondary">
          {message}
        </Typography>
      </Box>
    </NeoModal>
  );
}
