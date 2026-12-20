package engine

import "github.com/hiljaker/paymanesaymane/api/internal/domain/value"

func runCarryForward(input calcInput) *BudgetState {
	allDates := input.budget.Period().AllDates()
	eligibleCount := input.budget.ActiveDays().CountEligibleDays(input.budget.Period())

	pool := input.allocatablePool.Int64()
	baseQuotient := pool / int64(eligibleCount)
	baseRemainder := pool % int64(eligibleCount)

	timeline := make([]AllocationDay, 0, len(allDates))
	carryBalance := value.Money(0)
	cumulativeSpent := value.Money(0)
	eligibleIndex := int64(0)
	day := dayValues{}

	for _, date := range allDates {
		isEligible := input.budget.ActiveDays().IsEligible(date)
		spent := input.expensesByDate[date]
		cumulativeSpent = cumulativeSpent.Add(spent)

		var baseAllocation, carryAdjustment, allocation value.Money
		if isEligible {
			baseAllocation = value.Money(baseQuotient)
			if eligibleIndex < baseRemainder {
				baseAllocation = baseAllocation.Add(1)
			}
			eligibleIndex++

			carryAdjustment = carryBalance
			allocation = baseAllocation.Add(carryAdjustment)
			carryBalance = allocation.Sub(spent)
		} else {
			carryBalance = carryBalance.Sub(spent)
		}

		timeline = append(timeline, AllocationDay{
			Date:              date,
			IsEligible:        isEligible,
			BaseAllocation:    baseAllocation,
			CarryAdjustment:   carryAdjustment,
			Allocation:        allocation,
			Spent:             spent,
			RemainingAfterDay: input.budget.Amount().Sub(cumulativeSpent),
		})

		if date.IsEqual(input.referenceDate) {
			day.todayAllocation = allocation
			day.todaySpent = spent
			day.safeToSpendToday = nonNegativeDifference(allocation, spent)
			day.deficit = nonNegativeDifference(0, carryBalance)
		}
	}

	return finalizeState(input, timeline, day)
}
