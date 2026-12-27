"use client";

import { useEffect, useState } from "react";

import NextLink from "next/link";
import { useRouter } from "next/navigation";

import { type QueryKey, useQuery, useQueryClient } from "@tanstack/react-query";

import ChevronLeftIcon from "@mui/icons-material/ChevronLeft";
import ChevronRightIcon from "@mui/icons-material/ChevronRight";
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Skeleton from "@mui/material/Skeleton";
import Typography from "@mui/material/Typography";
import { useTheme } from "@mui/material/styles";

import { NeoBadge, type BadgeTone } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { NeoConfirmModal } from "@/components/common/NeoConfirmModal";
import { CommitmentFormModal } from "@/components/commitments/CommitmentFormModal";
import { RulebookButton } from "@/components/dashboard/RulebookButton";
import { listBudgets } from "@/lib/api/budgetApi";
import {
  createPlannedItem,
  deletePlannedItem,
  listOccurrences,
  listPlannedItems,
  payOccurrence,
  skipOccurrence,
  unskipOccurrence,
  updatePlannedItem,
} from "@/lib/api/commitmentApi";
import { getErrorMessage } from "@/lib/api/client";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { isUnauthorizedError, useMe } from "@/lib/hooks/useMe";
import {
  DIRECTION_LABELS,
  OCCURRENCE_STATUS_LABELS,
  addDays,
  formatCompactDate,
  formatIDR,
  formatShortDate,
  monthRange,
  parseISODate,
  scheduleSummary,
  todayLocalDate,
} from "@/lib/utils/format";
import { ON_COLOR_INK, tokens } from "@/theme/tokens";
import type { Occurrence, OccurrenceStatus, PlannedItem, PlannedItemCreateInput } from "@/types/api";
import { currentLoginPath } from "@/lib/utils/authRedirect";
import { addMonthsToMonthStart } from "@/lib/utils/dateRange";

type PendingAction = "pay" | "skip" | "unskip";

const statusTone: Record<OccurrenceStatus, BadgeTone> = {
  PLANNED: "blue",
  PAID: "mint",
  SKIPPED: "gray",
  OVERDUE: "coral",
};

const statusSymbol: Record<OccurrenceStatus, string> = {
  PLANNED: "○",
  PAID: "✓",
  SKIPPED: "–",
  OVERDUE: "!",
};

const weekdayHeaders = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"];

