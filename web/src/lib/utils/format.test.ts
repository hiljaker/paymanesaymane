import { describe, expect, it } from "vitest";

import {
  addDays,
  categoryLabel,
  formatIDR,
  formatNumber,
  parseISODate,
  toISODate,
  todayLocalDate,
} from "./format";

describe("format utils", () => {
  it("formats IDR with Rupiah prefix and dot thousands", () => {
    const formatted = formatIDR(33_334);
    expect(formatted.startsWith("Rp")).toBe(true);
    expect(formatted).toContain("33.334");
    expect(formatIDR(0)).toContain("0");
  });

  it("formats plain numbers without fractional digits", () => {
    expect(formatNumber(1_000_000)).toBe("1.000.000");
  });

  it("converts ISO dates without UTC shift", () => {
    const parsed = parseISODate("2026-12-21");
    expect(parsed.getFullYear()).toBe(2026);
    expect(parsed.getMonth()).toBe(11);
    expect(parsed.getDate()).toBe(21);
    expect(toISODate(parsed)).toBe("2026-12-21");
  });

  it("adds days across month and year boundaries", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2024-02-28", 1)).toBe("2024-02-29");
  });

  it("returns today as YYYY-MM-DD", () => {
    expect(todayLocalDate()).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  });

  it("maps categories to Indonesian labels", () => {
    expect(categoryLabel("Food")).toBe("Makan");
    expect(categoryLabel("Unknown")).toBe("Unknown");
  });
});
