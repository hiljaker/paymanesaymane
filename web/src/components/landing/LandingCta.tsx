"use client";

import NextLink from "next/link";

import { NeoButton } from "@/components/common/NeoButton";
import { useMe } from "@/lib/hooks/useMe";

interface LandingCtaProps {
  showSecondary?: boolean;
}

export function LandingCta({ showSecondary = true }: LandingCtaProps) {
  const { data: user } = useMe();
  const primaryLabel = user ? "Buka Beranda" : "Mulai Anggaran Pertama";
  const primaryHref = user ? "/dashboard" : "/auth/register";

  return (
    <>
      <NeoButton component={NextLink} href={primaryHref} size="large">
        {primaryLabel}
      </NeoButton>
      {showSecondary && !user ? (
        <NeoButton component={NextLink} href="/auth/login" tone="outline" size="large">
          Masuk
        </NeoButton>
      ) : null}
    </>
  );
}
