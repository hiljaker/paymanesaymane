package engine

import "github.com/hiljaker/paymanesaymane/api/internal/domain/value"

// StateSnapshot adalah potongan BudgetState yang dibandingkan sebelum/sesudah mutasi.
type StateSnapshot struct {
	SafeToSpendToday value.Money
	TodayAllocation  value.Money
	TodaySpent       value.Money
	RemainingBudget  value.Money
	Deficit          value.Money
}

// NextActiveDayImpact menjelaskan perubahan alokasi pada hari aktif berikutnya.
type NextActiveDayImpact struct {
	Date             value.LocalDate
	AllocationBefore value.Money
	AllocationAfter  value.Money
}

// ExpenseImpact adalah before/after snapshot untuk mutasi pada referenceDate.
type ExpenseImpact struct {
	ReferenceDate value.LocalDate
	Before        StateSnapshot
	After         StateSnapshot
	NextActiveDay *NextActiveDayImpact
}

// NewExpenseImpact membangun impact dari dua state yang sudah dihitung pada referenceDate.
// Mengembalikan nil bila salah satu state nil.
func NewExpenseImpact(before, after *BudgetState, referenceDate value.LocalDate) *ExpenseImpact {
	if before == nil || after == nil {
		return nil
	}

	impact := &ExpenseImpact{
		ReferenceDate: referenceDate,
		Before:        snapshotFromState(before),
		After:         snapshotFromState(after),
	}

	next := nextActiveDay(after.Timeline, referenceDate)
	if next == nil {
		return impact
	}
	impact.NextActiveDay = &NextActiveDayImpact{
		Date:             next.Date,
		AllocationBefore: allocationForDate(before.Timeline, next.Date),
		AllocationAfter:  next.Allocation,
	}
	return impact
}

func snapshotFromState(state *BudgetState) StateSnapshot {
	return StateSnapshot{
		SafeToSpendToday: state.SafeToSpendToday,
		TodayAllocation:  state.TodayAllocation,
		TodaySpent:       state.TodaySpent,
		RemainingBudget:  state.RemainingBudget,
		Deficit:          state.Deficit,
	}
}

func nextActiveDay(timeline []AllocationDay, referenceDate value.LocalDate) *AllocationDay {
	for i := range timeline {
		day := &timeline[i]
		if day.IsEligible && day.Date.After(referenceDate) {
			return day
		}
	}
	return nil
}

func allocationForDate(timeline []AllocationDay, date value.LocalDate) value.Money {
	for _, day := range timeline {
		if day.Date.IsEqual(date) {
			return day.Allocation
		}
	}
	return 0
}
