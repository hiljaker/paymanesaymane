"use client";

import NextLink from "next/link";
import { usePathname } from "next/navigation";

import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import AddIcon from "@mui/icons-material/Add";
import FlagOutlinedIcon from "@mui/icons-material/FlagOutlined";
import ReceiptLongOutlinedIcon from "@mui/icons-material/ReceiptLongOutlined";
import SettingsOutlinedIcon from "@mui/icons-material/SettingsOutlined";
import Box from "@mui/material/Box";

import { useMe } from "@/lib/hooks/useMe";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";

const MOBILE_NAV_ITEMS = [
  { href: "/dashboard", label: "Beranda", icon: AccountBalanceWalletOutlinedIcon, center: false },
  { href: "/commitments", label: "Komitmen", icon: ReceiptLongOutlinedIcon, center: false },
  { href: "/dashboard?action=record", label: "Catat", icon: AddIcon, center: true },
  { href: "/goals", label: "Target", icon: FlagOutlinedIcon, center: false },
  { href: "/settings", label: "Setelan", icon: SettingsOutlinedIcon, center: false },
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
      sx={{ display: { xs: "block", md: "none" }, height: "calc(72px + env(safe-area-inset-bottom))" }}
    />
    <Box
      component="nav"
      aria-label="Navigasi utama mobile"
      sx={{
        display: { xs: "flex", md: "none" },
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
        const isDirectActive = !item.center && pathname === item.href;
        const isParentActive = !item.center && item.href === "/dashboard" && pathname.startsWith("/import");
        const isActive = isDirectActive || isParentActive;
        const Icon = item.icon;
        return (
          <Box
            key={item.href}
            component={NextLink}
            href={item.href}
            aria-label={item.center ? "Catat Pengeluaran" : undefined}
            aria-current={isDirectActive ? "page" : isParentActive ? "true" : undefined}
            onClick={(event) => {
              if (item.center) {
                if (pathname === "/dashboard") {
                  event.preventDefault();
                  window.dispatchEvent(new Event("pmsm:record-expense"));
                } else {
                  window.sessionStorage.setItem("pmsm_pending_record", "1");
                }
              }
            }}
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
              color: item.center ? ON_COLOR_INK : isActive ? ON_COLOR_INK : "text.primary",
              backgroundColor: item.center
                ? "secondary.main"
                : isActive
                  ? tokens.colors.yellow.light
                  : "transparent",
              borderRight: "1.5px solid",
              borderColor: "divider",
              textDecoration: "none",
              fontWeight: item.center || isActive ? 900 : 700,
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
