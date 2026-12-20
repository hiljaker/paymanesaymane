package engine

import "github.com/hiljaker/paymanesaymane/api/internal/domain/value"

func runRebalance(input calcInput) *BudgetState {
	allDates := input.budget.Period().AllDates()
	remainingEligibleDays := input.budget.ActiveDays().CountEligibleDays(input.budget.Period())

	timeline := make([]AllocationDay, 0, len(allDates))
	remainingAllocatable := input.allocatablePool
	cumulativeSpent := value.Money(0)
	day := dayValues{}

	for _, date := range allDates {
		isEligible := input.budget.ActiveDays().IsEligible(date)
		spent := input.expensesByDate[date]

		allocation := value.Money(0)
		if isEligible {
			if remainingAllocatable.IsPositive() && remainingEligibleDays > 0 {
				quotient := remainingAllocatable.Int64() / int64(remainingEligibleDays)
				remainder := remainingAllocatable.Int64() % int64(remainingEligibleDays)
				allocation = value.Money(quotient)
				if remainder > 0 {
					allocation = allocation.Add(1)
				}
			}
			remainingEligibleDays--
		}

		cumulativeSpent = cumulativeSpent.Add(spent)
		timeline = append(timeline, AllocationDay{
			Date:              date,
			IsEligible:        isEligible,
			BaseAllocation:    allocation,
			CarryAdjustment:   0,
			Allocation:        allocation,
			Spent:             spent,
			RemainingAfterDay: input.budget.Amount().Sub(cumulativeSpent),
		})
		remainingAllocatable = remainingAllocatable.Sub(spent)

		if date.IsEqual(input.referenceDate) {
			day.todayAllocation = allocation
			day.todaySpent = spent
			day.safeToSpendToday = nonNegativeDifference(allocation, spent)
			day.deficit = nonNegativeDifference(spent, allocation)
		}
	}

	return finalizeState(input, timeline, day)
}
