import { describe, expect, it } from "vitest";

import {
  addMonthsClamped,
  addMonthsToMonthStart,
  clampDateToBounds,
  inclusiveDayCount,
  monthEnd,
  isISODate,
  monthCalendarWeeks,
  monthStart,
  normalizeDateRange,
  startOfWeekMonday,
} from "./dateRange";

describe("dateRange utilities", () => {
  it("validates real ISO calendar dates", () => {
    expect(isISODate("2024-02-29")).toBe(true);
    expect(isISODate("2026-02-29")).toBe(false);
    expect(isISODate("2026-02-31")).toBe(false);
    expect(isISODate("20-12-2026")).toBe(false);
    expect(isISODate("")).toBe(false);
  });

  it("normalizes and swaps reversed ranges", () => {
    expect(normalizeDateRange("2026-12-20", "2026-12-01")).toEqual({
      start: "2026-12-01",
      end: "2026-12-20",
    });
    expect(normalizeDateRange("2026-12-01", "2026-12-20", "2026-12-05", "2026-12-15")).toEqual({
      start: "2026-12-05",
      end: "2026-12-15",
    });
  });

  it("clamps ranges to min/max and rejects invalid input", () => {
    expect(normalizeDateRange("2026-11-01", "2026-11-30", "2026-12-01", "2026-12-31")).toEqual({
      start: "2026-12-01",
      end: "2026-12-01",
    });
    expect(normalizeDateRange("2026-12-01", "2026-12-10", "2026-12-20", "2026-12-31")).toEqual({
      start: "2026-12-20",
      end: "2026-12-20",
    });
    expect(normalizeDateRange("not-a-date", "2026-12-20")).toBeNull();
    expect(normalizeDateRange("2026-12-01", "2026-12-20", "2026-12-31", "2026-12-01")).toBeNull();
    expect(clampDateToBounds("2026-12-10", "2026-12-01", "2026-12-31")).toBe("2026-12-10");
  });

  it("builds a Monday-first month grid", () => {
    const weeks = monthCalendarWeeks("2026-12-10");
    expect(weeks.length).toBe(5);
    expect(weeks[0]?.[0]).toBeNull();
    expect(weeks[0]?.[1]).toBe("2026-12-01");
    expect(weeks[0]?.[6]).toBe("2026-12-06");
    expect(weeks[4]?.[2]).toBe("2026-12-30");
    expect(weeks[4]?.[3]).toBe("2026-12-31");
    expect(weeks.every((week) => week.length === 7)).toBe(true);
  });

  it("handles month boundaries without overflowing dates", () => {
    expect(addMonthsClamped("2024-01-31", 1)).toBe("2024-02-29");
    expect(addMonthsClamped("2026-01-31", 1)).toBe("2026-02-28");
    expect(addMonthsClamped("2026-03-31", -1)).toBe("2026-02-28");
    expect(addMonthsToMonthStart("2026-12-20", 1)).toBe("2027-01-01");
    expect(monthStart("2026-12-20")).toBe("2026-12-01");
    expect(monthEnd("2026-12-20")).toBe("2026-12-31");
    expect(inclusiveDayCount("2026-02-28", "2026-03-01")).toBe(2);
    expect(inclusiveDayCount("2024-02-28", "2024-03-01")).toBe(3);
    expect(inclusiveDayCount("2026-12-31", "2026-12-31")).toBe(1);
    expect(inclusiveDayCount("2026-12-01", "2027-12-01")).toBe(366);
    expect(inclusiveDayCount("2026-12-20", "2026-12-01")).toBeNull();
    expect(startOfWeekMonday("2026-12-20")).toBe("2026-12-14");
  });
});
