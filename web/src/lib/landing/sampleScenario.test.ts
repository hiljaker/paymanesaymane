import { describe, expect, it } from "vitest";

import { landingScenario } from "./sampleScenario";

const spentByDay = [90_000, 200_000, 40_000, 0, 0, 0, 0];

function ceilDiv(numerator: number, denominator: number): number {
  return Math.floor((numerator + denominator - 1) / denominator);
}

describe("landingScenario", () => {
  it("memenuhi invariant pool dan cadangan", () => {
    const budget = landingScenario.budget;
    expect(budget.disposablePool).toBe(budget.totalBudget - budget.reservedAmount);

    const reserveTotal = landingScenario.reserves.reduce((sum, item) => sum + item.amount, 0);
    expect(reserveTotal).toBe(budget.reservedAmount);

    const baseTotal = landingScenario.timeline.reduce((sum, day) => sum + day.baseAllocation, 0);
    expect(baseTotal).toBe(budget.disposablePool);
    expect(new Set(landingScenario.timeline.map((day) => day.baseAllocation)).size).toBe(1);
    expect(landingScenario.timeline).toHaveLength(budget.activeDayCount);
  });

  it("menghasilkan timeline Bawa sisa yang konsisten dengan rumus engine", () => {
    const budget = landingScenario.budget;
    let carryBalance = 0;
    let cumulativeSpent = 0;

    landingScenario.timeline.forEach((day, index) => {
      const spent = spentByDay[index];
      const carryAdjustment = carryBalance;
      const allocation = day.baseAllocation + carryAdjustment;
      carryBalance = allocation - spent;
      cumulativeSpent += spent;
      const remainingAfterDay = budget.totalBudget - cumulativeSpent;

      expect(day.carryAdjustment, `carry hari ${index + 1}`).toBe(carryAdjustment);
      expect(day.allocation, `alokasi hari ${index + 1}`).toBe(allocation);
      expect(day.spent, `spent hari ${index + 1}`).toBe(spent);
      expect(day.remainingAfterDay, `sisa hari ${index + 1}`).toBe(remainingAfterDay);
      expect(day.isToday).toBe(index === 2);
    });

    const today = landingScenario.timeline[2];
    expect(landingScenario.today.allocation).toBe(today.allocation);
    expect(landingScenario.today.carryAdjustment).toBe(today.carryAdjustment);
    expect(landingScenario.today.safeToSpend).toBe(Math.max(0, today.allocation - today.spent));
    expect(landingScenario.today.tomorrowAllocation).toBe(landingScenario.timeline[3].allocation);
    expect(landingScenario.today.remainingBudget).toBe(today.remainingAfterDay);
    expect(landingScenario.today.deficit).toBe(Math.max(0, -(today.allocation - today.spent)));
    expect(landingScenario.today.dayLabel).toBe("Hari ke-3 dari 7");
  });

  it("menghasilkan snapshot Bagi ulang dari fakta yang sama", () => {
    const budget = landingScenario.budget;
    let remainingAllocatable = budget.disposablePool;
    const rebalanceAllocations: number[] = [];

    for (let index = 0; index < 4; index += 1) {
      const remainingEligible = budget.activeDayCount - index;
      const allocation = remainingAllocatable > 0 ? ceilDiv(remainingAllocatable, remainingEligible) : 0;
      rebalanceAllocations.push(allocation);
      remainingAllocatable -= spentByDay[index];
    }

    expect(rebalanceAllocations).toEqual([150_000, 160_000, 152_000, 180_000]);

    const rebalance = landingScenario.modes.find((mode) => mode.id === "REBALANCE");
    const carryForward = landingScenario.modes.find((mode) => mode.id === "CARRY_FORWARD");
    expect(rebalance?.safeToday).toBe(Math.max(0, rebalanceAllocations[2] - spentByDay[2]));
    expect(rebalance?.tomorrowAllocation).toBe(rebalanceAllocations[3]);
    expect(carryForward?.safeToday).toBe(landingScenario.today.safeToSpend);
    expect(carryForward?.tomorrowAllocation).toBe(landingScenario.today.tomorrowAllocation);
  });

  it("menghasilkan preset Boleh Belanja yang konsisten", () => {
    const budget = landingScenario.budget;
    const today = landingScenario.today;
    const priorSpent = spentByDay[0] + spentByDay[1];
    const amounts = landingScenario.previewPresets.map((preset) => preset.amount);
    expect(amounts).toEqual([...amounts].sort((a, b) => a - b));
    expect(new Set(amounts).size).toBe(amounts.length);

    landingScenario.previewPresets.forEach((preset) => {
      const spentToday = today.spent + preset.amount;
      const carryAfterToday = today.allocation - spentToday;
      const safeTodayAfter = Math.max(0, today.allocation - spentToday);
      const tomorrowAllocationAfter = today.baseAllocation + carryAfterToday;
      const deficit = Math.max(0, spentToday - today.allocation);
      const remainingBudgetAfter = budget.totalBudget - (priorSpent + spentToday);

      expect(preset.safeTodayAfter, `safe ${preset.amount}`).toBe(safeTodayAfter);
      expect(preset.tomorrowAllocationAfter, `besok ${preset.amount}`).toBe(tomorrowAllocationAfter);
      expect(preset.deficit, `defisit ${preset.amount}`).toBe(deficit);
      expect(preset.remainingBudgetAfter, `sisa ${preset.amount}`).toBe(remainingBudgetAfter);
      expect(preset.safeTodayAfter).toBeGreaterThanOrEqual(0);
    });
  });
});
