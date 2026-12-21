"use client";

import { useState } from "react";

import type { SxProps, Theme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import { RulebookModal } from "@/components/dashboard/RulebookModal";

interface RulebookButtonProps {
  tone?: "outline" | "ghost" | "secondary";
  label?: string;
  sx?: SxProps<Theme>;
}

export function RulebookButton({ tone = "outline", label = "Cara Hitung", sx }: RulebookButtonProps) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <NeoButton tone={tone} size="small" onClick={() => setOpen(true)} sx={sx}>
        {label}
      </NeoButton>
      <RulebookModal open={open} onClose={() => setOpen(false)} />
    </>
  );
}
