"use client";

import { useState } from "react";

import NextLink from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { useMutation, useQueryClient } from "@tanstack/react-query";

import Brightness4Icon from "@mui/icons-material/Brightness4";
import Brightness7Icon from "@mui/icons-material/Brightness7";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";

import { NeoButton } from "@/components/common/NeoButton";
import { logoutUser } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { useMe } from "@/lib/hooks/useMe";
import { useThemeStore } from "@/lib/stores/useThemeStore";
import { tokens } from "@/theme/tokens";

export function Header() {
  const router = useRouter();
  const pathname = usePathname();
  const queryClient = useQueryClient();
  const { data: user } = useMe();
  const { mode, toggleMode } = useThemeStore();
  const isClient = useIsClient();
  const [logoutError, setLogoutError] = useState<string | null>(null);

  const logout = useMutation({
    mutationFn: logoutUser,
    onSuccess: () => {
      queryClient.clear();
      router.push("/");
    },
    onError: (error) => {
      setLogoutError(getErrorMessage(error));
    },
  });

  const activeMode = isClient ? mode : "light";

  return (
    <Box
      component="header"
      sx={{
        position: "sticky",
        top: 0,
        zIndex: 1100,
        backgroundColor: "background.paper",
        borderBottom: `2.5px solid ${activeMode === "dark" ? "#FFFFFF" : "#000000"}`,
        boxShadow: "0 4px 0 rgba(0, 0, 0, 0.05)",
      }}
    >
      <Box
        sx={{
          maxWidth: 1200,
          mx: "auto",
          px: { xs: 2, sm: 3 },
          py: 1.25,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 1.5,
          flexWrap: "wrap",
        }}
      >
        <Box
          component={NextLink}
          href="/"
          aria-label="PayManeSayMane — beranda"
          sx={{
            display: "inline-flex",
            alignItems: "center",
            minHeight: 44,
            backgroundColor: tokens.colors.yellow.light,
            color: "#000000",
            border: "2.5px solid #000000",
            borderRadius: "10px",
            boxShadow: tokens.shadows.md,
            px: 1.25,
            py: 0.5,
            fontWeight: 900,
            fontSize: "clamp(0.72rem, 1.7vw, 0.95rem)",
            letterSpacing: "-0.02em",
            lineHeight: 1.2,
            textDecoration: "none",
            whiteSpace: "nowrap",
          }}
        >
          PAYMANESAYMANE.
        </Box>

        <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
          {user ? (
            <Box component="nav" aria-label="Navigasi utama" sx={{ display: "flex", alignItems: "center", gap: 1 }}>
              <Button
                component={NextLink}
                href="/dashboard"
                variant="text"
                size="small"
                aria-current={pathname === "/dashboard" ? "page" : undefined}
                sx={{ color: "text.primary", fontWeight: pathname === "/dashboard" ? 800 : 700 }}
              >
                Dashboard
              </Button>
              <Button
                component={NextLink}
                href="/commitments"
                variant="text"
                size="small"
                aria-current={pathname === "/commitments" ? "page" : undefined}
                sx={{ color: "text.primary", fontWeight: pathname === "/commitments" ? 800 : 700 }}
              >
                Komitmen
              </Button>
              <Button
                component={NextLink}
                href="/goals"
                variant="text"
                size="small"
                aria-current={pathname === "/goals" ? "page" : undefined}
                sx={{ color: "text.primary", fontWeight: pathname === "/goals" ? 800 : 700 }}
              >
                Goals
              </Button>
              <Button
                component={NextLink}
                href="/import"
                variant="text"
                size="small"
                aria-current={pathname === "/import" ? "page" : undefined}
                sx={{ color: "text.primary", fontWeight: pathname === "/import" ? 800 : 700 }}
              >
                Impor
              </Button>
              <Button
                component={NextLink}
                href="/settings"
                variant="text"
                size="small"
                aria-current={pathname === "/settings" ? "page" : undefined}
                sx={{ color: "text.primary", fontWeight: pathname === "/settings" ? 800 : 700 }}
              >
                Pengaturan
              </Button>
            </Box>
          ) : (
            <Button
              component={NextLink}
              href="/auth/login"
              variant="outlined"
              size="small"
              sx={{ px: 1.5 }}
            >
              Masuk
            </Button>
          )}

          <Tooltip title={activeMode === "dark" ? "Mode terang" : "Mode gelap"}>
            <IconButton
              size="small"
              aria-label={activeMode === "dark" ? "Ganti ke mode terang" : "Ganti ke mode gelap"}
              onClick={toggleMode}
            >
              {activeMode === "dark" ? (
                <Brightness7Icon fontSize="small" />
              ) : (
                <Brightness4Icon fontSize="small" />
              )}
            </IconButton>
          </Tooltip>

          {user ? (
            <>
              <Typography
                variant="body2"
                color="text.secondary"
                sx={{ display: { xs: "none", md: "block" }, maxWidth: 220 }}
                noWrap
              >
                {user.email}
              </Typography>
              <NeoButton tone="outline" size="small" onClick={() => logout.mutate()} disabled={logout.isPending}>
                {logout.isPending ? "Keluar..." : "Keluar"}
              </NeoButton>
            </>
          ) : null}
        </Box>
      </Box>
      {logoutError ? (
        <Box sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pb: 1 }}>
          <Typography role="alert" color="error" variant="body2">
            {logoutError}
          </Typography>
        </Box>
      ) : null}
    </Box>
  );
}
