package engine

import (
	"testing"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func TestNewExpenseImpact(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 90_000, "2026-12-23", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
	ref := mustDate(t, "2026-12-21")
	expenses := []expense.Expense{mustExpense(t, b.ID(), 30_000, "2026-12-21", value.CategoryFood)}

	before, err := CalculateBudgetState(Facts{Budget: b, Expenses: []expense.Expense{}, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("before state: %v", err)
	}
	after, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("after state: %v", err)
	}

	impact := NewExpenseImpact(before, after, ref)
	if impact == nil {
		t.Fatalf("impact is nil")
	}
	if !impact.ReferenceDate.IsEqual(ref) {
		t.Fatalf("ReferenceDate = %s, want %s", impact.ReferenceDate, ref)
	}
	wantBefore := StateSnapshot{
		SafeToSpendToday: 30_000,
		TodayAllocation:  30_000,
		TodaySpent:       0,
		RemainingBudget:  90_000,
		Deficit:          0,
	}
	if impact.Before != wantBefore {
		t.Fatalf("Before = %+v, want %+v", impact.Before, wantBefore)
	}
	wantAfter := StateSnapshot{
		SafeToSpendToday: 0,
		TodayAllocation:  30_000,
		TodaySpent:       30_000,
		RemainingBudget:  60_000,
		Deficit:          0,
	}
	if impact.After != wantAfter {
		t.Fatalf("After = %+v, want %+v", impact.After, wantAfter)
	}
	if impact.NextActiveDay == nil {
		t.Fatalf("NextActiveDay is nil")
	}
	if !impact.NextActiveDay.Date.IsEqual(mustDate(t, "2026-12-22")) {
		t.Fatalf("NextActiveDay.Date = %s, want 2026-12-22", impact.NextActiveDay.Date)
	}
	if impact.NextActiveDay.AllocationBefore != 60_000 || impact.NextActiveDay.AllocationAfter != 30_000 {
		t.Fatalf("NextActiveDay = %+v, want before=60000 after=30000", impact.NextActiveDay)
	}
}

func TestNewExpenseImpactNoNextActiveDay(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 50_000, "2026-12-21", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
	ref := mustDate(t, "2026-12-21")
	before, err := CalculateBudgetState(Facts{Budget: b, Expenses: []expense.Expense{}, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("before state: %v", err)
	}
	after, err := CalculateBudgetState(Facts{
		Budget:        b,
		Expenses:      []expense.Expense{mustExpense(t, b.ID(), 10_000, "2026-12-21", value.CategoryFood)},
		ReferenceDate: ref,
	})
	if err != nil {
		t.Fatalf("after state: %v", err)
	}

	impact := NewExpenseImpact(before, after, ref)
	if impact == nil {
		t.Fatalf("impact is nil")
	}
	if impact.NextActiveDay != nil {
		t.Fatalf("NextActiveDay = %+v, want nil", impact.NextActiveDay)
	}
}

func TestNewExpenseImpactSkipsInactiveDays(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 60_000, "2026-12-28", value.ActiveDaysWeekdays, value.AllocationModeCarryForward)
	ref := mustDate(t, "2026-12-25")
	before, err := CalculateBudgetState(Facts{Budget: b, Expenses: []expense.Expense{}, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("before state: %v", err)
	}
	after, err := CalculateBudgetState(Facts{
		Budget:        b,
		Expenses:      []expense.Expense{mustExpense(t, b.ID(), 5_000, "2026-12-25", value.CategoryFood)},
		ReferenceDate: ref,
	})
	if err != nil {
		t.Fatalf("after state: %v", err)
	}

	impact := NewExpenseImpact(before, after, ref)
	if impact == nil || impact.NextActiveDay == nil {
		t.Fatalf("impact/NextActiveDay is nil: %+v", impact)
	}
	if !impact.NextActiveDay.Date.IsEqual(mustDate(t, "2026-12-28")) {
		t.Fatalf("NextActiveDay.Date = %s, want 2026-12-28", impact.NextActiveDay.Date)
	}
	if impact.NextActiveDay.AllocationBefore != 60_000 || impact.NextActiveDay.AllocationAfter != 55_000 {
		t.Fatalf("NextActiveDay = %+v, want before=60000 after=55000", impact.NextActiveDay)
	}
	if impact.Before.SafeToSpendToday != 50_000 || impact.After.SafeToSpendToday != 45_000 {
		t.Fatalf("snapshots mismatch: before=%+v after=%+v", impact.Before, impact.After)
	}
}

func TestNewExpenseImpactNilStates(t *testing.T) {
	t.Parallel()

	ref := mustDate(t, "2026-12-21")
	if got := NewExpenseImpact(nil, &BudgetState{}, ref); got != nil {
		t.Fatalf("NewExpenseImpact(nil, state) = %+v, want nil", got)
	}
	if got := NewExpenseImpact(&BudgetState{}, nil, ref); got != nil {
		t.Fatalf("NewExpenseImpact(state, nil) = %+v, want nil", got)
	}
}
