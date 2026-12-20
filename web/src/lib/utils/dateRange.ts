import { parseISODate, toISODate } from "./format";

export interface DateRange {
  start: string;
  end: string;
}

const ISO_DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

export function isISODate(value: string): boolean {
  if (!ISO_DATE_PATTERN.test(value)) {
    return false;
  }
  const date = parseISODate(value);
  return !Number.isNaN(date.getTime()) && toISODate(date) === value;
}

export function isDateRangeEmpty(range: DateRange): boolean {
  return range.start === "" && range.end === "";
}

export function isCompleteDateRange(range: DateRange): boolean {
  return isISODate(range.start) && isISODate(range.end) && range.start <= range.end;
}

export function clampDateToBounds(value: string, min?: string, max?: string): string {
  let clamped = value;
  if (min && clamped < min) {
    clamped = min;
  }
  if (max && clamped > max) {
    clamped = max;
  }
  return clamped;
}

export function normalizeDateRange(
  start: string,
  end: string,
  min?: string,
  max?: string,
): DateRange | null {
  if (!isISODate(start) || !isISODate(end)) {
    return null;
  }
  if (min && max && min > max) {
    return null;
  }
  const sorted = start <= end ? [start, end] : [end, start];
  const normalizedStart = clampDateToBounds(sorted[0], min, max);
  const normalizedEnd = clampDateToBounds(sorted[1], min, max);
  if (normalizedStart > normalizedEnd) {
    return null;
  }
  return { start: normalizedStart, end: normalizedEnd };
}

export function inclusiveDayCount(start: string, end: string): number | null {
  if (!isISODate(start) || !isISODate(end) || start > end) {
    return null;
  }
  const startDate = parseISODate(start);
  const endDate = parseISODate(end);
  const startUtc = Date.UTC(startDate.getFullYear(), startDate.getMonth(), startDate.getDate());
  const endUtc = Date.UTC(endDate.getFullYear(), endDate.getMonth(), endDate.getDate());
  return Math.round((endUtc - startUtc) / 86_400_000) + 1;
}

export function monthStart(value: string): string {
  const date = parseISODate(value);
  return toISODate(new Date(date.getFullYear(), date.getMonth(), 1));
}

export function monthEnd(value: string): string {
  const date = parseISODate(value);
  return toISODate(new Date(date.getFullYear(), date.getMonth() + 1, 0));
}

export function addMonthsToMonthStart(value: string, months: number): string {
  const date = parseISODate(value);
  return toISODate(new Date(date.getFullYear(), date.getMonth() + months, 1));
}

export function addMonthsClamped(value: string, months: number): string {
  const date = parseISODate(value);
  const targetYear = date.getFullYear();
  const targetMonth = date.getMonth() + months;
  const daysInTargetMonth = new Date(targetYear, targetMonth + 1, 0).getDate();
  return toISODate(new Date(targetYear, targetMonth, Math.min(date.getDate(), daysInTargetMonth)));
}

export function startOfWeekMonday(value: string): string {
  const date = parseISODate(value);
  const daysSinceMonday = (date.getDay() + 6) % 7;
  date.setDate(date.getDate() - daysSinceMonday);
  return toISODate(date);
}

export function formatMonthLabel(month: string): string {
  return new Intl.DateTimeFormat("id-ID", { month: "long", year: "numeric" }).format(parseISODate(month));
}

export function monthCalendarWeeks(month: string): Array<Array<string | null>> {
  const first = parseISODate(monthStart(month));
  const year = first.getFullYear();
  const monthIndex = first.getMonth();
  const firstWeekday = (first.getDay() + 6) % 7;
  const daysInMonth = new Date(year, monthIndex + 1, 0).getDate();
  const cells: Array<string | null> = Array.from({ length: firstWeekday }, () => null);
  for (let day = 1; day <= daysInMonth; day += 1) {
    cells.push(toISODate(new Date(year, monthIndex, day)));
  }
  while (cells.length % 7 !== 0) {
    cells.push(null);
  }
  const weeks: Array<Array<string | null>> = [];
  for (let index = 0; index < cells.length; index += 7) {
    weeks.push(cells.slice(index, index + 7));
  }
  return weeks;
}
