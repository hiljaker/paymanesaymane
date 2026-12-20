"use client";

import { useState } from "react";

import { NeoButton } from "@/components/common/NeoButton";
import { RulebookModal } from "@/components/dashboard/RulebookModal";

interface RulebookButtonProps {
  tone?: "outline" | "ghost" | "secondary";
  label?: string;
}

export function RulebookButton({ tone = "outline", label = "Aturan Engine" }: RulebookButtonProps) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <NeoButton tone={tone} size="small" onClick={() => setOpen(true)}>
        {label}
      </NeoButton>
      <RulebookModal open={open} onClose={() => setOpen(false)} />
    </>
  );
}
