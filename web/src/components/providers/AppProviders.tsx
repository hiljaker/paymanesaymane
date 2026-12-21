"use client";

import type { ReactNode } from "react";
import { useState } from "react";

import NextLink from "next/link";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import Box from "@mui/material/Box";
import Link from "@mui/material/Link";
import Typography from "@mui/material/Typography";

import { Header } from "@/components/layout/Header";
import { MobileBottomNav } from "@/components/layout/MobileBottomNav";
import { OfflineSyncBridge } from "@/components/offline/OfflineSyncBridge";
import { ServiceWorkerRegister } from "@/components/pwa/ServiceWorkerRegister";
import { ThemeRegistry } from "@/theme/ThemeRegistry";

interface AppProvidersProps {
  children: ReactNode;
}

export function AppProviders({ children }: AppProvidersProps) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 15_000,
            retry: false,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  return (
    <QueryClientProvider client={queryClient}>
      <ThemeRegistry>
        <a className="skip-link" href="#konten-utama">
          Lewati ke konten utama
        </a>
        <Header />
        <OfflineSyncBridge />
        {children}
        <Box
          component="footer"
          sx={{
            maxWidth: 1200,
            mx: "auto",
            px: { xs: 2, sm: 3 },
            py: 4,
          }}
        >
          <Typography variant="body2" color="text.secondary">
            PayManeSayMane membantu mencatat dan membagi anggaran. Bukan nasihat keuangan.{" "}
            <Link
              component={NextLink}
              href="/privacy"
              color="inherit"
              underline="always"
              sx={{ fontWeight: 700, display: "inline-flex", alignItems: "center", minHeight: 44, px: 0.5, mx: -0.5, verticalAlign: "middle" }}
            >
              Kebijakan Privasi
            </Link>
          </Typography>
        </Box>
        <MobileBottomNav />
        <ServiceWorkerRegister />
      </ThemeRegistry>
    </QueryClientProvider>
  );
}
