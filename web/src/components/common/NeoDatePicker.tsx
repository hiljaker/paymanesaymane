"use client";

import { useCallback, useEffect, useId, useRef, useState } from "react";

import Box from "@mui/material/Box";
import Popover from "@mui/material/Popover";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";

import { DateCalendar } from "@/components/common/datePicker/DateCalendar";
import { DateFieldButton } from "@/components/common/datePicker/DateFieldButton";
import { clampDateToBounds, isISODate, monthStart } from "@/lib/utils/dateRange";
import { todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

interface NeoDatePickerProps {
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  name?: string;
  error?: boolean;
  helperText?: string;
  required?: boolean;
  min?: string;
  max?: string;
  disabled?: boolean;
}

export function NeoDatePicker({
  label,
  value,
  onValueChange,
  name = "date",
  error = false,
  helperText,
  required = false,
  min,
  max,
  disabled = false,
}: NeoDatePickerProps) {
  const theme = useTheme();
  const isCompact = useMediaQuery(theme.breakpoints.down("sm"));
  const helperId = useId();
  const dialogTitleId = useId();
  const panelRef = useRef<HTMLDivElement | null>(null);
  const [anchorEl, setAnchorEl] = useState<HTMLDivElement | null>(null);
  const [open, setOpen] = useState(false);
  const [viewMonth, setViewMonth] = useState(() => monthStart(todayLocalDate()));
  const [activeDate, setActiveDate] = useState(() => todayLocalDate());
  const normalizedValue = isISODate(value) ? value : "";
  const inDialog = Boolean(anchorEl?.closest('[role="dialog"]'));
  const useInlinePanel = isCompact || inDialog;

  const openPicker = () => {
    if (disabled) {
      return;
    }
    const fallback = clampDateToBounds(todayLocalDate(), min, max);
    const preferred = normalizedValue || fallback;
    const firstActive = clampDateToBounds(preferred, min, max);
    if (!isCompact && anchorEl) {
      const container = anchorEl.closest<HTMLElement>(".MuiDialogContent-root");
      if (container) {
        const anchorRect = anchorEl.getBoundingClientRect();
        const containerRect = container.getBoundingClientRect();
        const spaceBelow = window.innerHeight - anchorRect.bottom;
        const offset = anchorRect.top - containerRect.top;
        if (spaceBelow < 430 && offset > 12) {
          container.scrollTo({ top: container.scrollTop + offset - 12, behavior: "auto" });
        }
      }
    }
    setViewMonth(monthStart(firstActive));
    setActiveDate(firstActive);
    setOpen(true);
  };

  const closePicker = useCallback(() => {
    setOpen(false);
    if (isCompact || inDialog) {
      window.requestAnimationFrame(() => {
        anchorEl?.querySelector<HTMLButtonElement>("button")?.focus();
      });
    }
  }, [anchorEl, inDialog, isCompact]);

  useEffect(() => {
    if (!open || !useInlinePanel) {
      return;
    }
    const frame = window.requestAnimationFrame(() => {
      const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      panelRef.current?.scrollIntoView({
        block: isCompact ? "center" : "nearest",
        inline: "nearest",
        behavior: prefersReducedMotion ? "auto" : "smooth",
      });
    });
    return () => window.cancelAnimationFrame(frame);
  }, [open, isCompact, useInlinePanel]);

  useEffect(() => {
    if (!open || !useInlinePanel) {
      return;
    }
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closePicker();
      }
    };
    window.addEventListener("keydown", handleEscape, true);
    return () => window.removeEventListener("keydown", handleEscape, true);
  }, [open, useInlinePanel, closePicker]);

  const panelSx = {
    width: { xs: "100%", sm: 360 },
    maxWidth: "100%",
    p: { xs: 0.75, sm: 2 },
    "@media (max-width: 399.95px)": {
      width: "max(calc(100vw - 16px), 318px)",
      maxWidth: "none",
      mx: "calc(50% - max(50vw - 8px, 159px))",
      px: 0.5,
      py: 0.5,
    },
    "@media (max-width: 340px)": {
      width: "100vw",
      maxWidth: "none",
      mx: "calc(50% - 50vw)",
      px: 0.5,
      py: 0.5,
      borderRadius: 0,
      borderLeftWidth: 0,
      borderRightWidth: 0,
    },
    mt: 1,
    border: "2.5px solid",
    borderColor: "text.primary",
    borderRadius: `${tokens.radius.lg}px`,
    backgroundColor: "background.paper",
    boxShadow: tokens.shadows.lg,
    overflow: "auto",
  } as const;

  const calendarContent = (
    <>
      <DateCalendar
        month={viewMonth}
        onMonthChange={setViewMonth}
        activeDate={activeDate}
        onActiveDateChange={setActiveDate}
        onSelect={(iso) => {
          onValueChange(iso);
          closePicker();
        }}
        rangeStart={normalizedValue}
        rangeEnd={normalizedValue}
        min={min}
        max={max}
        labelledBy={dialogTitleId}
        onClose={closePicker}
        selectionMode="single"
      />
      <Box sx={{ display: "flex", justifyContent: { xs: "center", sm: "flex-end" }, mt: { xs: 0.5, sm: 1.5 }, px: { xs: 0.75, sm: 0 } }}>
        <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700, fontSize: "0.78rem" }}>
          {isCompact ? "Ketuk tanggal atau gunakan keyboard." : "Pilih tanggal dengan klik atau keyboard."}
        </Typography>
      </Box>
    </>
  );

  return (
    <Box ref={setAnchorEl} sx={{ minWidth: 0 }}>
      <input type="hidden" name={name} value={normalizedValue} />
      <DateFieldButton
        label={label}
        value={normalizedValue}
        placeholder="Pilih tanggal"
        onClick={openPicker}
        disabled={disabled}
        error={error}
        required={required}
        describedBy={helperText ? helperId : undefined}
        hasPopup="dialog"
        expanded={open}
      />
      {helperText ? (
        <Typography
          id={helperId}
          variant="body2"
          color={error ? "error" : "text.secondary"}
          role={error ? "alert" : undefined}
          sx={{ mt: 0.5, ml: 0.5, fontWeight: 700, fontSize: "0.78rem" }}
        >
          {helperText}
        </Typography>
      ) : null}
      {open && useInlinePanel ? (
        <Box
          ref={panelRef}
          role="dialog"
          aria-modal={false}
          aria-labelledby={dialogTitleId}
          sx={{
            ...panelSx,
            mt: isCompact ? { xs: 0.5, sm: 1 } : 1,
            ...(isCompact ? {} : { width: "100%", maxWidth: 420 }),
          }}
        >
          {calendarContent}
        </Box>
      ) : null}
      {!isCompact && !inDialog ? (
        <Popover
          open={open}
          anchorEl={anchorEl}
          onClose={closePicker}
          anchorOrigin={{ vertical: "bottom", horizontal: "left" }}
          transformOrigin={{ vertical: "top", horizontal: "left" }}
          marginThreshold={8}
          slotProps={{
            paper: {
              role: "dialog",
              "aria-modal": false,
              "aria-labelledby": dialogTitleId,
              sx: panelSx,
            },
          }}
        >
          {calendarContent}
        </Popover>
      ) : null}
    </Box>
  );
}
