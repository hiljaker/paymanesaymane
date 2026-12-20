"use client";

import { useEffect, useSyncExternalStore } from "react";

import { useQueryClient } from "@tanstack/react-query";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoButton } from "@/components/common/NeoButton";
import { useOfflineQueueStore } from "@/lib/offline/queueStore";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

function subscribeOnline(onChange: () => void): () => void {
  window.addEventListener("online", onChange);
  window.addEventListener("offline", onChange);
  return () => {
    window.removeEventListener("online", onChange);
    window.removeEventListener("offline", onChange);
  };
}

function getOnlineSnapshot(): boolean {
  return typeof navigator === "undefined" ? true : navigator.onLine;
}

function getServerOnlineSnapshot(): boolean {
  return true;
}

export function OfflineSyncBridge() {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const warmInk = isDark ? theme.palette.text.primary : ON_COLOR_INK;
  const queryClient = useQueryClient();
  const { items, hydrate, sync, syncing, syncError, discard, retry } = useOfflineQueueStore();
  const isOnline = useSyncExternalStore(subscribeOnline, getOnlineSnapshot, getServerOnlineSnapshot);

  useEffect(() => {
    void hydrate();
  }, [hydrate]);

  useEffect(() => {
    const handleOnline = () => {
      void sync().then((count) => {
        if (count > 0) {
          void queryClient.invalidateQueries({ queryKey: ["budget-state"] });
          void queryClient.invalidateQueries({ queryKey: ["expenses"] });
          void queryClient.invalidateQueries({ queryKey: ["progress"] });
          void queryClient.invalidateQueries({ queryKey: ["budgets"] });
          void queryClient.invalidateQueries({ queryKey: ["planned-occurrences"] });
        }
      });
    };
    window.addEventListener("online", handleOnline);
    if (navigator.onLine && items.length > 0) {
      handleOnline();
    }
    return () => window.removeEventListener("online", handleOnline);
  }, [items.length, queryClient, sync]);

  if (isOnline && items.length === 0 && !syncError) {
    return null;
  }

  return (
    <Box
      component="section"
      aria-label="Status offline dan antrean"
      aria-live="polite"
      sx={{
        maxWidth: 1200,
        mx: "auto",
        px: { xs: 2, sm: 3 },
        pt: 2,
      }}
    >
      <Box
        sx={{
          border: `2px solid ${warmInk}`,
          borderRadius: "12px",
          backgroundColor: isDark ? tokens.colors.warm.dark : tokens.colors.warm.light,
          color: warmInk,
          boxShadow: tokens.shadows.sm,
          p: 1.5,
          display: "grid",
          gap: 1,
        }}
      >
        <Typography variant="body2" sx={{ fontWeight: 800, color: warmInk }}>
          {isOnline
            ? `${items.length} catatan menunggu dikirim.`
            : `Kamu sedang offline. ${items.length} catatan menunggu dikirim.`}
        </Typography>
        {syncError ? (
          <Alert severity="error" role="alert" sx={{ py: 0.5 }}>
            {syncError}
          </Alert>
        ) : null}
        {items.map((item) => (
          <Box
            key={item.id}
            sx={{
              display: "flex",
              gap: 1,
              justifyContent: "space-between",
              alignItems: "center",
              flexWrap: "wrap",
              borderTop: "1.5px dashed",
              borderColor: "divider",
              pt: 1,
            }}
          >
            <Box sx={{ minWidth: 0 }}>
              <Typography variant="body2" sx={{ fontWeight: 700, color: warmInk }}>
                {item.label}
              </Typography>
              {item.error ? (
                <Typography variant="caption" role="alert" sx={{ color: theme.palette.error.main, fontWeight: 700 }}>
                  Gagal dikirim: {item.error}. Data tetap tersimpan sampai kamu memutuskan.
                </Typography>
              ) : (
                <Typography variant="caption" sx={{ color: warmInk }}>
                  Akan dikirim otomatis saat online; aman untuk dicoba ulang.
                </Typography>
              )}
            </Box>
            {item.error ? (
              <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                <NeoButton size="small" onClick={() => void retry(item.id)} disabled={syncing}>
                  Kirim Ulang
                </NeoButton>
                <NeoButton size="small" tone="outline" onClick={() => void discard(item.id)} disabled={syncing}>
                  Buang
                </NeoButton>
              </Box>
            ) : null}
          </Box>
        ))}
      </Box>
    </Box>
  );
}
