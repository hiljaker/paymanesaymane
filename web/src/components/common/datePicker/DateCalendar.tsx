"use client";

import { useEffect, useRef } from "react";
import type { KeyboardEvent } from "react";

import ChevronLeftIcon from "@mui/icons-material/ChevronLeft";
import ChevronRightIcon from "@mui/icons-material/ChevronRight";
import CloseIcon from "@mui/icons-material/Close";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import {
  addMonthsClamped,
  addMonthsToMonthStart,
  clampDateToBounds,
  formatMonthLabel,
  monthCalendarWeeks,
  monthStart,
  startOfWeekMonday,
} from "@/lib/utils/dateRange";
import { addDays, formatLongDate, todayLocalDate } from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";

const WEEKDAY_LABELS = [
  { short: "Sen", long: "Senin" },
  { short: "Sel", long: "Selasa" },
  { short: "Rab", long: "Rabu" },
  { short: "Kam", long: "Kamis" },
  { short: "Jum", long: "Jumat" },
  { short: "Sab", long: "Sabtu" },
  { short: "Min", long: "Minggu" },
] as const;

interface DateCalendarProps {
  month: string;
  onMonthChange: (month: string) => void;
  activeDate: string;
  onActiveDateChange: (date: string) => void;
  onSelect: (date: string) => void;
  rangeStart?: string;
  rangeEnd?: string;
  hoverDate?: string | null;
  onHoverDate?: (date: string | null) => void;
  min?: string;
  max?: string;
  labelledBy: string;
  onClose?: () => void;
  selectionMode?: "single" | "range";
}

