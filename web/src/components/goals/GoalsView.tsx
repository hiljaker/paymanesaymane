"use client";

import { useEffect, useState } from "react";

import { useRouter } from "next/navigation";

import { useQuery, useQueryClient } from "@tanstack/react-query";

import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Skeleton from "@mui/material/Skeleton";
import Typography from "@mui/material/Typography";

import { NeoBadge } from "@/components/common/NeoBadge";
import { NeoButton } from "@/components/common/NeoButton";
import { NeoCard } from "@/components/common/NeoCard";
import { NeoConfirmModal } from "@/components/common/NeoConfirmModal";
import { ContributionFormModal } from "@/components/goals/ContributionFormModal";
import { GoalFormModal } from "@/components/goals/GoalFormModal";
import { listBudgets } from "@/lib/api/budgetApi";
import { getErrorMessage } from "@/lib/api/client";
import {
  createGoal,
  createGoalContribution,
  deleteGoal,
  listGoals,
  updateGoal,
} from "@/lib/api/goalApi";
import { useIsClient } from "@/lib/hooks/useIsClient";
import { isUnauthorizedError, useMe } from "@/lib/hooks/useMe";
import {
  GOAL_STATUS_LABELS,
  formatCompactDate,
  formatIDR,
  formatPercentFromBps,
  todayLocalDate,
} from "@/lib/utils/format";
import { tokens } from "@/theme/tokens";
import type { Goal, GoalCreateInput } from "@/types/api";

