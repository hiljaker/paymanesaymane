"use client";

import { useId, useState } from "react";

import Box from "@mui/material/Box";
import Popover from "@mui/material/Popover";
import Typography from "@mui/material/Typography";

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
  const helperId = useId();
  const dialogTitleId = useId();
  const [anchorEl, setAnchorEl] = useState<HTMLDivElement | null>(null);
  const [open, setOpen] = useState(false);
  const [viewMonth, setViewMonth] = useState(() => monthStart(todayLocalDate()));
  const [activeDate, setActiveDate] = useState(() => todayLocalDate());
  const normalizedValue = isISODate(value) ? value : "";

  const openPicker = () => {
    if (disabled) {
      return;
    }
    const fallback = clampDateToBounds(todayLocalDate(), min, max);
    const preferred = normalizedValue || fallback;
    const firstActive = clampDateToBounds(preferred, min, max);
    setViewMonth(monthStart(firstActive));
    setActiveDate(firstActive);
    setOpen(true);
  };

  const closePicker = () => {
    setOpen(false);
  };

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
            sx: {
              width: { xs: "min(340px, calc(100vw - 16px))", sm: 360 },
              maxWidth: "calc(100vw - 16px)",
              mt: 1,
              p: 2,
              border: "2.5px solid",
              borderColor: "text.primary",
              borderRadius: `${tokens.radius.lg}px`,
              backgroundColor: "background.paper",
              boxShadow: tokens.shadows.lg,
              overflow: "auto",
            },
          },
        }}
      >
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
        />
        <Box sx={{ display: "flex", justifyContent: "flex-end", mt: 1.5 }}>
          <Typography variant="body2" color="text.secondary" sx={{ fontWeight: 700, fontSize: "0.78rem" }}>
            Pilih tanggal dengan keyboard atau klik.
          </Typography>
        </Box>
      </Popover>
    </Box>
  );
}
