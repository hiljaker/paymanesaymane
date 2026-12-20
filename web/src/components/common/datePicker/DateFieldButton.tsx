"use client";

import type { ReactNode } from "react";

import CalendarTodayOutlinedIcon from "@mui/icons-material/CalendarTodayOutlined";
import Box from "@mui/material/Box";
import { useTheme } from "@mui/material/styles";
import Typography from "@mui/material/Typography";

import { isISODate } from "@/lib/utils/dateRange";
import { formatCompactDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

interface DateFieldButtonProps {
  label: string;
  value: string;
  placeholder?: string;
  onClick: () => void;
  disabled?: boolean;
  error?: boolean;
  required?: boolean;
  describedBy?: string;
  hasPopup?: "dialog" | undefined;
  expanded?: boolean;
  endAdornment?: ReactNode;
}

export function DateFieldButton({
  label,
  value,
  placeholder = "Pilih tanggal",
  onClick,
  disabled = false,
  error = false,
  required = false,
  describedBy,
  hasPopup,
  expanded,
  endAdornment,
}: DateFieldButtonProps) {
  const theme = useTheme();
  const hasValue = isISODate(value);
  const displayValue = hasValue ? formatCompactDate(value) : placeholder;
  return (
    <Box
      component="button"
      type="button"
      onClick={onClick}
      disabled={disabled}
      aria-haspopup={hasPopup}
      aria-expanded={expanded}
      aria-invalid={error || undefined}
      aria-describedby={describedBy}
      sx={{
        appearance: "none",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 1,
        width: "100%",
        minHeight: 56,
        px: 1.75,
        py: 1,
        border: "2.5px solid",
        borderColor: error ? "error.main" : "text.primary",
        borderRadius: `${tokens.radius.md}px`,
        backgroundColor: "background.paper",
        color: "text.primary",
        boxShadow: error ? `3px 3px 0 ${theme.palette.error.main}` : tokens.shadows.sm,
        fontFamily: tokens.fonts.sans,
        textAlign: "left",
        cursor: disabled ? "not-allowed" : "pointer",
        opacity: disabled ? 0.6 : 1,
        transition: "transform 120ms ease, box-shadow 120ms ease",
        "&:hover:not(:disabled)": {
          transform: "translate(-1px, -1px)",
          boxShadow: tokens.shadows.md,
        },
        "&:active:not(:disabled)": {
          transform: "translate(2px, 2px)",
          boxShadow: tokens.shadows.xs,
        },
      }}
    >
      <Box component="span" sx={{ display: "block", minWidth: 0 }}>
        <Typography
          component="span"
          variant="overline"
          sx={{
            display: "block",
            color: error ? "error.main" : "text.secondary",
            fontSize: "0.75rem",
            lineHeight: 1.2,
            mb: 0.25,
          }}
        >
          {label}
          {required ? " *" : ""}
        </Typography>
        <Typography
          component="span"
          sx={{
            display: "block",
            fontFamily: tokens.fonts.sans,
            fontWeight: 700,
            fontSize: "0.92rem",
            lineHeight: 1.3,
            color: hasValue ? "text.primary" : "text.secondary",
            overflow: "hidden",
            textOverflow: "ellipsis",
            whiteSpace: "nowrap",
          }}
        >
          {displayValue}
        </Typography>
      </Box>
      {endAdornment ?? (
        <CalendarTodayOutlinedIcon
          fontSize="small"
          aria-hidden="true"
          sx={{ flexShrink: 0, color: "text.secondary" }}
        />
      )}
    </Box>
  );
}
