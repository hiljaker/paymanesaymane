package engine

import (
	"testing"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func TestPreviewPaceScenarios(t *testing.T) {
	t.Parallel()
	b := mustBudget(t, 100_000, "2026-12-23", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
	referenceDate := mustDate(t, "2026-12-21")
	budgetID := uuid.New()
	_ = budgetID

	stateFor := func(expenses []expense.Expense) *BudgetState {
		t.Helper()
		state, err := CalculateBudgetState(Facts{
			Budget:        b,
			Expenses:      expenses,
			ReferenceDate: referenceDate,
		})
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		return state
	}

	before := stateFor(nil)
	if pace := ClassifyPace(before, 10_000); pace != PaceOnTrack {
		t.Fatalf("pace 10.000 = %q, want ON_TRACK", pace)
	}
	if pace := ClassifyPace(before, 40_000); pace != PaceAtRisk {
		t.Fatalf("pace 40.000 = %q, want AT_RISK", pace)
	}
	if pace := ClassifyPace(before, 150_000); pace != PaceOver {
		t.Fatalf("pace 150.000 = %q, want OVER", pace)
	}

	expenseItem := mustExpense(t, b.ID(), 10_000, "2026-12-21", value.CategoryFood)
	after := stateFor([]expense.Expense{expenseItem})
	preview := NewPreview(before, after, referenceDate, 10_000)
	if preview == nil {
		t.Fatal("NewPreview nil")
	}
	if preview.Pace != PaceOnTrack || preview.Before.SafeToSpendToday != 33_334 || preview.After.SafeToSpendToday != 23_334 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	if preview.NextActiveDay == nil || preview.NextActiveDay.Date.String() != "2026-12-22" {
		t.Fatalf("next active day mismatch: %+v", preview.NextActiveDay)
	}

	// Sudah ada pengeluaran besar di hari pertama: pengeluaran tambahan kecil menjadi AT_RISK.
	spentBefore := stateFor([]expense.Expense{mustExpense(t, b.ID(), 60_000, "2026-12-21", value.CategoryFood)})
	if pace := ClassifyPace(spentBefore, 10_000); pace != PaceAtRisk {
		t.Fatalf("pace dengan spent 60.000 = %q, want AT_RISK", pace)
	}

	// Sebelum periode dimulai: elapsedEligible 0; hipotetis > 0 -> AT_RISK.
	earlyState, err := CalculateBudgetState(Facts{
		Budget:        b,
		ReferenceDate: mustDate(t, "2026-12-20"),
	})
	if err != nil {
		t.Fatalf("early state: %v", err)
	}
	if pace := ClassifyPace(earlyState, 1_000); pace != PaceAtRisk {
		t.Fatalf("pace sebelum periode dengan hipotetis = %q, want AT_RISK", pace)
	}

	if NewPreview(nil, after, referenceDate, 10_000) != nil {
		t.Fatal("NewPreview dengan before nil harus nil")
	}
	if NewPreview(before, after, referenceDate, 0) != nil {
		t.Fatal("NewPreview dengan nominal 0 harus nil")
	}
}
