"use client";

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
  onConfirm,
  onCancel,
}: NeoConfirmModalProps) {
  return (
    <NeoModal
      open={open}
      title={title}
      onClose={onCancel}
      maxWidth="xs"
      actions={
        <>
          <NeoButton tone="outline" onClick={onCancel} disabled={isLoading}>
            {cancelLabel}
          </NeoButton>
          <NeoButton tone={tone} onClick={onConfirm} disabled={isLoading}>
            {isLoading ? "Memproses..." : confirmLabel}
          </NeoButton>
        </>
      }
    >
      <Typography variant="body1" color="text.secondary">
        {message}
      </Typography>
    </NeoModal>
  );
}
