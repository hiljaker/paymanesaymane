"use client";

import { useState } from "react";

import NextLink from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { useMutation, useQueryClient } from "@tanstack/react-query";

import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import Brightness4Icon from "@mui/icons-material/Brightness4";
import Brightness7Icon from "@mui/icons-material/Brightness7";
import FileUploadOutlinedIcon from "@mui/icons-material/FileUploadOutlined";
import FlagOutlinedIcon from "@mui/icons-material/FlagOutlined";
import ReceiptLongOutlinedIcon from "@mui/icons-material/ReceiptLongOutlined";
import SettingsOutlinedIcon from "@mui/icons-material/SettingsOutlined";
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
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const NAV_ITEMS = [
  { href: "/dashboard", label: "Dashboard", icon: AccountBalanceWalletOutlinedIcon },
  { href: "/commitments", label: "Komitmen", icon: ReceiptLongOutlinedIcon },
  { href: "/goals", label: "Target", icon: FlagOutlinedIcon },
  { href: "/import", label: "Impor", icon: FileUploadOutlinedIcon },
  { href: "/settings", label: "Pengaturan", icon: SettingsOutlinedIcon },
] as const;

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
  const isAuthRoute = pathname.startsWith("/auth/");

  return (
    <>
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
            py: 1,
            minHeight: 60,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 1.5,
            flexWrap: "nowrap",
            minWidth: 0,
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
              flexShrink: 0,
              backgroundColor: tokens.colors.yellow.light,
              color: ON_COLOR_INK,
              border: "2.5px solid #000000",
              borderRadius: "10px",
              boxShadow: tokens.shadows.md,
              px: 1.25,
              py: 0.5,
              fontWeight: 900,
              fontSize: "clamp(0.68rem, 1.7vw, 0.95rem)",
              letterSpacing: "-0.02em",
              lineHeight: 1.2,
              textDecoration: "none",
              whiteSpace: "nowrap",
            }}
          >
            PAYMANESAYMANE.
          </Box>

          {user ? (
            <Box
              component="nav"
              aria-label="Navigasi utama"
              sx={{
                display: { xs: "none", sm: "flex" },
                alignItems: "center",
                gap: 0.5,
                minWidth: 0,
                ml: "auto",
              }}
            >
              {NAV_ITEMS.map((item) => {
                const isActive = pathname === item.href;
                return (
                  <Button
                    key={item.href}
                    component={NextLink}
                    href={item.href}
                    variant="text"
                    size="small"
                    aria-current={isActive ? "page" : undefined}
                    sx={{
                      color: ON_COLOR_INK,
                      minWidth: 0,
                      flexShrink: 0,
                      px: { xs: 0.75, sm: 1.25 },
                      backgroundColor: isActive ? tokens.colors.yellow.light : "transparent",
                      fontWeight: isActive ? 900 : 700,
                      "&.MuiButton-text": {
                        color: ON_COLOR_INK,
                        backgroundColor: isActive ? tokens.colors.yellow.light : "transparent",
                      },
                      "&.MuiButton-text:hover": {
                        backgroundColor: isActive ? tokens.colors.yellow.light : "action.hover",
                      },
                    }}
                  >
                    {item.label}
                  </Button>
                );
              })}
            </Box>
          ) : null}

          <Box
            sx={{
              display: "flex",
              alignItems: "center",
              gap: { xs: 0.75, sm: 1 },
              ml: user ? 0 : "auto",
              flexShrink: 0,
              minWidth: 0,
            }}
          >
            {!user && !isAuthRoute ? (
              <Button component={NextLink} href="/auth/login" variant="outlined" size="small" sx={{ px: 1.5 }}>
                Masuk
              </Button>
            ) : null}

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
                  sx={{ display: { xs: "none", lg: "block" }, maxWidth: 200 }}
                  noWrap
                >
                  {user.email}
                </Typography>
                <NeoButton
                  tone="outline"
                  size="small"
                  onClick={() => logout.mutate()}
                  disabled={logout.isPending}
                  sx={{ px: { xs: 1, sm: 1.5 } }}
                >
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

      {user ? (
        <>
          <Box
            component="nav"
            aria-label="Navigasi utama mobile"
            sx={{
              display: { xs: "flex", sm: "none" },
              position: "fixed",
              inset: "auto 0 0 0",
              zIndex: 1090,
              backgroundColor: "background.paper",
              borderTop: "2.5px solid",
              borderColor: "text.primary",
              boxShadow: `0 -3px 0 rgba(0, 0, 0, 0.06)`,
              pb: "env(safe-area-inset-bottom)",
            }}
          >
            {NAV_ITEMS.map((item) => {
              const isActive = pathname === item.href;
              const Icon = item.icon;
              return (
                <Box
                  key={item.href}
                  component={NextLink}
                  href={item.href}
                  aria-current={isActive ? "page" : undefined}
                  sx={{
                    flex: "1 1 0",
                    minWidth: 0,
                    minHeight: 62,
                    display: "flex",
                    flexDirection: "column",
                    alignItems: "center",
                    justifyContent: "center",
                    gap: 0.25,
                    px: 0.25,
                    color: isActive ? ON_COLOR_INK : "text.primary",
                    backgroundColor: isActive ? tokens.colors.yellow.light : "transparent",
                    borderRight: "1.5px solid",
                    borderColor: "divider",
                    textDecoration: "none",
                    fontWeight: isActive ? 900 : 700,
                    fontSize: "0.66rem",
                    lineHeight: 1.1,
                    textAlign: "center",
                    "&:last-of-type": { borderRight: "none" },
                    "&:active": { transform: "translateY(1px)" },
                  }}
                >
                  <Icon fontSize="small" aria-hidden="true" />
                  <Box component="span" sx={{ overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: "100%" }}>
                    {item.label}
                  </Box>
                </Box>
              );
            })}
          </Box>
        </>
      ) : null}
    </>
  );
}
