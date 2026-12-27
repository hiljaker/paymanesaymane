/**
 * Data contoh untuk landing page.
 *
 * Semua angka di sini adalah fixture statis yang sudah diverifikasi terhadap
 * aturan Budget Engine (lihat sampleScenario.test.ts). Modul ini bukan engine:
 * landing page tidak menghitung anggaran pengguna, hanya menampilkan contoh
 * yang angkanya konsisten dengan invariant produk.
 */

export interface LandingReserve {
  name: string;
  timing: string;
  amount: number;
}

export interface LandingTimelineDay {
  label: string;
  date: string;
  baseAllocation: number;
  carryAdjustment: number;
  allocation: number;
  spent: number;
  remainingAfterDay: number;
  isToday: boolean;
}

export interface LandingSpendPreset {
  amount: number;
  safeTodayAfter: number;
  tomorrowAllocationAfter: number;
  deficit: number;
  remainingBudgetAfter: number;
}

export interface LandingModeSnapshot {
  id: "CARRY_FORWARD" | "REBALANCE";
  label: string;
  safeToday: number;
  tomorrowAllocation: number;
  description: string;
}

const START_DAY = 1;
const ACTIVE_DAY_COUNT = 7;

function isoDay(dayOffset: number): string {
  return `2027-01-${String(START_DAY + dayOffset).padStart(2, "0")}`;
}

export const landingScenario = {
  budget: {
    name: "Uang Bulanan",
    totalBudget: 1_400_000,
    reservedAmount: 350_000,
    disposablePool: 1_050_000,
    activeDayCount: ACTIVE_DAY_COUNT,
    baseAllocation: 150_000,
    startDate: isoDay(0),
    endDate: isoDay(ACTIVE_DAY_COUNT - 1),
  },
  today: {
    dayLabel: "Hari ke-3 dari 7",
    date: isoDay(2),
    baseAllocation: 150_000,
    carryAdjustment: 10_000,
    allocation: 160_000,
    spent: 40_000,
    safeToSpend: 120_000,
    tomorrowAllocation: 270_000,
    remainingBudget: 1_070_000,
    deficit: 0,
  },
  reserves: [
    { name: "Internet", timing: "jatuh tempo 20 Jan", amount: 150_000 },
    { name: "Kos", timing: "jatuh tempo 1 Feb", amount: 100_000 },
    { name: "Dana Darurat", timing: "target 20 Mar 2027", amount: 100_000 },
  ] satisfies LandingReserve[],
  timeline: [
    { label: "Hari 1", date: isoDay(0), baseAllocation: 150_000, carryAdjustment: 0, allocation: 150_000, spent: 90_000, remainingAfterDay: 1_310_000, isToday: false },
    { label: "Hari 2", date: isoDay(1), baseAllocation: 150_000, carryAdjustment: 60_000, allocation: 210_000, spent: 200_000, remainingAfterDay: 1_110_000, isToday: false },
    { label: "Hari 3", date: isoDay(2), baseAllocation: 150_000, carryAdjustment: 10_000, allocation: 160_000, spent: 40_000, remainingAfterDay: 1_070_000, isToday: true },
    { label: "Hari 4", date: isoDay(3), baseAllocation: 150_000, carryAdjustment: 120_000, allocation: 270_000, spent: 0, remainingAfterDay: 1_070_000, isToday: false },
    { label: "Hari 5", date: isoDay(4), baseAllocation: 150_000, carryAdjustment: 270_000, allocation: 420_000, spent: 0, remainingAfterDay: 1_070_000, isToday: false },
    { label: "Hari 6", date: isoDay(5), baseAllocation: 150_000, carryAdjustment: 420_000, allocation: 570_000, spent: 0, remainingAfterDay: 1_070_000, isToday: false },
    { label: "Hari 7", date: isoDay(6), baseAllocation: 150_000, carryAdjustment: 570_000, allocation: 720_000, spent: 0, remainingAfterDay: 1_070_000, isToday: false },
  ] satisfies LandingTimelineDay[],
  previewPresets: [
    { amount: 20_000, safeTodayAfter: 100_000, tomorrowAllocationAfter: 250_000, deficit: 0, remainingBudgetAfter: 1_050_000 },
    { amount: 50_000, safeTodayAfter: 70_000, tomorrowAllocationAfter: 220_000, deficit: 0, remainingBudgetAfter: 1_020_000 },
    { amount: 100_000, safeTodayAfter: 20_000, tomorrowAllocationAfter: 170_000, deficit: 0, remainingBudgetAfter: 970_000 },
    { amount: 200_000, safeTodayAfter: 0, tomorrowAllocationAfter: 70_000, deficit: 80_000, remainingBudgetAfter: 870_000 },
  ] satisfies LandingSpendPreset[],
  modes: [
    {
      id: "CARRY_FORWARD",
      label: "Bawa sisa",
      safeToday: 120_000,
      tomorrowAllocation: 270_000,
      description: "Sisa yang tidak terpakai dibawa ke hari aktif berikutnya.",
    },
    {
      id: "REBALANCE",
      label: "Bagi ulang",
      safeToday: 112_000,
      tomorrowAllocation: 180_000,
      description: "Sisa anggaran dibagi ulang ke semua hari aktif yang tersisa.",
    },
  ] satisfies LandingModeSnapshot[],
} as const;

/** Angka contoh untuk strip hari di landing; hanya empat hari pertama yang ditampilkan. */
export const landingTimelinePreview = landingScenario.timeline.slice(0, 4);

export function formatRupiah(amount: number): string {
  return `Rp ${Math.abs(amount).toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
}
