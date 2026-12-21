"use client";

import { useCallback, useEffect, useId, useRef, useState } from "react";

import Box from "@mui/material/Box";
import Popover from "@mui/material/Popover";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";

import { NeoButton } from "@/components/common/NeoButton";
import { DateCalendar } from "@/components/common/datePicker/DateCalendar";
import { DateFieldButton } from "@/components/common/datePicker/DateFieldButton";
import {
  clampDateToBounds,
  type DateRange,
  isDateRangeEmpty,
  isISODate,
  monthStart,
  normalizeDateRange,
} from "@/lib/utils/dateRange";
import { todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

export interface DateRangePreset {
  label: string;
  resolve: (today: string) => DateRange;
}

interface NeoDateRangePickerProps {
  value: DateRange;
  onChange: (value: DateRange) => void;
  labelStart?: string;
  labelEnd?: string;
  min?: string;
  max?: string;
  error?: boolean;
  helperText?: string;
  required?: boolean;
  disabled?: boolean;
  allowEmpty?: boolean;
  clearLabel?: string;
  presets?: readonly DateRangePreset[];
}

export function NeoDateRangePicker({
  value,
  onChange,
  labelStart = "Tanggal mulai",
  labelEnd = "Tanggal selesai",
  min,
  max,
  error = false,
  helperText,
  required = false,
  disabled = false,
  allowEmpty = false,
  clearLabel = "Hapus rentang",
  presets = [],
}: NeoDateRangePickerProps) {
  const theme = useTheme();
  const isCompact = useMediaQuery(theme.breakpoints.down("sm"));
  const helperId = useId();
  const dialogTitleId = useId();
  const panelRef = useRef<HTMLDivElement | null>(null);
  const [anchorEl, setAnchorEl] = useState<HTMLDivElement | null>(null);
  const [open, setOpen] = useState(false);
  const [viewMonth, setViewMonth] = useState(() => monthStart(todayLocalDate()));
  const [activeDate, setActiveDate] = useState(() => todayLocalDate());
  const [draftStart, setDraftStart] = useState("");
  const [draftEnd, setDraftEnd] = useState("");
  const [activeField, setActiveField] = useState<"start" | "end">("start");
  const inDialog = Boolean(anchorEl?.closest('[role="dialog"]'));
  const useInlinePanel = isCompact || inDialog;
  const [hoverDate, setHoverDate] = useState<string | null>(null);

  const committedStart = isISODate(value.start) ? value.start : "";
  const committedEnd = isISODate(value.end) ? value.end : "";
  const canClear = allowEmpty && (!isDateRangeEmpty(value) || Boolean(draftStart));

  const closePicker = useCallback(() => {
    setOpen(false);
    setHoverDate(null);
    if (isCompact || inDialog) {
      window.requestAnimationFrame(() => {
        const triggers = anchorEl?.querySelectorAll<HTMLButtonElement>('button[aria-haspopup="dialog"]');
        triggers?.[activeField === "end" ? 1 : 0]?.focus();
      });
    }
  }, [activeField, anchorEl, inDialog, isCompact]);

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

  const openPicker = (field: "start" | "end") => {
    if (disabled) {
      return;
    }
    const today = clampDateToBounds(todayLocalDate(), min, max);
    const preferred =
      field === "end" && isISODate(value.start)
        ? value.start
        : isISODate(value.start)
          ? value.start
          : isISODate(value.end)
            ? value.end
            : today;
    const firstActive = clampDateToBounds(preferred, min, max);
    if (!isCompact && anchorEl) {
      const container = anchorEl.closest<HTMLElement>(".MuiDialogContent-root");
      if (container) {
        const anchorRect = anchorEl.getBoundingClientRect();
        const containerRect = container.getBoundingClientRect();
        const spaceBelow = window.innerHeight - anchorRect.bottom;
        const offset = anchorRect.top - containerRect.top;
        if (spaceBelow < 470 && offset > 12) {
          container.scrollTo({ top: container.scrollTop + offset - 12, behavior: "auto" });
        }
      }
    }
    setViewMonth(monthStart(firstActive));
    setActiveDate(firstActive);
    setActiveField(field);
    setDraftStart(committedStart);
    setDraftEnd(field === "end" ? "" : committedEnd);
    setHoverDate(null);
    setOpen(true);
  };

  const handleSelect = (iso: string) => {
    if (activeField === "end" && draftStart) {
      const next = normalizeDateRange(draftStart, iso, min, max);
      if (!next) {
        return;
      }
      onChange(next);
      setDraftStart(next.start);
      setDraftEnd(next.end);
      closePicker();
      return;
    }
    if (!draftStart || draftEnd) {
      setActiveField("start");
      setDraftStart(iso);
      setDraftEnd("");
      setHoverDate(null);
      return;
    }
    const next = normalizeDateRange(draftStart, iso, min, max);
    if (!next) {
      return;
    }
    onChange(next);
    setDraftStart(next.start);
    setDraftEnd(next.end);
    closePicker();
  };

  const applyResolvedRange = (next: DateRange | null) => {
    if (!next) {
      return;
    }
    onChange(next);
    setDraftStart(next.start);
    setDraftEnd(next.end);
    setViewMonth(monthStart(next.start));
    closePicker();
  };

  const handleClear = () => {
    onChange({ start: "", end: "" });
    setDraftStart("");
    setDraftEnd("");
    closePicker();
  };

  const resolvedPresets = presets
    .map((preset) => {
      const today = clampDateToBounds(todayLocalDate(), min, max);
      const resolved = preset.resolve(today);
      return { label: preset.label, range: normalizeDateRange(resolved.start, resolved.end, min, max) };
    })
    .filter((preset): preset is { label: string; range: DateRange } => preset.range !== null);

  const previewHover = draftStart && !draftEnd ? (hoverDate ?? activeDate) : null;

  const pickerPanel = (
    <>
      {resolvedPresets.length > 0 || canClear ? (
        <Box
          sx={{
            display: "flex",
            flexWrap: { xs: "nowrap", sm: "wrap" },
            overflowX: { xs: "auto", sm: "visible" },
            gap: 1,
            mb: { xs: 0.5, sm: 1 },
            pb: { xs: 0.5, sm: 0 },
            px: { xs: 0.75, sm: 0 },
          }}
        >
          {resolvedPresets.map((preset) => (
            <NeoButton
              key={preset.label}
              tone="outline"
              size="small"
              onClick={() => applyResolvedRange(preset.range)}
              sx={{ flexShrink: 0, whiteSpace: "nowrap", px: { xs: 1.25, sm: 1.75 } }}
            >
              {preset.label}
            </NeoButton>
          ))}
          {canClear ? (
            <NeoButton
              tone="outline"
              size="small"
              onClick={handleClear}
              sx={{ flexShrink: 0, whiteSpace: "nowrap", px: { xs: 1.25, sm: 1.75 } }}
            >
              {clearLabel}
            </NeoButton>
          ) : null}
        </Box>
      ) : null}
      <Typography
        role="status"
        aria-live="polite"
        variant="body2"
        color="text.secondary"
        sx={{ fontWeight: 700, fontSize: "0.78rem", mb: { xs: 0.5, sm: 1 }, px: { xs: 0.75, sm: 0 } }}
      >
        {activeField === "end" && draftStart
          ? "Pilih tanggal akhir."
          : draftStart && !draftEnd
            ? "Pilih tanggal akhir."
            : draftStart && draftEnd
              ? "Rentang dipilih."
              : "Pilih tanggal mulai."}
      </Typography>
      <DateCalendar
        month={viewMonth}
        onMonthChange={setViewMonth}
        activeDate={activeDate}
        onActiveDateChange={setActiveDate}
        onSelect={handleSelect}
        rangeStart={draftStart}
        rangeEnd={draftEnd}
        hoverDate={previewHover}
        onHoverDate={setHoverDate}
        min={min}
        max={max}
        labelledBy={dialogTitleId}
        onClose={closePicker}
      />
    </>
  );

  const panelSx = {
    width: { xs: "100%", sm: 420 },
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
    border: "2.5px solid",
    borderColor: "text.primary",
    borderRadius: `${tokens.radius.lg}px`,
    backgroundColor: "background.paper",
    boxShadow: tokens.shadows.lg,
    overflow: "auto",
  } as const;

  return (
    <Box role="group" aria-label={`${labelStart} sampai ${labelEnd}`} sx={{ minWidth: 0 }}>
      <Box
        ref={setAnchorEl}
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "minmax(0, 1fr) minmax(0, 1fr)" },
          gap: 1.5,
        }}
      >
        <DateFieldButton
          label={labelStart}
          value={draftStart && open ? draftStart : committedStart}
          placeholder="Pilih tanggal"
          onClick={() => openPicker("start")}
          disabled={disabled}
          error={error}
          required={required}
          describedBy={helperText ? helperId : undefined}
          hasPopup="dialog"
          expanded={open}
        />
        <DateFieldButton
          label={labelEnd}
          value={open ? draftEnd : committedEnd}
          placeholder="Pilih tanggal"
          onClick={() => openPicker("end")}
          disabled={disabled}
          error={error}
          required={required}
          describedBy={helperText ? helperId : undefined}
          hasPopup="dialog"
          expanded={open}
        />
      </Box>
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
            mt: isCompact ? { xs: 0.5, sm: 1.5 } : 1,
            ...(isCompact ? {} : { width: "100%", maxWidth: 420 }),
          }}
        >
          {pickerPanel}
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
              sx: { ...panelSx, mt: 1 },
            },
          }}
        >
          {pickerPanel}
        </Popover>
      ) : null}
    </Box>
  );
}
