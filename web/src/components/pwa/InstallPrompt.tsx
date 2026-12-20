"use client";

import { useEffect, useState } from "react";

import { useQuery } from "@tanstack/react-query";

import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import { getProgress } from "@/lib/api/rhythmApi";
import { useMe } from "@/lib/hooks/useMe";
import { todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

interface IOSState {
  isIOS: boolean;
  isStandalone: boolean;
}

const DISMISS_KEY = "pmsm_install_dismissed_until";
const INSTALL_VALUE_THRESHOLD = 3;

function readDismissed(): boolean {
  if (typeof window === "undefined") {
    return false;
  }
  const until = Number(window.localStorage.getItem(DISMISS_KEY) ?? "0");
  return Number.isFinite(until) && until > Date.now();
}

function readIOSState(): IOSState {
  if (typeof window === "undefined") {
    return { isIOS: false, isStandalone: false };
  }
  const userAgent = window.navigator.userAgent;
  const isIOS = /iPad|iPhone|iPod/.test(userAgent) || (window.navigator.platform === "MacIntel" && window.navigator.maxTouchPoints > 1);
  const standaloneNavigator = window.navigator as Navigator & { standalone?: boolean };
  const isStandalone =
    window.matchMedia("(display-mode: standalone)").matches || standaloneNavigator.standalone === true;
  return { isIOS, isStandalone };
}

export function InstallPrompt() {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const ink = theme.palette.text.primary;
  const surface = isDark ? tokens.colors.warm.dark : tokens.colors.warm.light;
  const { data: user } = useMe();
  const [promptEvent, setPromptEvent] = useState<BeforeInstallPromptEvent | null>(null);
  const [dismissed, setDismissed] = useState<boolean>(readDismissed);
  const [iosState] = useState<IOSState>(readIOSState);

  useEffect(() => {
    const handler = (event: Event) => {
      event.preventDefault();
      // DOM lib belum menyertakan BeforeInstallPromptEvent; setelah preventDefault bentuk event sudah terverifikasi.
      setPromptEvent(event as BeforeInstallPromptEvent);
    };
    window.addEventListener("beforeinstallprompt", handler);
    return () => window.removeEventListener("beforeinstallprompt", handler);
  }, []);

  const today = todayLocalDate();
  const progressQuery = useQuery({
    queryKey: ["progress", today],
    queryFn: () => getProgress(today),
    enabled: Boolean(user),
  });

  const hasValue = (progressQuery.data?.totalClosedDays ?? 0) >= INSTALL_VALUE_THRESHOLD;
  const canInstall = promptEvent !== null;
  const canGuideIOS = iosState.isIOS && !iosState.isStandalone;
  const visible = Boolean(user && hasValue && !dismissed && (canInstall || canGuideIOS));

  if (!visible) {
    return null;
  }

  const install = async () => {
    if (!promptEvent) {
      return;
    }
    await promptEvent.prompt();
    await promptEvent.userChoice;
    setPromptEvent(null);
  };

  const dismiss = () => {
    const until = Date.now() + 30 * 24 * 60 * 60 * 1000;
    window.localStorage.setItem(DISMISS_KEY, String(until));
    setDismissed(true);
  };

  return (
    <Box
      component="section"
      role="region"
      aria-label="Pasang aplikasi"
      sx={{
        display: "flex",
        flexWrap: "wrap",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 1.5,
        p: 1.75,
        border: `2px solid ${ink}`,
        borderRadius: "12px",
        backgroundColor: surface,
        color: ink,
        boxShadow: isDark ? "2px 2px 0 #FFFFFF" : tokens.shadows.sm,
      }}
    >
      <Box sx={{ flex: "1 1 260px" }}>
        <Typography variant="body2" sx={{ fontWeight: 800, color: ink }}>
          {canInstall ? "Pasang PayManeSayMane" : "Tambahkan ke Layar Utama"}
        </Typography>
        <Typography variant="body2" sx={{ color: ink, mt: 0.5 }}>
          {canInstall
            ? "Pasang sebagai aplikasi agar bisa dibuka cepat dari layar utama."
            : "Di Safari, ketuk tombol Bagikan lalu pilih Tambahkan ke Layar Utama agar PayManeSayMane bisa dibuka seperti aplikasi."}
        </Typography>
      </Box>
      <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
        {canInstall ? (
          <NeoButton size="small" onClick={() => void install()}>
            Pasang Aplikasi
          </NeoButton>
        ) : null}
        <NeoButton size="small" tone="outline" onClick={dismiss}>
          {canInstall ? "Nanti" : "Mengerti"}
        </NeoButton>
      </Box>
    </Box>
  );
}