export function DateCalendar({
  month,
  onMonthChange,
  activeDate,
  onActiveDateChange,
  onSelect,
  rangeStart,
  rangeEnd,
  hoverDate,
  onHoverDate,
  min,
  max,
  labelledBy,
  onClose,
  selectionMode = "range",
}: DateCalendarProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const gridRef = useRef<HTMLDivElement | null>(null);
  const focusRequestedRef = useRef(true);
  const yellow = theme.palette.primary.main;
  const rangeTint = isDark ? "rgba(255, 210, 51, 0.32)" : "rgba(255, 225, 93, 0.42)";
  const subtle = isDark ? tokens.colors.subtle.dark : tokens.colors.subtle.light;
  const weeks = monthCalendarWeeks(month);
  const previousMonth = addMonthsToMonthStart(month, -1);
  const nextMonth = addMonthsToMonthStart(month, 1);
  const canGoPrevious = !min || previousMonth >= monthStart(min);
  const canGoNext = !max || nextMonth <= monthStart(max);

  const selectedStart = rangeStart && rangeStart !== "" ? rangeStart : undefined;
  const selectedEnd = rangeEnd && rangeEnd !== "" ? rangeEnd : undefined;
  const previewEnd = selectedStart && !selectedEnd && hoverDate ? hoverDate : undefined;
  const previewBounds = (() => {
    const high = selectedEnd ?? previewEnd;
    if (!selectedStart || !high) {
      return null;
    }
    return selectedStart <= high ? { low: selectedStart, high } : { low: high, high: selectedStart };
  })();

  useEffect(() => {
    const grid = gridRef.current;
    if (!grid) {
      return;
    }
    const shouldFocus = focusRequestedRef.current || grid.contains(document.activeElement);
    if (!shouldFocus) {
      return;
    }
    const dayButton = grid.querySelector<HTMLButtonElement>(`button[data-date="${activeDate}"]`);
    if (dayButton) {
      dayButton.focus({ preventScroll: true });
      focusRequestedRef.current = false;
    }
  }, [activeDate, month]);

  const moveActiveDate = (candidate: string) => {
    if ((min && candidate < min) || (max && candidate > max)) {
      return;
    }
    const bounded = clampDateToBounds(candidate, min, max);
    const targetMonth = monthStart(bounded);
    focusRequestedRef.current = true;
    onActiveDateChange(bounded);
    if (targetMonth !== month) {
      onMonthChange(targetMonth);
    }
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    let candidate: string | null = null;
    switch (event.key) {
      case "ArrowLeft":
        candidate = addDays(activeDate, -1);
        break;
      case "ArrowRight":
        candidate = addDays(activeDate, 1);
        break;
      case "ArrowUp":
        candidate = addDays(activeDate, -7);
        break;
      case "ArrowDown":
        candidate = addDays(activeDate, 7);
        break;
      case "Home":
        candidate = startOfWeekMonday(activeDate);
        break;
      case "End":
        candidate = addDays(startOfWeekMonday(activeDate), 6);
        break;
      case "PageUp":
        candidate = addMonthsClamped(activeDate, -1);
        break;
      case "PageDown":
        candidate = addMonthsClamped(activeDate, 1);
        break;
      default:
        return;
    }
    event.preventDefault();
    moveActiveDate(candidate);
  };

  const navigateMonth = (delta: number) => {
    const nextActive = addMonthsClamped(activeDate, delta);
    if ((min && nextActive < min) || (max && nextActive > max)) {
      return;
    }
    onActiveDateChange(nextActive);
    onMonthChange(addMonthsToMonthStart(month, delta));
  };

  return (
    <Box>
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, mb: { xs: 0.25, sm: 1.5 }, px: { xs: 0.5, sm: 0 } }}>
        <IconButton
          size="small"
          aria-label="Bulan sebelumnya"
          onClick={() => navigateMonth(-1)}
          disabled={!canGoPrevious}
        >
          <ChevronLeftIcon fontSize="small" />
        </IconButton>
        <Typography
          id={labelledBy}
          component="p"
          sx={{
            flex: 1,
            minWidth: 0,
            fontWeight: 800,
            fontSize: { xs: "0.85rem", sm: "0.95rem" },
            textAlign: "center",
            whiteSpace: "nowrap",
          }}
        >
          {formatMonthLabel(month)}
        </Typography>
        <Box sx={{ display: "flex", alignItems: "center", gap: 0.5 }}>
          <IconButton size="small" aria-label="Bulan berikutnya" onClick={() => navigateMonth(1)} disabled={!canGoNext}>
            <ChevronRightIcon fontSize="small" />
          </IconButton>
          {onClose ? (
            <IconButton size="small" aria-label="Tutup kalender" onClick={onClose}>
              <CloseIcon fontSize="small" />
            </IconButton>
          ) : null}
        </Box>
      </Box>
      <Box
        role="grid"
        aria-labelledby={labelledBy}
        ref={gridRef}
        onKeyDown={handleKeyDown}
        onMouseLeave={() => onHoverDate?.(null)}
        sx={{ display: "grid", gap: { xs: 0.25, sm: 0.5 } }}
      >
        <Box
          role="row"
          sx={{
            display: "grid",
            gridTemplateColumns: "repeat(7, minmax(0, 1fr))",
            rowGap: 0.25,
            columnGap: { xs: "0.5px", sm: 0.25 },
          }}
        >
          {WEEKDAY_LABELS.map((weekday) => (
            <Box
              key={weekday.short}
              role="columnheader"
              aria-label={weekday.long}
              sx={{ textAlign: "center", fontSize: "0.75rem", fontWeight: 800, color: "text.secondary", py: { xs: 0.25, sm: 0.5 } }}
            >
              {weekday.short}
            </Box>
          ))}
        </Box>
        {weeks.map((week, weekIndex) => (
          <Box
            key={`week-${weekIndex}`}
            role="row"
            sx={{
              display: "grid",
              gridTemplateColumns: "repeat(7, minmax(0, 1fr))",
              rowGap: 0.25,
              columnGap: { xs: "0.5px", sm: 0.25 },
            }}
          >
            {week.map((iso, dayIndex) => {
              if (!iso) {
                return <Box key={`empty-${weekIndex}-${dayIndex}`} role="gridcell" aria-hidden="true" />;
              }
              const isDisabled = Boolean((min && iso < min) || (max && iso > max));
              const isStart = iso === selectedStart;
              const isEnd = iso === selectedEnd;
              const isPreviewEnd = Boolean(previewEnd && iso === previewEnd);
              const isEndpoint = isStart || isEnd || isPreviewEnd;
              const isInRange = Boolean(previewBounds && iso >= previewBounds.low && iso <= previewBounds.high);
              const isToday = iso === todayLocalDate();
              const isFocused = iso === activeDate;
              return (
                <Box
                  key={iso}
                  role="gridcell"
                  aria-selected={isInRange || undefined}
                  sx={{ minWidth: 0 }}
                >
                  <Box
                    component="button"
                    type="button"
                    data-date={iso}
                    disabled={isDisabled}
                    tabIndex={isFocused ? 0 : -1}
                    aria-label={`${formatLongDate(iso)}${
                      selectionMode === "single"
                        ? isInRange
                          ? ", dipilih"
                          : ""
                        : isEndpoint
                          ? isStart && isEnd
                            ? ", awal dan akhir rentang"
                            : isStart
                              ? ", awal rentang"
                              : ", akhir rentang"
                          : isInRange
                            ? ", dalam rentang"
                            : ""
                    }`}
                    aria-current={isToday ? "date" : undefined}
                    onMouseEnter={() => onHoverDate?.(iso)}
                    onFocus={() => onActiveDateChange(iso)}
                    onClick={() => onSelect(iso)}
                    sx={{
                      appearance: "none",
                      width: "100%",
                      minHeight: 44,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      border: "2px solid transparent",
                      borderRadius: "8px",
                      backgroundColor: isEndpoint ? yellow : isInRange ? rangeTint : "transparent",
                      color: isEndpoint ? "#000000" : "text.primary",
                      borderColor: isToday && !isEndpoint ? "text.primary" : isEndpoint ? "#000000" : "transparent",
                      boxShadow: isEndpoint ? tokens.shadows.sm : "none",
                      fontWeight: isEndpoint || isToday ? 900 : 600,
                      fontSize: "0.82rem",
                      cursor: isDisabled ? "not-allowed" : "pointer",
                      opacity: isDisabled ? 0.32 : 1,
                      transition: "background-color 100ms ease, transform 100ms ease",
                      "&:hover:not(:disabled)": { backgroundColor: isEndpoint ? yellow : isInRange ? rangeTint : subtle },
                      "&:active:not(:disabled)": {
                        transform: "translate(1px, 1px)",
                        boxShadow: "none",
                      },
                    }}
                  >
                    {Number(iso.slice(8, 10))}
                  </Box>
                </Box>
              );
            })}
          </Box>
        ))}
      </Box>
    </Box>
  );
}
