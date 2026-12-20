"use client";

import { NeoConfirmModal } from "@/components/common/NeoConfirmModal";

interface DiscardChangesConfirmProps {
  open: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}

export function DiscardChangesConfirm({ open, onCancel, onConfirm }: DiscardChangesConfirmProps) {
  return (
    <NeoConfirmModal
      open={open}
      title="Buang perubahan?"
      message="Perubahan yang belum disimpan akan hilang."
      confirmLabel="Buang Perubahan"
      tone="danger"
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  );
}