export function CommitmentsView() {
  const router = useRouter();
  const theme = useTheme();
  const isDark = theme.palette.mode === "dark";
  const queryClient = useQueryClient();
  const isClient = useIsClient();
  const today = isClient ? todayLocalDate() : null;
  const baseDate = today ?? "2026-01-01";
  const [calendarMonth, setCalendarMonth] = useState<string | null>(null);
  const month = monthRange(calendarMonth ?? baseDate);
  const upcomingEnd = addDays(baseDate, 30);

  const [form, setForm] = useState<{ open: boolean; item: PlannedItem | null }>({ open: false, item: null });
  const [deletingItem, setDeletingItem] = useState<PlannedItem | null>(null);
  const [pendingAction, setPendingAction] = useState<{ occurrence: Occurrence; action: PendingAction } | null>(null);
  const [actionPending, setActionPending] = useState(false);
  const [confirmError, setConfirmError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [liveMessage, setLiveMessage] = useState("");

  const me = useMe();
  useEffect(() => {
    if (me.isError && isUnauthorizedError(me.error)) {
      router.replace(currentLoginPath());
    }
  }, [me.isError, me.error, router]);

  const ready = Boolean(me.data && today);
  const budgetsQuery = useQuery({ queryKey: ["budgets"], queryFn: listBudgets, enabled: ready });
  const itemsQuery = useQuery({ queryKey: ["planned-items"], queryFn: listPlannedItems, enabled: ready });
  const upcomingQuery = useQuery({
    queryKey: ["planned-occurrences", "upcoming", today, upcomingEnd],
    queryFn: () => listOccurrences(today ?? baseDate, upcomingEnd, today ?? baseDate),
    enabled: ready,
  });
  const monthQuery = useQuery({
    queryKey: ["planned-occurrences", "month", month.start, month.end, today],
    queryFn: () => listOccurrences(month.start, month.end, today ?? baseDate),
    enabled: ready,
  });

  const refreshPlanning = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["planned-items"] }),
      queryClient.invalidateQueries({ queryKey: ["planned-occurrences"] }),
      queryClient.invalidateQueries({ queryKey: ["budgets"] }),
      queryClient.invalidateQueries({ queryKey: ["budget-state"] }),
      queryClient.invalidateQueries({ queryKey: ["expenses"] }),
      queryClient.invalidateQueries({ queryKey: ["progress"] }),
    ]);
  };

  const handleItemSubmit = async (input: PlannedItemCreateInput) => {
    setActionError(null);
    if (form.item) {
      await updatePlannedItem(form.item.id, input);
    } else {
      await createPlannedItem(input);
    }
    await refreshPlanning();
    setForm({ open: false, item: null });
  };

  const handleDeleteItem = async () => {
    if (!deletingItem) {
      return;
    }
    setActionPending(true);
    setConfirmError(null);
    try {
      await deletePlannedItem(deletingItem.id);
      setLiveMessage(`Komitmen ${deletingItem.name} dihapus.`);
      await refreshPlanning();
      setDeletingItem(null);
    } catch (error) {
      setConfirmError(getErrorMessage(error));
    } finally {
      setActionPending(false);
    }
  };

  const handleOccurrenceAction = async () => {
    if (!pendingAction) {
      return;
    }
    const { occurrence, action } = pendingAction;
    setActionPending(true);
    setConfirmError(null);
    let snapshot: Array<[QueryKey, Occurrence[] | undefined]> = [];
    if (action === "skip" || action === "unskip") {
      snapshot = queryClient.getQueriesData<Occurrence[]>({ queryKey: ["planned-occurrences"] });
      const nextStatus: OccurrenceStatus =
        action === "skip" ? "SKIPPED" : today && occurrence.date < today ? "OVERDUE" : "PLANNED";
      queryClient.setQueriesData<Occurrence[]>({ queryKey: ["planned-occurrences"] }, (old) =>
        old?.map((item) =>
          item.plannedItemId === occurrence.plannedItemId && item.date === occurrence.date
            ? { ...item, status: nextStatus, expenseId: action === "unskip" ? null : item.expenseId }
            : item,
        ),
      );
    }
    try {
      if (action === "pay") {
        await payOccurrence(occurrence.plannedItemId, occurrence.date, today ?? occurrence.date);
        setLiveMessage(`${occurrence.name} ditandai dibayar.`);
      } else if (action === "skip") {
        await skipOccurrence(occurrence.plannedItemId, occurrence.date);
        setLiveMessage(`${occurrence.name} dilewati.`);
      } else {
        await unskipOccurrence(occurrence.plannedItemId, occurrence.date);
        setLiveMessage(`Melewati ${occurrence.name} dibatalkan.`);
      }
      await refreshPlanning();
      setPendingAction(null);
    } catch (error) {
      for (const [key, data] of snapshot) {
        queryClient.setQueryData(key, data);
      }
      setConfirmError(getErrorMessage(error));
      await refreshPlanning();
    } finally {
      setActionPending(false);
    }
  };

  if (!today || me.isLoading) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Skeleton variant="rounded" height={140} />
        <Skeleton variant="rounded" height={320} sx={{ mt: 2.5 }} />
      </Box>
    );
  }
  if (me.isError && !isUnauthorizedError(me.error)) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Alert severity="error" role="alert">
          Gagal memuat sesi: {getErrorMessage(me.error)}
        </Alert>
      </Box>
    );
  }
  if (!me.data) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Typography variant="body1" color="text.secondary">
          Mengarahkan ke halaman masuk...
        </Typography>
      </Box>
    );
  }

  const budgets = budgetsQuery.data ?? [];
  const items = itemsQuery.data ?? [];
  const upcoming = upcomingQuery.data ?? [];
  const monthOccurrences = monthQuery.data ?? [];
  const firstWeekdayOffset = (parseISODate(month.start).getDay() + 6) % 7;

  const byDate = new Map<string, Occurrence[]>();
  for (const occurrence of monthOccurrences) {
    const list = byDate.get(occurrence.date) ?? [];
    list.push(occurrence);
    byDate.set(occurrence.date, list);
  }

  const leadingBlanks = Array.from({ length: firstWeekdayOffset }, () => null);
  const trailingBlanks = Array.from({ length: (7 - ((leadingBlanks.length + month.days.length) % 7)) % 7 }, () => null);
  const calendarCells: Array<string | null> = [...leadingBlanks, ...month.days, ...trailingBlanks];
  const calendarWeeks: Array<Array<string | null>> = [];
  for (let index = 0; index < calendarCells.length; index += 7) {
    calendarWeeks.push(calendarCells.slice(index, index + 7));
  }

  const confirmation = pendingAction
    ? {
        title:
          pendingAction.action === "pay"
            ? pendingAction.occurrence.direction === "income"
              ? "Tandai pemasukan diterima?"
              : "Tandai tagihan dibayar?"
            : pendingAction.action === "skip"
              ? "Lewati jadwal ini?"
              : "Batalkan melewati jadwal?",
        message:
          pendingAction.action === "pay"
            ? `${pendingAction.occurrence.direction === "income" ? "Pemasukan" : "Pengeluaran"} ${formatIDR(pendingAction.occurrence.amount)} untuk "${pendingAction.occurrence.name}" tanggal ${formatCompactDate(pendingAction.occurrence.date)} akan dicatat dan cadangan dihitung ulang.`
            : pendingAction.action === "skip"
              ? `Jadwal "${pendingAction.occurrence.name}" tanggal ${formatCompactDate(pendingAction.occurrence.date)} akan dilewati. Cadangan jadwal ini dilepas.`
              : `Melewati jadwal "${pendingAction.occurrence.name}" tanggal ${formatCompactDate(pendingAction.occurrence.date)} akan dibatalkan. Cadangan dihitung lagi.`,
        confirmLabel:
          pendingAction.action === "pay" ? "Tandai Dibayar" : pendingAction.action === "skip" ? "Lewati" : "Batal Lewati",
        tone: pendingAction.action === "skip" ? ("danger" as const) : ("primary" as const),
      }
    : null;

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 3, md: 4 }, pb: 3, display: "grid", gap: 3, gridTemplateColumns: "minmax(0, 1fr)" }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", gap: 2, flexWrap: "wrap" }}>
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", gap: 2, flexWrap: "wrap" }}>
        <Box>
          <Typography component="h1" variant="h2">
            Komitmen Berulang
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1, maxWidth: 620 }}>
            Tagihan mendatang mengurangi dana yang bisa dibagi sebelum jatah harian dihitung. Pemasukan hanya informasi
            dan tidak mengubah aritmetika anggaran.
          </Typography>
        </Box>
        <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap", alignItems: "center" }}>
          <RulebookButton />
          {items.length > 0 ? (
            <NeoButton onClick={() => setForm({ open: true, item: null })}>
              Tambah Komitmen
            </NeoButton>
          ) : null}
        </Box>
      </Box>
      </Box>

      {actionError ? (
        <Alert severity="error" role="alert" onClose={() => setActionError(null)}>
          {actionError}
        </Alert>
      ) : null}
      <Box role="status" aria-live="polite" className="sr-only">
        {liveMessage}
      </Box>
      {budgetsQuery.isError ? (
        <Alert
          severity="error"
          role="alert"
          action={
            <NeoButton tone="outline" size="small" onClick={() => void budgetsQuery.refetch()}>
              Coba lagi
            </NeoButton>
          }
        >
          Gagal memuat anggaran: {getErrorMessage(budgetsQuery.error)}
        </Alert>
      ) : null}
      {budgetsQuery.data && budgets.length === 0 ? (
        <Alert severity="info">
          Belum ada anggaran. Pemasukan tetap bisa dicatat, tetapi tagihan butuh anggaran.{" "}
          <NextLink href="/dashboard" style={{ color: "inherit", fontWeight: 800, textDecoration: "underline" }}>
            Buat anggaran di Beranda
          </NextLink>.
        </Alert>
      ) : null}

      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "minmax(0, 1fr)", lg: "minmax(0, 0.95fr) minmax(0, 1.05fr)" },
          gridTemplateAreas: {
            xs: '"upcoming" "calendar" "items"',
            lg: '"upcoming calendar" "items calendar"',
          },
          gridTemplateRows: { xs: "auto", lg: "max-content 1fr" },
          gap: 2.5,
          alignItems: "start",
        }}
      >
        <NeoCard component="section" aria-labelledby="upcoming-heading" sx={{ p: 2.5, gridArea: "upcoming", minWidth: 0 }}>
          <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "center", mb: 1.5 }}>
            <Typography id="upcoming-heading" component="h2" variant="h4">
              Daftar mendatang (30 hari)
            </Typography>
            <NeoBadge tone="blue">{upcoming.length} jadwal</NeoBadge>
          </Box>
          {upcomingQuery.isLoading ? (
            <Skeleton variant="rounded" height={200} />
          ) : upcomingQuery.isError ? (
            <Alert
              severity="error"
              role="alert"
              action={
                <NeoButton tone="outline" size="small" onClick={() => void upcomingQuery.refetch()}>
                  Coba lagi
                </NeoButton>
              }
            >
              Gagal memuat jadwal: {getErrorMessage(upcomingQuery.error)}
            </Alert>
          ) : upcoming.length === 0 ? (
            <Box sx={{ border: "2px dashed", borderColor: "text.primary", borderRadius: "12px", p: 2.5, textAlign: "center" }}>
              <Typography variant="body2" color="text.secondary">
                Belum ada jadwal tagihan atau pemasukan dalam 30 hari ke depan. Tambah komitmen atau sesuaikan tanggal jadwalnya.
              </Typography>
            </Box>
          ) : (
            <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0 }}>
              {upcoming.map((occurrence) => {
                const key = `${occurrence.plannedItemId}:${occurrence.date}`;
                const label = OCCURRENCE_STATUS_LABELS[occurrence.status] ?? occurrence.status;
                const dayDiff = today
                  ? Math.round(
                      (Date.parse(`${occurrence.date}T00:00:00`) - Date.parse(`${today}T00:00:00`)) / 86_400_000,
                    )
                  : Number.POSITIVE_INFINITY;
                const isNear =
                  occurrence.direction === "expense" &&
                  (occurrence.status === "PLANNED" || occurrence.status === "OVERDUE") &&
                  dayDiff >= 0 &&
                  dayDiff <= 3;
                return (
                  <Box
                    component="li"
                    key={key}
                    sx={{
                      py: 1.5,
                      borderTop: "1.5px solid",
                      borderColor: "divider",
                      ...(isNear
                        ? { borderLeft: `4px solid ${isDark ? tokens.colors.yellow.dark : tokens.colors.yellow.light}`, pl: 1.25 }
                        : {}),
                      "&:first-of-type": { borderTop: "none", pt: 0 },
                      display: "grid",
                      gap: 1,
                    }}
                  >
                    <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, flexWrap: "wrap", alignItems: "center" }}>
                      <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                        <Typography variant="body2" sx={{ fontWeight: 800 }}>
                          {formatShortDate(occurrence.date)}
                        </Typography>
                        <NeoBadge tone={occurrence.direction === "income" ? "mint" : "yellow"}>
                          {DIRECTION_LABELS[occurrence.direction] ?? occurrence.direction}
                        </NeoBadge>
                        <NeoBadge tone={statusTone[occurrence.status]}>{label}</NeoBadge>
                      </Box>
                      <Typography
                        sx={{
                          fontFamily: tokens.fonts.mono,
                          fontWeight: 700,
                          fontSize: "0.9rem",
                          fontVariantNumeric: "tabular-nums",
                        }}
                      >
                        {formatIDR(occurrence.amount)}
                      </Typography>
                    </Box>
                    <Typography variant="body2" sx={{ fontWeight: 700, overflowWrap: "anywhere" }}>
                      {occurrence.name}
                    </Typography>
                    {occurrence.note ? (
                      <Typography variant="body2" color="text.secondary">
                        {occurrence.note}
                      </Typography>
                    ) : null}
                    {occurrence.direction === "expense" ? (
                      <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                        {occurrence.status === "PLANNED" || occurrence.status === "OVERDUE" ? (
                          <>
                            <NeoButton
                              size="small"
                              tone="secondary"
                              aria-label={`Tandai dibayar ${occurrence.name} ${occurrence.date}`}
                              onClick={() => { setConfirmError(null); setPendingAction({ occurrence, action: "pay" }); }}
                            >
                              Tandai Dibayar
                            </NeoButton>
                            <NeoButton
                              size="small"
                              tone="outline"
                              aria-label={`Lewati ${occurrence.name} ${occurrence.date}`}
                              onClick={() => { setConfirmError(null); setPendingAction({ occurrence, action: "skip" }); }}
                            >
                              Lewati
                            </NeoButton>
                          </>
                        ) : null}
                        {occurrence.status === "SKIPPED" ? (
                          <NeoButton
                            size="small"
                            tone="outline"
                            aria-label={`Batal lewati ${occurrence.name} ${occurrence.date}`}
                            onClick={() => { setConfirmError(null); setPendingAction({ occurrence, action: "unskip" }); }}
                          >
                            Batal Lewati
                          </NeoButton>
                        ) : null}
                      </Box>
                    ) : null}
                  </Box>
                );
              })}
            </Box>
          )}
        </NeoCard>

        <NeoCard component="section" aria-labelledby="calendar-heading" sx={{ p: 2.5, gridArea: "calendar", minWidth: 0 }}>
          <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, mb: 1.5 }}>
            <Typography id="calendar-heading" component="h2" variant="h4">
              <Box component="span" sx={{ display: { xs: "inline", sm: "none" } }}>
                Jadwal{" "}
              </Box>
              <Box component="span" sx={{ display: { xs: "none", sm: "inline" } }}>
                Kalender{" "}
              </Box>
              {formatCompactDate(month.start).split(" ").slice(1).join(" ")}
            </Typography>
            <Box sx={{ display: "flex", gap: 0.5 }}>
              <IconButton
                size="small"
                aria-label="Bulan sebelumnya"
                onClick={() => setCalendarMonth(addMonthsToMonthStart(month.start, -1))}
              >
                <ChevronLeftIcon fontSize="small" />
              </IconButton>
              <IconButton
                size="small"
                aria-label="Bulan berikutnya"
                onClick={() => setCalendarMonth(addMonthsToMonthStart(month.start, 1))}
              >
                <ChevronRightIcon fontSize="small" />
              </IconButton>
            </Box>
          </Box>
          {monthQuery.isLoading ? (
            <Skeleton variant="rounded" height={240} />
          ) : monthQuery.isError ? (
            <Alert
              severity="error"
              role="alert"
              action={
                <NeoButton tone="outline" size="small" onClick={() => void monthQuery.refetch()}>
                  Coba lagi
                </NeoButton>
              }
            >
              Gagal memuat kalender: {getErrorMessage(monthQuery.error)}
            </Alert>
          ) : (
            <>
              <Box sx={{ display: { xs: "none", sm: "block" } }}>
                <Box
                  component="table"
                  aria-label="Kalender jadwal bulan ini"
                  sx={{ width: "100%", borderCollapse: "separate", borderSpacing: "4px", tableLayout: "fixed" }}
                >
              <Box component="thead">
                <Box component="tr">
                  {weekdayHeaders.map((day) => (
                    <Box
                      component="th"
                      scope="col"
                      key={day}
                      sx={{ fontSize: "0.75rem", fontWeight: 800, textAlign: "center", color: "text.secondary", py: 0.5 }}
                    >
                      {day}
                    </Box>
                  ))}
                </Box>
              </Box>
              <Box component="tbody">
                {calendarWeeks.map((week, weekIndex) => (
                  <Box component="tr" key={`week-${weekIndex}`}>
                    {week.map((day, dayIndex) => {
                      if (!day) {
                        return <Box component="td" key={`empty-${weekIndex}-${dayIndex}`} aria-hidden="true" />;
                      }
                      const dayOccurrences = byDate.get(day) ?? [];
                      const isToday = day === today;
                      return (
                        <Box
                          component="td"
                          key={day}
                          aria-label={`${formatCompactDate(day)}: ${
                            dayOccurrences.length === 0
                              ? "tidak ada jadwal"
                              : dayOccurrences
                                  .map(
                                    (occ) =>
                                      `${occ.name} ${
                                        OCCURRENCE_STATUS_LABELS[occ.status] ?? occ.status
                                      } ${formatIDR(occ.amount)}`,
                                  )
                                  .join(", ")
                          }`}
                          sx={{
                            verticalAlign: "top",
                            height: 68,
                            border: isToday ? "2.5px solid #000000" : "1.5px solid",
                            borderColor: isToday ? "#000000" : "divider",
                            borderRadius: "8px",
                            p: 0.5,
                            backgroundColor: isToday
                              ? isDark
                                ? tokens.colors.yellow.dark
                                : tokens.colors.yellow.light
                              : "background.default",
                            color: isToday ? ON_COLOR_INK : "text.primary",
                            overflow: "hidden",
                          }}
                        >
                          <Typography component="span" sx={{ display: "block", fontSize: "0.75rem", fontWeight: 800 }}>
                            {Number(day.slice(8))}
                          </Typography>
                          {dayOccurrences.slice(0, 2).map((occ) => (
                            <Typography
                              key={`${occ.plannedItemId}:${occ.date}`}
                              component="span"
                              title={`${occ.name}: ${OCCURRENCE_STATUS_LABELS[occ.status] ?? occ.status}`}
                              sx={{
                                display: "-webkit-box",
                                WebkitLineClamp: 2,
                                WebkitBoxOrient: "vertical",
                                overflow: "hidden",
                                overflowWrap: "anywhere",
                                fontSize: "0.78rem",
                                fontWeight: 700,
                                lineHeight: 1.25,
                                color: isToday ? ON_COLOR_INK : "text.primary",
                              }}
                            >
                              {statusSymbol[occ.status]} {occ.name}
                            </Typography>
                          ))}
                          {dayOccurrences.length > 2 ? (
                            <Typography component="span" sx={{ display: "block", fontSize: "0.72rem", fontWeight: 800 }}>
                              +{dayOccurrences.length - 2}
                            </Typography>
                          ) : null}
                        </Box>
                      );
                    })}
                  </Box>
                ))}
              </Box>
                </Box>
              </Box>
              <Box
                component="ul"
                aria-label="Daftar jadwal bulan ini"
                sx={{ display: { xs: "grid", sm: "none" }, listStyle: "none", m: 0, p: 0 }}
              >
                {[...monthOccurrences]
                  .sort((a, b) => a.date.localeCompare(b.date))
                  .map((occ) => (
                    <Box
                      component="li"
                      key={`${occ.plannedItemId}:${occ.date}`}
                      sx={{
                        py: 1.25,
                        borderTop: "1.5px solid",
                        borderColor: "divider",
                        "&:first-of-type": { borderTop: "none", pt: 0 },
                      }}
                    >
                      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 1 }}>
                        <Box sx={{ minWidth: 0 }}>
                          <Typography component="p" sx={{ fontWeight: 800, fontSize: "0.9rem", overflowWrap: "anywhere" }}>
                            {occ.name}
                          </Typography>
                          <Typography variant="body2" color="text.secondary">
                            {formatShortDate(occ.date)} · {DIRECTION_LABELS[occ.direction] ?? occ.direction}
                          </Typography>
                        </Box>
                        <NeoBadge tone={statusTone[occ.status]}>
                          {OCCURRENCE_STATUS_LABELS[occ.status] ?? occ.status}
                        </NeoBadge>
                      </Box>
                      <Typography
                        component="p"
                        sx={{ mt: 0.75, fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: "0.9rem" }}
                      >
                        {formatIDR(occ.amount)}
                      </Typography>
                    </Box>
                  ))}
                {monthOccurrences.length === 0 ? (
                  <Typography component="li" variant="body2" color="text.secondary">
                    Tidak ada jadwal tagihan atau pemasukan bulan ini.
                  </Typography>
                ) : null}
              </Box>
            </>
          )}
          <Typography variant="caption" color="text.secondary" component="p" sx={{ display: { xs: "none", sm: "block" }, mt: 1 }}>
            Simbol: ✓ terbayar · – dilewati · ! terlambat · ○ mendatang
          </Typography>
        </NeoCard>

        <NeoCard component="section" aria-labelledby="planned-items-heading" sx={{ p: 2.5, gridArea: "items", minWidth: 0 }}>
        <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "center", mb: 1.5 }}>
          <Typography id="planned-items-heading" component="h2" variant="h4">
            Daftar Komitmen
          </Typography>
          <NeoBadge tone="gray">{items.length} komitmen</NeoBadge>
        </Box>
        {itemsQuery.isLoading ? (
          <Skeleton variant="rounded" height={160} />
        ) : itemsQuery.isError ? (
          <Alert
            severity="error"
            role="alert"
            action={
              <NeoButton tone="outline" size="small" onClick={() => void itemsQuery.refetch()}>
                Coba lagi
              </NeoButton>
            }
          >
            Gagal memuat daftar komitmen: {getErrorMessage(itemsQuery.error)}
          </Alert>
        ) : items.length === 0 ? (
          <Box sx={{ border: "2px dashed", borderColor: "text.primary", borderRadius: "12px", p: 3, textAlign: "center" }}>
            <Typography variant="body2" color="text.secondary">
              Belum ada komitmen. Mulai dari tagihan rutin seperti listrik atau langganan, atau catat pemasukan
              terencana agar kalendermu lengkap.
            </Typography>
            <Box sx={{ mt: 2 }}>
              <NeoButton onClick={() => setForm({ open: true, item: null })}>Tambah Komitmen Pertama</NeoButton>
            </Box>
          </Box>
        ) : (
          <Box component="ul" sx={{ listStyle: "none", m: 0, p: 0, display: "grid" }}>
            {items.map((item) => (
              <Box
                component="li"
                key={item.id}
                sx={{
                  display: "flex",
                  justifyContent: "space-between",
                  gap: 1.5,
                  flexWrap: "wrap",
                  alignItems: "center",
                  py: 1.5,
                  borderTop: "1.5px solid",
                  borderColor: "divider",
                  "&:first-of-type": { borderTop: "none", pt: 0 },
                }}
              >
                <Box sx={{ minWidth: 0 }}>
                  <Box sx={{ display: "flex", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                    <Typography variant="body1" sx={{ fontWeight: 800, overflowWrap: "anywhere" }}>
                      {item.name}
                    </Typography>
                    <NeoBadge tone={item.direction === "income" ? "mint" : "yellow"}>
                      {DIRECTION_LABELS[item.direction] ?? item.direction}
                    </NeoBadge>
                    <Typography
                      component="span"
                      sx={{ fontFamily: tokens.fonts.mono, fontWeight: 700, fontSize: "0.9rem" }}
                    >
                      {formatIDR(item.amount)}
                    </Typography>
                  </Box>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                    {scheduleSummary(item.frequency, item.interval)} · mulai {formatCompactDate(item.startDate)}
                    {item.endDate ? ` s.d. ${formatCompactDate(item.endDate)}` : ""}
                    {item.note ? ` · ${item.note}` : ""}
                  </Typography>
                </Box>
                <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                  <NeoButton size="small" tone="outline" onClick={() => setForm({ open: true, item })}>
                    Ubah
                  </NeoButton>
                  <NeoButton size="small" tone="outline" onClick={() => { setConfirmError(null); setDeletingItem(item); }}>
                    Hapus
                  </NeoButton>
                </Box>
              </Box>
            ))}
          </Box>
        )}
        </NeoCard>
      </Box>

      <CommitmentFormModal
        open={form.open}
        item={form.item}
        budgets={budgets}
        defaultBudgetId={budgets[0]?.id ?? ""}
        onClose={() => setForm({ open: false, item: null })}
        onSubmit={handleItemSubmit}
      />
      <NeoConfirmModal
        open={Boolean(deletingItem)}
        title="Hapus komitmen?"
        message={
          deletingItem
            ? `Komitmen "${deletingItem.name}" dan jadwalnya akan dihapus permanen. Pengeluaran yang sudah pernah dibuat tetap tersimpan sebagai fakta.`
            : ""
        }
        confirmLabel="Hapus Komitmen"
        isLoading={actionPending}
        error={confirmError}
        onCancel={() => {
          if (!actionPending) {
            setDeletingItem(null);
            setConfirmError(null);
          }
        }}
        onConfirm={() => void handleDeleteItem()}
      />
      <NeoConfirmModal
        open={Boolean(confirmation)}
        title={confirmation?.title ?? ""}
        message={confirmation?.message ?? ""}
        confirmLabel={confirmation?.confirmLabel ?? "Lanjutkan"}
        tone={confirmation?.tone ?? "primary"}
        isLoading={actionPending}
        error={confirmError}
        onCancel={() => {
          if (!actionPending) {
            setPendingAction(null);
            setConfirmError(null);
          }
        }}
        onConfirm={() => void handleOccurrenceAction()}
      />
    </Box>
  );
}
