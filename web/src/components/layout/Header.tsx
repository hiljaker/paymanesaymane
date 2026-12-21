"use client";

import { useEffect, useState } from "react";

import NextLink from "next/link";
import { usePathname, useRouter } from "next/navigation";

import { useMutation, useQueryClient } from "@tanstack/react-query";

import AccountCircleOutlinedIcon from "@mui/icons-material/AccountCircleOutlined";
import Brightness4Icon from "@mui/icons-material/Brightness4";
import Brightness7Icon from "@mui/icons-material/Brightness7";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { logoutUser } from "@/lib/api/authApi";
import { getErrorMessage } from "@/lib/api/client";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { useMe } from "@/lib/hooks/useMe";
import { useThemeStore } from "@/lib/stores/useThemeStore";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const NAV_ITEMS = [
  { href: "/dashboard", label: "Beranda" },
  { href: "/commitments", label: "Komitmen" },
  { href: "/goals", label: "Target" },
  { href: "/import", label: "Impor" },
  { href: "/settings", label: "Setelan" },
] as const;

export function Header() {
  const router = useRouter();
  const pathname = usePathname();
  const theme = useTheme();
  const inactiveNavColor = theme.palette.text.primary;
  const activeYellow =
    theme.palette.mode === "dark" ? tokens.colors.yellow.dark : tokens.colors.yellow.light;
  const queryClient = useQueryClient();
  const { data: user } = useMe();
  const { mode, preference, toggleMode } = useThemeStore();
  const isClient = useIsClient();
  const [logoutError, setLogoutError] = useState<string | null>(null);
  const [accountMenuAnchor, setAccountMenuAnchor] = useState<HTMLElement | null>(null);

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
  const themeToggleTooltip =
    preference === "system"
      ? `Ikuti sistem (${activeMode === "dark" ? "gelap" : "terang"}) - klik untuk memilih mode eksplisit`
      : activeMode === "dark"
        ? "Mode terang"
        : "Mode gelap";
  const themeToggleLabel =
    preference === "system"
      ? `Saat ini ikuti sistem (${activeMode === "dark" ? "gelap" : "terang"}); pilih mode ${activeMode === "dark" ? "terang" : "gelap"}`
      : activeMode === "dark"
        ? "Ganti ke mode terang"
        : "Ganti ke mode gelap";

  useEffect(() => {
    if (!user) {
      return;
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey) {
        return;
      }
      if (event.key.toLowerCase() !== "n") {
        return;
      }
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.isContentEditable ||
          target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.closest('[role="dialog"]'))
      ) {
        return;
      }
      event.preventDefault();
      if (pathname === "/dashboard") {
        window.dispatchEvent(new Event("pmsm:record-expense"));
      } else {
        window.sessionStorage.setItem("pmsm_pending_record", "1");
        router.push("/dashboard");
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [pathname, router, user]);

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
          aria-label="PayManeSayMane — halaman utama"
          sx={{
            display: "inline-flex",
            alignItems: "center",
            minHeight: 44,
            flexShrink: 0,
            backgroundColor: activeYellow,
            color: ON_COLOR_INK,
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

        {user ? (
          <Box
            component="nav"
            aria-label="Navigasi utama"
            sx={{
              display: { xs: "none", md: "flex" },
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
                    color: isActive ? ON_COLOR_INK : inactiveNavColor,
                    minWidth: 0,
                    flexShrink: 0,
                    px: { xs: 0.75, sm: 1.25 },
                    backgroundColor: isActive ? activeYellow : "transparent",
                    fontWeight: isActive ? 900 : 700,
                    "&.MuiButton-text": {
                      color: isActive ? ON_COLOR_INK : inactiveNavColor,
                      backgroundColor: isActive ? activeYellow : "transparent",
                    },
                    "&.MuiButton-text:hover": {
                      backgroundColor: isActive ? activeYellow : "action.hover",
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

          <Tooltip title={themeToggleTooltip}>
            <IconButton size="small" aria-label={themeToggleLabel} onClick={toggleMode}>
              {activeMode === "dark" ? (
                <Brightness7Icon fontSize="small" />
              ) : (
                <Brightness4Icon fontSize="small" />
              )}
            </IconButton>
          </Tooltip>

          {user ? (
            <>
              <Tooltip title="Menu akun">
                <IconButton
                  size="small"
                  aria-label={`Menu akun ${user.email}`}
                  aria-haspopup="menu"
                  aria-expanded={Boolean(accountMenuAnchor)}
                  onClick={(event) => setAccountMenuAnchor(event.currentTarget)}
                >
                  <AccountCircleOutlinedIcon fontSize="small" />
                </IconButton>
              </Tooltip>
              <Menu
                anchorEl={accountMenuAnchor}
                open={Boolean(accountMenuAnchor)}
                onClose={() => setAccountMenuAnchor(null)}
                anchorOrigin={{ vertical: "bottom", horizontal: "right" }}
                transformOrigin={{ vertical: "top", horizontal: "right" }}
              >
                <Box sx={{ px: 2, py: 1, maxWidth: 260 }}>
                  <Typography variant="body2" color="text.secondary" noWrap>
                    {user.email}
                  </Typography>
                </Box>
                <MenuItem
                  component={NextLink}
                  href="/import"
                  onClick={() => setAccountMenuAnchor(null)}
                >
                  Impor Mutasi
                </MenuItem>
                <MenuItem
                  component={NextLink}
                  href="/settings"
                  onClick={() => setAccountMenuAnchor(null)}
                >
                  Setelan
                </MenuItem>
                <MenuItem
                  onClick={() => {
                    setAccountMenuAnchor(null);
                    logout.mutate();
                  }}
                  disabled={logout.isPending}
                >
                  {logout.isPending ? "Keluar..." : "Keluar"}
                </MenuItem>
              </Menu>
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
