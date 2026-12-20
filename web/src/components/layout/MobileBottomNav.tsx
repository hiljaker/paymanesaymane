"use client";

import NextLink from "next/link";
import { usePathname } from "next/navigation";

import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import AddIcon from "@mui/icons-material/Add";
import FileUploadOutlinedIcon from "@mui/icons-material/FileUploadOutlined";
import FlagOutlinedIcon from "@mui/icons-material/FlagOutlined";
import ReceiptLongOutlinedIcon from "@mui/icons-material/ReceiptLongOutlined";
import SettingsOutlinedIcon from "@mui/icons-material/SettingsOutlined";
import Box from "@mui/material/Box";

import { useMe } from "@/lib/hooks/useMe";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const MOBILE_NAV_ITEMS = [
  { href: "/dashboard", label: "Beranda", icon: AccountBalanceWalletOutlinedIcon },
  { href: "/commitments", label: "Komitmen", icon: ReceiptLongOutlinedIcon },
  { href: "/goals", label: "Target", icon: FlagOutlinedIcon },
  { href: "/import", label: "Impor", icon: FileUploadOutlinedIcon },
  { href: "/settings", label: "Setelan", icon: SettingsOutlinedIcon },
] as const;

export function MobileBottomNav() {
  const pathname = usePathname();
  const { data: user } = useMe();

  if (!user) {
    return null;
  }

  return (
    <>
    <Box
      aria-hidden="true"
      sx={{ display: { xs: "block", sm: "none" }, height: "calc(128px + env(safe-area-inset-bottom))" }}
    />
    <Box
      component={NextLink}
      href="/dashboard?action=record"
      aria-label="Catat Pengeluaran"
      onClick={(event) => {
        if (pathname === "/dashboard") {
          event.preventDefault();
          window.dispatchEvent(new Event("pmsm:record-expense"));
        }
      }}
      sx={{
        display: { xs: "flex", sm: "none" },
        alignItems: "center",
        gap: 0.5,
        position: "fixed",
        right: 16,
        bottom: "calc(74px + env(safe-area-inset-bottom))",
        zIndex: 1095,
        minHeight: 48,
        px: 1.5,
        border: "2.5px solid #000000",
        borderRadius: "14px",
        backgroundColor: tokens.colors.yellow.light,
        color: ON_COLOR_INK,
        boxShadow: tokens.shadows.lg,
        fontWeight: 800,
        fontSize: "0.8rem",
        textDecoration: "none",
      }}
    >
      <AddIcon fontSize="small" aria-hidden="true" />
      Catat
    </Box>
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
        boxShadow: "0 -3px 0 rgba(0, 0, 0, 0.06)",
        pb: "env(safe-area-inset-bottom)",
      }}
    >
      {MOBILE_NAV_ITEMS.map((item) => {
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
              fontSize: "0.72rem",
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
  );
}
