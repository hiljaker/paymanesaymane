const idrFormatter = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

const numberFormatter = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 0 });

export function formatIDR(amount: number): string {
  return idrFormatter.format(amount).replace(/\u00a0/g, " ");
}

export function formatNumber(amount: number): string {
  return numberFormatter.format(amount);
}

export function parseISODate(value: string): Date {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day);
}

export function toISODate(date: Date): string {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function todayLocalDate(): string {
  return toISODate(new Date());
}

export function formatShortDate(value: string): string {
  return new Intl.DateTimeFormat("id-ID", { weekday: "short", day: "numeric", month: "short" }).format(
    parseISODate(value),
  );
}

export function formatLongDate(value: string): string {
  return new Intl.DateTimeFormat("id-ID", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(parseISODate(value));
}

export function formatCompactDate(value: string): string {
  return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(
    parseISODate(value),
  );
}

export function addDays(value: string, days: number): string {
  const date = parseISODate(value);
  date.setDate(date.getDate() + days);
  return toISODate(date);
}

export const CATEGORY_LABELS: Record<string, string> = {
  Food: "Makan",
  Transport: "Transport",
  Shopping: "Belanja",
  Entertainment: "Hiburan",
  Bills: "Tagihan",
  Health: "Kesehatan",
  Education: "Pendidikan",
  Other: "Lainnya",
};

export const EXPENSE_CATEGORIES = [
  "Food",
  "Transport",
  "Shopping",
  "Entertainment",
  "Bills",
  "Health",
  "Education",
  "Other",
] as const;

export const DAY_LABELS: Record<number, string> = {
  1: "Senin",
  2: "Selasa",
  3: "Rabu",
  4: "Kamis",
  5: "Jumat",
  6: "Sabtu",
  7: "Minggu",
};

export const ACTIVE_DAYS_LABELS: Record<string, string> = {
  EVERY_DAY: "Setiap hari",
  WEEKDAYS: "Senin–Jumat",
  WEEKENDS: "Sabtu–Minggu",
  CUSTOM: "Hari pilihan",
};

export const ALLOCATION_MODE_LABELS: Record<string, string> = {
  CARRY_FORWARD: "Bawa sisa (Carry Forward)",
  REBALANCE: "Bagi ulang (Rebalance)",
};

export const STATUS_LABELS: Record<string, string> = {
  NOT_STARTED: "Belum Mulai",
  ACTIVE: "Aman Berbelanja",
  ATTENTION: "Perhatian: Defisit",
  COMPLETED: "Periode Ditutup",
};

export const BADGE_LABELS: Record<string, string> = {
  first_closure: "Langkah Pertama",
  rhythm_week: "Minggu Rapi",
  streak_3: "3 Minggu Beruntun",
  streak_8: "8 Minggu Beruntun",
  closed_50: "50 Hari Ditinjau",
};

export function badgeLabel(code: string): string {
  return BADGE_LABELS[code] ?? code;
}

export function categoryLabel(category: string): string {
  return CATEGORY_LABELS[category] ?? category;
}

export function downloadBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(url);
}

export const FREQUENCY_LABELS: Record<string, string> = {
  FIXED: "Sekali",
  WEEKLY: "Mingguan",
  MONTHLY: "Bulanan",
  YEARLY: "Tahunan",
};

export const OCCURRENCE_STATUS_LABELS: Record<string, string> = {
  PLANNED: "Mendatang",
  PAID: "Terbayar",
  SKIPPED: "Dilewati",
  OVERDUE: "Terlambat",
};

export const DIRECTION_LABELS: Record<string, string> = {
  expense: "Tagihan",
  income: "Pemasukan",
};

export const GOAL_STATUS_LABELS: Record<string, string> = {
  ACTIVE: "Aktif",
  ARCHIVED: "Diarsipkan",
};

export const PACE_LABELS: Record<string, string> = {
  ON_TRACK: "Sesuai Laju",
  AT_RISK: "Laju Waspada",
  OVER: "Melebihi Jatah",
};

export function scheduleSummary(frequency: string, interval: number): string {
  const label = FREQUENCY_LABELS[frequency] ?? frequency;
  if (frequency === "FIXED" || interval <= 1) {
    return label;
  }
  return `${label} tiap ${interval}`;
}

export function formatPercentFromBps(bps: number): string {
  const safe = Math.max(0, Math.min(10_000, bps));
  return `${(safe / 100).toLocaleString("id-ID", { maximumFractionDigits: 1 })}%`;
}

export function todayPlusDays(days: number): string {
  return addDays(todayLocalDate(), days);
}

export function monthRange(isoDate: string): { start: string; end: string; days: string[] } {
  const date = parseISODate(isoDate);
  const year = date.getFullYear();
  const month = date.getMonth();
  const total = new Date(year, month + 1, 0).getDate();
  const days = Array.from({ length: total }, (_, index) => toISODate(new Date(year, month, index + 1)));
  return { start: days[0], end: days[days.length - 1], days };
}

export function suggestedMonthlyContribution(remaining: number, targetDate: string, referenceDate: string): number {
  if (remaining <= 0) {
    return 0;
  }
  const target = parseISODate(targetDate);
  const reference = parseISODate(referenceDate);
  const months =
    (target.getFullYear() - reference.getFullYear()) * 12 + (target.getMonth() - reference.getMonth());
  const divisor = Math.max(1, months);
  return Math.ceil(remaining / divisor);
}