export function GoalsView() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const isClient = useIsClient();
  const today = isClient ? todayLocalDate() : null;

  const [form, setForm] = useState<{ open: boolean; goal: Goal | null }>({ open: false, goal: null });
  const [contributingGoal, setContributingGoal] = useState<Goal | null>(null);
  const [deletingGoal, setDeletingGoal] = useState<Goal | null>(null);
  const [pending, setPending] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [liveMessage, setLiveMessage] = useState("");

  const me = useMe();
  useEffect(() => {
    if (me.isError && isUnauthorizedError(me.error)) {
      router.replace("/auth/login");
    }
  }, [me.isError, me.error, router]);

  const ready = Boolean(me.data && today);
  const budgetsQuery = useQuery({ queryKey: ["budgets"], queryFn: listBudgets, enabled: ready });
  const goalsQuery = useQuery({
    queryKey: ["goals", today],
    queryFn: () => listGoals(today ?? ""),
    enabled: ready,
  });

  const refreshGoals = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["goals"] }),
      queryClient.invalidateQueries({ queryKey: ["budget-state"] }),
      queryClient.invalidateQueries({ queryKey: ["budgets"] }),
    ]);
  };

  const handleGoalSubmit = async (input: GoalCreateInput) => {
    setActionError(null);
    if (form.goal) {
      await updateGoal(form.goal.id, input);
    } else {
      await createGoal(input);
    }
    await refreshGoals();
    setForm({ open: false, goal: null });
  };

  const handleContributionSubmit = async (
    input: { amount: number; occurredOn: string; note: string; referenceDate: string },
    idempotencyKey: string,
  ) => {
    if (!contributingGoal) {
      return;
    }
    setActionError(null);
    const result = await createGoalContribution(contributingGoal.id, input, idempotencyKey);
    setLiveMessage(
      `Setoran ${formatIDR(result.contribution.amount)} untuk ${contributingGoal.name} tersimpan. Progress ${formatPercentFromBps(result.progress.progressBps)}.`,
    );
    await refreshGoals();
    setContributingGoal(null);
  };

  const handleDeleteGoal = async () => {
    if (!deletingGoal) {
      return;
    }
    setPending(true);
    setActionError(null);
    try {
      await deleteGoal(deletingGoal.id);
      setLiveMessage(`Goal ${deletingGoal.name} dihapus.`);
      await refreshGoals();
      setDeletingGoal(null);
    } catch (error) {
      setActionError(getErrorMessage(error));
    } finally {
      setPending(false);
    }
  };

  const handleToggleArchive = async (goal: Goal) => {
    setPending(true);
    setActionError(null);
    const nextStatus = goal.status === "ACTIVE" ? "ARCHIVED" : "ACTIVE";
    try {
      await updateGoal(goal.id, { status: nextStatus });
      setLiveMessage(
        nextStatus === "ARCHIVED"
          ? `Goal ${goal.name} diarsipkan. Reserve berhenti dihitung.`
          : `Goal ${goal.name} diaktifkan kembali.`,
      );
      await refreshGoals();
    } catch (error) {
      setActionError(getErrorMessage(error));
    } finally {
      setPending(false);
    }
  };

  if (!today || me.isLoading) {
    return (
      <Box component="main" id="konten-utama" sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, py: 4 }}>
        <Skeleton variant="rounded" height={140} />
        <Skeleton variant="rounded" height={300} sx={{ mt: 2.5 }} />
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
  const goals = goalsQuery.data ?? [];
  const budgetName = (budgetId: string | null) =>
    budgetId ? (budgets.find((budget) => budget.id === budgetId)?.name ?? "Budget tidak ditemukan") : "Tanpa budget";

  return (
    <Box
      component="main"
      id="konten-utama"
      sx={{ maxWidth: 1200, mx: "auto", px: { xs: 2, sm: 3 }, pt: { xs: 3, md: 4 }, pb: 3, display: "grid", gap: 3, gridTemplateColumns: "minmax(0, 1fr)" }}
    >
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", gap: 2, flexWrap: "wrap" }}>
        <Box>
          <Typography variant="overline" color="text.secondary">
            GOALS & SINKING FUNDS
          </Typography>
          <Typography component="h1" variant="h2">
            Goals
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5, maxWidth: 640 }}>
            Kumpulkan uang untuk target tertentu. Setoran per periode pada goal yang tertaut budget akan direservasi
            sehingga tidak dianggap uang belanja.
          </Typography>
        </Box>
        <NeoButton onClick={() => setForm({ open: true, goal: null })}>Tambah Goal</NeoButton>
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
        <Alert severity="error" role="alert">
          Gagal memuat daftar budget: {getErrorMessage(budgetsQuery.error)}
        </Alert>
      ) : null}

      {goalsQuery.isLoading ? (
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "repeat(2, minmax(0, 1fr))" }, gap: 2.5 }}>
          <Skeleton variant="rounded" height={230} />
          <Skeleton variant="rounded" height={230} />
        </Box>
      ) : goalsQuery.isError ? (
        <Alert
          severity="error"
          role="alert"
          action={
            <NeoButton tone="outline" size="small" onClick={() => void goalsQuery.refetch()}>
              Coba lagi
            </NeoButton>
          }
        >
          Gagal memuat goals: {getErrorMessage(goalsQuery.error)}
        </Alert>
      ) : goals.length === 0 ? (
        <NeoCard sx={{ p: { xs: 3, sm: 5 }, textAlign: "center" }}>
          <NeoBadge tone="mint">Langkah berikutnya</NeoBadge>
          <Typography component="h2" variant="h2" sx={{ mt: 2, fontSize: { xs: "1.5rem", sm: "1.9rem" } }}>
            Belum ada goal.
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1, maxWidth: 540, mx: "auto" }}>
            Buat target pertama seperti dana darurat atau liburan. Tanggal target yang sudah lewat hanya ditandai
            sebagai lewat target, bukan error.
          </Typography>
          <Box sx={{ mt: 3 }}>
            <NeoButton onClick={() => setForm({ open: true, goal: null })}>Buat Goal Pertama</NeoButton>
          </Box>
        </NeoCard>
      ) : (
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "repeat(2, minmax(0, 1fr))" }, gap: 2.5, alignItems: "start" }}>
          {goals.map((goal) => {
            const percent = Math.max(0, Math.min(100, goal.progress.progressBps / 100));
            const archived = goal.status === "ARCHIVED";
            return (
              <NeoCard
                key={goal.id}
                component="section"
                aria-labelledby={`goal-${goal.id}`}
                sx={{ p: 2.5, display: "grid", gap: 1.25, opacity: archived ? 0.85 : 1 }}
              >
                <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1, alignItems: "center", flexWrap: "wrap" }}>
                  <Typography id={`goal-${goal.id}`} component="h2" variant="h4">
                    {goal.name}
                  </Typography>
                  <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
                    <NeoBadge tone={archived ? "gray" : "mint"}>{GOAL_STATUS_LABELS[goal.status] ?? goal.status}</NeoBadge>
                    {goal.progress.achieved ? <NeoBadge tone="yellow">Tercapai</NeoBadge> : null}
                    {goal.progress.overdue ? <NeoBadge tone="coral">Lewat Target</NeoBadge> : null}
                  </Box>
                </Box>

                <Box>
                  <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 1, flexWrap: "wrap" }}>
                    <Typography
                      sx={{
                        fontFamily: tokens.fonts.mono,
                        fontWeight: 700,
                        fontSize: "1.35rem",
                        fontVariantNumeric: "tabular-nums",
                      }}
                    >
                      {formatIDR(goal.progress.savedAmount)}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      dari target {formatIDR(goal.targetAmount)}
                    </Typography>
                  </Box>
                  <Box
                    role="progressbar"
                    aria-label={`Progress ${goal.name}`}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={Math.round(percent)}
                    sx={{
                      mt: 1,
                      border: "2.5px solid",
                      borderColor: "text.primary",
                      borderRadius: "9999px",
                      p: "2px",
                      backgroundColor: "background.default",
                    }}
                  >
                    <Box
                      sx={{
                        width: `${percent}%`,
                        minWidth: goal.progress.savedAmount > 0 ? 4 : 0,
                        height: 12,
                        borderRadius: "9999px",
                        backgroundColor: archived
                          ? tokens.colors.gray.light
                          : goal.progress.overdue
                            ? tokens.colors.coral.light
                            : tokens.colors.mint.light,
                        border: goal.progress.savedAmount > 0 ? "1.5px solid #000000" : "none",
                      }}
                    />
                  </Box>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.75 }}>
                    {formatPercentFromBps(goal.progress.progressBps)} · sisa {formatIDR(goal.progress.remainingAmount)}
                    {goal.progress.overdue
                      ? ` · kurang ${formatIDR(goal.progress.shortfallAmount)} dari target`
                      : ""}
                  </Typography>
                </Box>

                <Box component="dl" sx={{ m: 0, display: "grid", gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" }, gap: 0.75 }}>
                  <Box>
                    <Typography component="dt" variant="caption" color="text.secondary" sx={{ fontWeight: 700 }}>
                      Tanggal target
                    </Typography>
                    <Typography component="dd" variant="body2" sx={{ m: 0, fontWeight: 700 }}>
                      {formatCompactDate(goal.targetDate)}
                    </Typography>
                  </Box>
                  <Box>
                    <Typography component="dt" variant="caption" color="text.secondary" sx={{ fontWeight: 700 }}>
                      Setoran per periode
                    </Typography>
                    <Typography component="dd" variant="body2" sx={{ m: 0, fontWeight: 700 }}>
                      {goal.contributionPerPeriod > 0 ? formatIDR(goal.contributionPerPeriod) : "Tanpa reserve"}
                    </Typography>
                  </Box>
                  <Box sx={{ gridColumn: { sm: "1 / -1" } }}>
                    <Typography component="dt" variant="caption" color="text.secondary" sx={{ fontWeight: 700 }}>
                      Budget terkait
                    </Typography>
                    <Typography component="dd" variant="body2" sx={{ m: 0, fontWeight: 700 }}>
                      {budgetName(goal.budgetId)}
                    </Typography>
                  </Box>
                </Box>

                <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap", mt: 0.5 }}>
                  <NeoButton
                    size="small"
                    onClick={() => setContributingGoal(goal)}
                    disabled={archived || pending}
                    aria-label={`Catat setoran untuk ${goal.name}`}
                  >
                    Catat Setoran
                  </NeoButton>
                  <NeoButton size="small" tone="outline" onClick={() => setForm({ open: true, goal })} disabled={pending}>
                    Ubah
                  </NeoButton>
                  <NeoButton
                    size="small"
                    tone="outline"
                    onClick={() => void handleToggleArchive(goal)}
                    disabled={pending}
                    aria-label={`${archived ? "Aktifkan kembali" : "Arsipkan"} ${goal.name}`}
                  >
                    {archived ? "Aktifkan" : "Arsipkan"}
                  </NeoButton>
                  <NeoButton
                    size="small"
                    tone="danger"
                    onClick={() => setDeletingGoal(goal)}
                    disabled={pending}
                    aria-label={`Hapus goal ${goal.name}`}
                  >
                    Hapus
                  </NeoButton>
                </Box>
              </NeoCard>
            );
          })}
        </Box>
      )}

      <GoalFormModal
        open={form.open}
        goal={form.goal}
        budgets={budgets}
        onClose={() => setForm({ open: false, goal: null })}
        onSubmit={handleGoalSubmit}
      />
      <ContributionFormModal
        open={Boolean(contributingGoal)}
        goal={contributingGoal}
        referenceDate={today}
        onClose={() => setContributingGoal(null)}
        onSubmit={handleContributionSubmit}
      />
      <NeoConfirmModal
        open={Boolean(deletingGoal)}
        title="Hapus goal?"
        message={
          deletingGoal
            ? `Goal "${deletingGoal.name}" beserta seluruh riwayat setorannya akan dihapus permanen. Pengeluaran dan budget tidak berubah.`
            : ""
        }
        confirmLabel="Hapus Goal"
        isLoading={pending}
        onCancel={() => setDeletingGoal(null)}
        onConfirm={() => void handleDeleteGoal()}
      />
    </Box>
  );
}
