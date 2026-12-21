"use client";

import { useEffect, useState } from "react";
import NextLink from "next/link";
import { useRouter } from "next/navigation";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Skeleton from "@mui/material/Skeleton";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { NeoConfirmModal } from "@/components/common/NeoConfirmModal";
import { BudgetFormModal } from "@/components/dashboard/BudgetFormModal";
import { BudgetHistoryModal } from "@/components/dashboard/BudgetHistoryModal";
import { BudgetSelector } from "@/components/dashboard/BudgetSelector";
import { ExpenseFormModal } from "@/components/dashboard/ExpenseFormModal";
import { ExpenseImpactDialog, type ExpenseImpactSummary } from "@/components/dashboard/ExpenseImpactDialog";
import { ExpenseList } from "@/components/dashboard/ExpenseList";
import { RitmeStrip } from "@/components/dashboard/RitmeStrip";
import { SafeToSpendHero } from "@/components/dashboard/SafeToSpendHero";
import { SpendPreviewModal } from "@/components/dashboard/SpendPreviewModal";
import { StickerBoard } from "@/components/dashboard/StickerBoard";
import { TimelineStrip } from "@/components/dashboard/TimelineStrip";
import { TutupBukuCard } from "@/components/dashboard/TutupBukuCard";
import { WeeklyRecapCard } from "@/components/dashboard/WeeklyRecapCard";
import { InstallPrompt } from "@/components/pwa/InstallPrompt";
import {
  completeBudget,
  createBudget,
  deleteBudget,
  getBudgetState,
  listBudgets,
  updateBudget,
} from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import { listExpenses } from "@/lib/api/expenseApi";
import { getProgress } from "@/lib/api/rhythmApi";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { isUnauthorizedError, useMe } from "@/lib/hooks/useMe";
import { sendOrQueueMutation } from "@/lib/offline/queueStore";
import { categoryLabel, formatCompactDate, formatIDR, todayLocalDate } from "@/lib/utils/format";
import type { Budget, BudgetCreateInput, Expense, ExpenseCreateInput, ExpenseImpact, ExpenseMutation } from "@/types/api";
import { currentLoginPath } from "@/lib/utils/authRedirect";

const SELECTED_BUDGET_KEY = "pmsm_selected_budget";

export function DashboardView() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const isClient = useIsClient();
  const today = isClient ? todayLocalDate() : null;
  const [selectedBudgetId, setSelectedBudgetId] = useState<string | null>(() => {
    if (typeof window === "undefined") {
      return null;
    }
    return window.localStorage.getItem(SELECTED_BUDGET_KEY);
  });
  const [actionError, setActionError] = useState<string | null>(null);
  const [liveMessage, setLiveMessage] = useState("");
  const [pendingShortcut, setPendingShortcut] = useState<boolean>(() => {
    if (typeof window === "undefined") {
      return false;
    }
    return (
      new URLSearchParams(window.location.search).get("action") === "record" ||
      window.sessionStorage.getItem("pmsm_pending_record") === "1"
    );
  });

  const [budgetForm, setBudgetForm] = useState<{ open: boolean; budget: Budget | null }>({ open: false, budget: null });
  const [historyOpen, setHistoryOpen] = useState(false);
  const [expenseForm, setExpenseForm] = useState<{ open: boolean; expense: Expense | null; initialAmount?: number }>({
    open: false,
    expense: null,
  });
  const [previewState, setPreviewState] = useState<{ open: boolean; amount?: number }>({ open: false });
  const [impact, setImpact] = useState<{
    data: ExpenseImpact;
    variant: "saved" | "deleted";
    summary: ExpenseImpactSummary;
  } | null>(null);
  const [deletingExpense, setDeletingExpense] = useState<Expense | null>(null);
  const [deletingBudget, setDeletingBudget] = useState<Budget | null>(null);
  const [completingBudget, setCompletingBudget] = useState<Budget | null>(null);
  const [confirmPending, setConfirmPending] = useState(false);
  const [confirmError, setConfirmError] = useState<string | null>(null);

  const me = useMe();
  useEffect(() => {
    if (me.isError && isUnauthorizedError(me.error)) {
      router.replace(currentLoginPath());
    }
  }, [me.isError, me.error, router]);

  const ready = Boolean(me.data && today);
  const budgetsQuery = useQuery({
    queryKey: ["budgets"],
    queryFn: listBudgets,
    enabled: ready,
  });
  const budgets = budgetsQuery.data ?? [];
  const hasStoredSelection = Boolean(selectedBudgetId && budgets.some((budget) => budget.id === selectedBudgetId));
  const activeBudgetId = hasStoredSelection ? selectedBudgetId : (budgets[0]?.id ?? null);
  const selectedBudget = budgets.find((budget) => budget.id === activeBudgetId) ?? null;
  const hasBudgetSelection = Boolean(activeBudgetId && today && me.data);

  const selectBudget = (budgetId: string) => {
    setSelectedBudgetId(budgetId);
    window.localStorage.setItem(SELECTED_BUDGET_KEY, budgetId);
  };

  const stateQuery = useQuery({
    queryKey: ["budget-state", activeBudgetId, today],
    queryFn: () => getBudgetState(activeBudgetId ?? "", today ?? ""),
    enabled: hasBudgetSelection,
  });
  const expensesQuery = useQuery({
    queryKey: ["expenses", activeBudgetId],
    queryFn: () => listExpenses(activeBudgetId ?? ""),
    enabled: hasBudgetSelection,
  });
  const progressQuery = useQuery({
    queryKey: ["progress", today],
    queryFn: () => getProgress(today ?? ""),
    enabled: ready,
  });

  useEffect(() => {
    const handleRecordShortcut = () => setPendingShortcut(true);
    window.addEventListener("pmsm:record-expense", handleRecordShortcut);
    return () => window.removeEventListener("pmsm:record-expense", handleRecordShortcut);
  }, []);

  useEffect(() => {
    if (!isClient || !me.data) {
      return;
    }
    const params = new URLSearchParams(window.location.search);
    if (params.get("action") !== "record") {
      return;
    }
    params.delete("action");
    const query = params.toString();
    window.history.replaceState(null, "", `${window.location.pathname}${query ? `?${query}` : ""}`);
    const timer = window.setTimeout(() => setPendingShortcut(true), 0);
    return () => window.clearTimeout(timer);
  }, [isClient, me.data]);

  useEffect(() => {
    if (!pendingShortcut || budgetsQuery.isLoading || !me.data) {
      return;
    }
    const timer = window.setTimeout(() => {
      if (selectedBudget && selectedBudget.closedAt === null && today && selectedBudget.endDate >= today) {
        setExpenseForm({ open: true, expense: null });
      } else {
        setBudgetForm({ open: true, budget: null });
      }
      window.sessionStorage.removeItem("pmsm_pending_record");
      setPendingShortcut(false);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [pendingShortcut, budgetsQuery.isLoading, me.data, selectedBudget, today]);

  const invalidateBudgetData = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["budgets"] }),
      queryClient.invalidateQueries({ queryKey: ["budget-state"] }),
      queryClient.invalidateQueries({ queryKey: ["expenses"] }),
      queryClient.invalidateQueries({ queryKey: ["progress"] }),
    ]);
  };

  const closureMutation = useMutation({
    mutationFn: async (action: "close" | "undo") => {
      if (action === "close") {
        const result = await sendOrQueueMutation<{ date: string }>({
          kind: "closure.create",
          method: "POST",
          url: "/api/v1/day-closures",
          body: { date: today ?? "", referenceDate: today ?? "" },
          label: `Tutup Buku ${today ?? ""}`,
        });
        return { queued: result.queued };
      }
      const result = await sendOrQueueMutation<never>({
        kind: "closure.delete",
        method: "DELETE",
        url: `/api/v1/day-closures/${today ?? ""}`,
        label: `Buka lagi Tutup Buku ${today ?? ""}`,
      });
      return { queued: result.queued };
    },
    onSuccess: async (result, action) => {
      if (result.queued) {
        setLiveMessage(
          action === "close"
            ? "Offline: Tutup Buku masuk antrean dan akan dikirim saat online."
            : "Offline: buka Tutup Buku masuk antrean dan akan dikirim saat online.",
        );
      } else {
        setLiveMessage(
          action === "close"
            ? "Tutup Buku berhasil. Hari ini sudah ditandai ditinjau."
            : "Tutup Buku dibuka lagi. Hari ini belum ditandai ditinjau.",
        );
      }
      await queryClient.invalidateQueries({ queryKey: ["progress"] });
    },
    onError: (error) => setActionError(getErrorMessage(error)),
  });

  const handleBudgetSubmit = async (input: BudgetCreateInput) => {
    setActionError(null);
    const editing = budgetForm.budget;
    const saved = editing
      ? await updateBudget(editing.id, input)
      : await createBudget(input);
    await invalidateBudgetData();
    if (!editing) {
      selectBudget(saved.id);
    }
    setBudgetForm({ open: false, budget: null });
  };

  const handleExpenseSubmit = async (input: ExpenseCreateInput) => {
    if (!activeBudgetId) {
      throw new Error("Pilih anggaran terlebih dahulu.");
    }
    const editing = expenseForm.expense;
    const outcome = editing
      ? await sendOrQueueMutation<ExpenseMutation>({
          kind: "expense.update",
          method: "PATCH",
          url: `/api/v1/expenses/${editing.id}`,
          body: input,
          label: `Ubah pengeluaran ${editing.note || categoryLabel(editing.category)}`,
        })
      : await sendOrQueueMutation<ExpenseMutation>({
          kind: "expense.create",
          method: "POST",
          url: `/api/v1/budgets/${activeBudgetId}/expenses`,
          body: input,
          label: `Catat pengeluaran ${formatIDR(input.amount)}`,
        });
    if (outcome.queued) {
      setExpenseForm({ open: false, expense: null });
      setLiveMessage("Offline: pengeluaran masuk antrean dan akan dikirim saat online.");
      return;
    }
    const result = outcome.data;
    await invalidateBudgetData();
    setExpenseForm({ open: false, expense: null });
    setLiveMessage(editing ? "Perubahan pengeluaran tersimpan." : "Pengeluaran tersimpan.");
    if (result?.impact) {
      const saved = result.expense;
      setImpact({
        data: result.impact,
        variant: "saved",
        summary: saved
          ? {
              amount: saved.amount,
              occurredOn: saved.occurredOn,
              category: saved.category,
              note: saved.note,
            }
          : {
              amount: input.amount,
              occurredOn: input.occurredOn,
              category: input.category,
              note: input.note,
            },
      });
    }
  };

  const confirmDeleteExpense = async () => {
    if (!deletingExpense) {
      return;
    }
    const referenceDate = deletingExpense.occurredOn || today;
    if (!referenceDate) {
      return;
    }
    const deletingSummary: ExpenseImpactSummary = {
      amount: deletingExpense.amount,
      occurredOn: deletingExpense.occurredOn,
      category: deletingExpense.category,
      note: deletingExpense.note,
    };
    setConfirmPending(true);
    setConfirmError(null);
    try {
      if (deletingExpense.budgetId !== activeBudgetId) {
        setDeletingExpense(null);
        return;
      }
      const outcome = await sendOrQueueMutation<ExpenseMutation>({
        kind: "expense.delete",
        method: "DELETE",
        url: `/api/v1/expenses/${deletingExpense.id}?date=${referenceDate}`,
        label: `Hapus pengeluaran ${deletingExpense.note || categoryLabel(deletingExpense.category)}`,
      });
      await invalidateBudgetData();
      setDeletingExpense(null);
      if (outcome.queued) {
        setLiveMessage("Offline: hapus pengeluaran masuk antrean dan akan dikirim saat online.");
      } else {
        setLiveMessage("Pengeluaran dihapus dan jatah dihitung ulang.");
        if (outcome.data?.impact) {
          setImpact({ data: outcome.data.impact, variant: "deleted", summary: deletingSummary });
        }
      }
    } catch (error) {
      setConfirmError(getErrorMessage(error));
    } finally {
      setConfirmPending(false);
    }
  };

  const confirmDeleteBudget = async () => {
    if (!deletingBudget) {
      return;
    }
    setConfirmPending(true);
    setConfirmError(null);
    try {
      await deleteBudget(deletingBudget.id);
      await invalidateBudgetData();
      if (deletingBudget.id === activeBudgetId) {
        setSelectedBudgetId(null);
        window.localStorage.removeItem(SELECTED_BUDGET_KEY);
      }
      setDeletingBudget(null);
    } catch (error) {
      setConfirmError(getErrorMessage(error));
    } finally {
      setConfirmPending(false);
    }
  };

  const confirmCompleteBudget = async () => {
    if (!completingBudget || !today) {
      return;
    }
    setConfirmPending(true);
    setConfirmError(null);
    try {
      await completeBudget(completingBudget.id, today);
      await invalidateBudgetData();
      setCompletingBudget(null);
    } catch (error) {
      setConfirmError(getErrorMessage(error));
    } finally {
      setConfirmPending(false);
    }
  };

  if (!today || me.isLoading) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Skeleton variant="rounded" height={180} />
        <Skeleton variant="rounded" height={280} sx={{ mt: 3 }} />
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

  const periodEnded = Boolean(selectedBudget && today && today > selectedBudget.endDate);
  const canMutate = selectedBudget !== null && selectedBudget.closedAt === null && !periodEnded;
  const periodRunning =
    selectedBudget !== null && today >= selectedBudget.startDate && today <= selectedBudget.endDate;
  const stateCompleted =
    stateQuery.data?.status === "COMPLETED" || Boolean(selectedBudget?.closedAt) || periodEnded;
  const expensePeriodState: "active" | "not-started" | "read-only" = stateCompleted
    ? "read-only"
    : stateQuery.data?.status === "NOT_STARTED"
      ? "not-started"
      : "active";
  const previewReferenceDate =
    selectedBudget && today
      ? today < selectedBudget.startDate
        ? selectedBudget.startDate
        : today > selectedBudget.endDate
          ? selectedBudget.endDate
          : today
      : today;
  const closedToday =
    progressQuery.data?.week.days.find((day) => day.date === today)?.closed ?? false;
  const tutupBadge = selectedBudget?.closedAt
    ? ({ label: "Periode ditutup", tone: "gray" } as const)
    : selectedBudget && today && today < selectedBudget.startDate
      ? ({ label: "Belum mulai", tone: "blue" } as const)
      : periodEnded
        ? ({ label: "Periode berakhir", tone: "gray" } as const)
        : closedToday
          ? ({ label: "Hari ini tertutup", tone: "mint" } as const)
          : ({ label: "Belum ditutup", tone: "yellow" } as const);

  let closeDisabledNote: string | undefined;
  if (selectedBudget?.closedAt) {
    closeDisabledNote = "Periode anggaran sudah ditutup.";
  } else if (selectedBudget && today < selectedBudget.startDate) {
    closeDisabledNote = "Periode anggaran belum dimulai.";
  } else if (selectedBudget && today > selectedBudget.endDate) {
    closeDisabledNote = "Periode anggaran sudah berakhir.";
  }

  const stateLoading = budgetsQuery.isLoading || (hasBudgetSelection && stateQuery.isLoading);
  const stateError = stateQuery.isError ? getErrorMessage(stateQuery.error) : null;

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 1, sm: 2, md: 4 }, pb: 2 }}
    >
      <Box
        sx={{
          mb: { xs: 1, md: 2.5 },
          display: "flex",
          alignItems: "flex-end",
          justifyContent: "space-between",
          gap: 1.5,
          flexWrap: "wrap",
        }}
      >
        <Box>
          <Typography variant="overline" color="text.secondary" sx={{ display: { xs: "none", sm: "block" } }}>
            BUKU KAS HARIAN
          </Typography>
          <Typography component="h1" variant="h2" sx={{ fontSize: { xs: "1.5rem", sm: "2rem" } }}>
            Ringkasan Harian
          </Typography>
        </Box>
        {budgets.length > 0 ? (
          <NeoButton
            component={NextLink}
            href="/import"
            tone="outline"
            size="small"
            sx={{ display: { xs: "none", sm: "inline-flex", md: "none" } }}
          >
            Impor Mutasi
          </NeoButton>
        ) : null}
      </Box>

      {actionError ? (
        <Alert severity="error" role="alert" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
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
      ) : budgetsQuery.isLoading ? (
        <Skeleton variant="rounded" height={64} />
      ) : budgets.length === 0 ? (
        <NeoCard tone="warm" sx={{ p: { xs: 3, sm: 5 }, textAlign: "center" }}>
          <NeoBadge tone="yellow">Langkah pertama</NeoBadge>
          <Typography component="h2" variant="h2" sx={{ mt: 2, fontSize: { xs: "1.6rem", sm: "2rem" } }}>
            Buat anggaran pertamamu.
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1, mx: "auto", maxWidth: 560 }}>
            Tiga langkah, selesai: buat anggaran, catat pengeluaran pertama, lalu tutup buku hari ini.
          </Typography>
          <Box
            component="ol"
            sx={{
              mt: 2.5,
              mx: "auto",
              maxWidth: 460,
              pl: 0,
              listStyle: "none",
              display: "grid",
              gap: 1,
              textAlign: "left",
            }}
          >
            {["Buat anggaran: nama, total uang, periode, hari aktif.", "Catat pengeluaran pertamamu.", "Tutup Buku untuk menutup hari dan mulai ritme."].map(
              (step, index) => (
                <Box
                  component="li"
                  key={step}
                  sx={{
                    display: "flex",
                    alignItems: "center",
                    gap: 1.25,
                    border: "2px solid",
                    borderColor: "text.primary",
                    borderRadius: "12px",
                    backgroundColor: "background.paper",
                    color: "text.primary",
                    px: 1.5,
                    py: 1,
                    fontWeight: 700,
                    fontSize: "0.85rem",
                  }}
                >
                  <NeoBadge tone="yellow">{index + 1}</NeoBadge>
                  {step}
                </Box>
              ),
            )}
          </Box>
          <Box sx={{ mt: 3, display: "flex", gap: 1.5, justifyContent: "center", flexWrap: "wrap" }}>
            <NeoButton onClick={() => setBudgetForm({ open: true, budget: null })}>Buat Anggaran Pertama</NeoButton>
          </Box>
        </NeoCard>
      ) : (
        <>
          {stateLoading ? (
            <Box sx={{ display: "grid", gap: 2 }}>
              <Skeleton variant="rounded" height={290} />
              <Skeleton variant="rounded" height={180} />
            </Box>
          ) : stateError ? (
            <Alert
              severity="error"
              role="alert"
              action={
                <NeoButton tone="outline" size="small" onClick={() => void stateQuery.refetch()}>
                  Coba lagi
                </NeoButton>
              }
            >
              Gagal memuat angka anggaran: {stateError}
            </Alert>
          ) : stateQuery.data ? (
            <Box sx={{ display: "grid", gap: { xs: 1.5, sm: 2.5 }, gridTemplateColumns: "minmax(0, 1fr)" }}>
              <BudgetSelector
                budgets={budgets}
                activeBudgetId={activeBudgetId}
                selectedBudget={selectedBudget}
                periodRunning={periodRunning}
                onSelect={selectBudget}
                onCreate={() => setBudgetForm({ open: true, budget: null })}
                onEdit={() => {
                  if (selectedBudget) {
                    setBudgetForm({ open: true, budget: selectedBudget });
                  }
                }}
                onComplete={() => {
                  if (selectedBudget) {
                    setCompletingBudget(selectedBudget);
                  }
                }}
                onDelete={() => {
                  if (selectedBudget) {
                    setDeletingBudget(selectedBudget);
                  }
                }}
              />

              <SafeToSpendHero
                state={stateQuery.data}
                canMutate={canMutate}
                statusLabelOverride={selectedBudget?.closedAt ? "Periode ditutup" : periodEnded ? "Periode berakhir" : undefined}
                completionNote={
                  selectedBudget?.closedAt
                    ? "Periode anggaran sudah ditutup. Ringkasan akhir bersifat baca saja."
                    : periodEnded
                      ? "Periode anggaran sudah berakhir. Ringkasan akhir bersifat baca saja."
                      : undefined
                }
                onRecordExpense={() => setExpenseForm({ open: true, expense: null })}
                onPreview={() => setPreviewState({ open: true })}
              />

              <InstallPrompt />

              <Box
                sx={{
                  display: "grid",
                  gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "repeat(2, minmax(0, 1fr))" },
                  gap: 2.5,
                  alignItems: "start",
                }}
              >
                <TutupBukuCard
                  closedToday={closedToday}
                  enabled={canMutate && periodRunning && Boolean(progressQuery.data)}
                  disabledNote={closeDisabledNote}
                  pending={closureMutation.isPending}
                  badgeLabel={tutupBadge.label}
                  badgeTone={tutupBadge.tone}
                  onCloseToday={() => closureMutation.mutate("close")}
                  onUndoToday={() => closureMutation.mutate("undo")}
                />
                {progressQuery.data ? (
                  <RitmeStrip week={progressQuery.data.week} referenceDate={today} />
                ) : (
                  <Skeleton variant="rounded" height={190} />
                )}
              </Box>

              {progressQuery.isError ? (
                <Alert
                  severity="error"
                  role="alert"
                  action={
                    <NeoButton tone="outline" size="small" onClick={() => void progressQuery.refetch()}>
                      Coba lagi
                    </NeoButton>
                  }
                >
                  Gagal memuat ritme mingguan: {getErrorMessage(progressQuery.error)}
                </Alert>
              ) : null}

              <Box sx={{ display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", lg: "minmax(0, 1.15fr) minmax(0, 0.85fr)" }, gap: 2.5, alignItems: "start" }}>
                <TimelineStrip
                  timeline={
                    stateCompleted
                      ? stateQuery.data.timeline.filter((day) => !today || day.date <= today)
                      : stateQuery.data.timeline
                  }
                  referenceDate={today}
                  completed={stateCompleted}
                />
                {expensesQuery.isLoading ? (
                  <Skeleton variant="rounded" height={260} />
                ) : expensesQuery.isError ? (
                  <Alert
                    severity="error"
                    role="alert"
                    action={
                      <NeoButton tone="outline" size="small" onClick={() => void expensesQuery.refetch()}>
                        Coba lagi
                      </NeoButton>
                    }
                  >
                    Gagal memuat pengeluaran: {getErrorMessage(expensesQuery.error)}
                  </Alert>
                ) : (
                  <ExpenseList
                    key={activeBudgetId ?? "expense-list"}
                    expenses={expensesQuery.data ?? []}
                    canMutate={canMutate}
                    periodState={expensePeriodState}
                    periodStartDate={selectedBudget?.startDate}
                    periodEndDate={selectedBudget?.endDate}
                    onEdit={(expense) => setExpenseForm({ open: true, expense })}
                    onDelete={(expense) => setDeletingExpense(expense)}
                  />
                )}
              </Box>

              {progressQuery.data ? (
                <NeoCard component="section" aria-labelledby="review-checks-heading" sx={{ p: 2.5, display: "grid", gap: 2.5 }}>
                  <Box>
                    <Typography id="review-checks-heading" component="h2" variant="h4">
                      Rapor & stiker tinjauan
                    </Typography>
                    <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                      Ringkasan kebiasaan meninjau dan stiker yang sudah didapat.
                    </Typography>
                  </Box>
                  <WeeklyRecapCard progress={progressQuery.data} embedded completed={stateCompleted} />
                  <StickerBoard badges={progressQuery.data.badges} embedded />
                </NeoCard>
              ) : null}

              <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                <NeoButton tone="outline" size="small" onClick={() => setHistoryOpen(true)}>
                  Riwayat Siklus
                </NeoButton>
                <NeoButton component={NextLink} href="/import" tone="outline" size="small">
                  Impor Mutasi
                </NeoButton>
              </Box>
            </Box>
          ) : null}
        </>
      )}

      <BudgetFormModal
        open={budgetForm.open}
        budget={budgetForm.budget}
        onClose={() => setBudgetForm({ open: false, budget: null })}
        onSubmit={handleBudgetSubmit}
      />
      <BudgetHistoryModal
        open={historyOpen}
        budgets={budgets}
        currentBudgetId={activeBudgetId}
        onSelect={(budgetId) => {
          selectBudget(budgetId);
          setHistoryOpen(false);
        }}
        onClose={() => setHistoryOpen(false)}
      />
      <ExpenseFormModal
        open={expenseForm.open}
        expense={expenseForm.expense}
        referenceDate={today}
        initialAmount={expenseForm.initialAmount}
        budgetId={activeBudgetId ?? undefined}
        periodStartDate={selectedBudget?.startDate}
        periodEndDate={selectedBudget?.endDate}
        onClose={() => setExpenseForm({ open: false, expense: null })}
        onSubmit={handleExpenseSubmit}
      />
      <SpendPreviewModal
        open={previewState.open}
        budgetId={activeBudgetId}
        referenceDate={previewReferenceDate ?? today ?? ""}
        initialAmount={previewState.amount}
        onClose={() => setPreviewState({ open: false })}
        onRecord={(amount) => {
          setPreviewState({ open: false });
          setExpenseForm({ open: true, expense: null, initialAmount: amount });
        }}
      />
      <ExpenseImpactDialog
        open={Boolean(impact)}
        impact={impact?.data ?? null}
        variant={impact?.variant ?? "saved"}
        summary={impact?.summary ?? null}
        onClose={() => setImpact(null)}
        onRecordAnother={
          impact?.variant === "saved"
            ? () => {
                setImpact(null);
                setExpenseForm({ open: true, expense: null });
              }
            : undefined
        }
      />
      <NeoConfirmModal
        open={Boolean(deletingExpense)}
        title="Hapus pengeluaran?"
        message={
          deletingExpense
            ? `Pengeluaran ${
                deletingExpense.note
                  ? `"${deletingExpense.note}" (${categoryLabel(deletingExpense.category)})`
                  : categoryLabel(deletingExpense.category)
              } ${formatIDR(deletingExpense.amount)} tanggal ${formatCompactDate(deletingExpense.occurredOn)} akan dihapus dan jatah dihitung ulang. Tindakan ini tidak bisa dibatalkan.`
            : ""
        }
        confirmLabel="Hapus Pengeluaran"
        isLoading={confirmPending}
        error={confirmError}
        onCancel={() => {
          if (!confirmPending) {
            setDeletingExpense(null);
            setConfirmError(null);
          }
        }}
        onConfirm={() => {
          void confirmDeleteExpense();
        }}
      />
      <NeoConfirmModal
        open={Boolean(deletingBudget)}
        title="Hapus anggaran?"
        message={
          deletingBudget
            ? `Anggaran "${deletingBudget.name}" beserta seluruh pengeluaran dan tutup bukunya akan dihapus permanen.`
            : ""
        }
        confirmLabel="Hapus Anggaran"
        isLoading={confirmPending}
        error={confirmError}
        onCancel={() => {
          if (!confirmPending) {
            setDeletingBudget(null);
            setConfirmError(null);
          }
        }}
        onConfirm={() => {
          void confirmDeleteBudget();
        }}
      />
      <NeoConfirmModal
        open={Boolean(completingBudget)}
        title="Tutup periode anggaran?"
        message={
          completingBudget
            ? `Setelah "${completingBudget.name}" ditutup, pengeluaran dan konfigurasinya tidak dapat diubah lagi.`
            : ""
        }
        confirmLabel="Tutup Periode"
        tone="primary"
        isLoading={confirmPending}
        error={confirmError}
        onCancel={() => {
          if (!confirmPending) {
            setCompletingBudget(null);
            setConfirmError(null);
          }
        }}
        onConfirm={() => {
          void confirmCompleteBudget();
        }}
      />
    </Box>
  );
}
