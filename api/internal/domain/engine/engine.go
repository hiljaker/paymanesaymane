package engine

import (
	"fmt"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

// CalculateBudgetState adalah entrypoint kanonik Budget Engine. Fungsi ini murni:
// tidak membaca jam dinding, tidak melakukan I/O, tidak memutasi input, dan
// memvalidasi invariant sendiri sebelum menghitung.
func CalculateBudgetState(facts Facts) (*BudgetState, error) {
	b := facts.Budget
	if b == nil {
		return nil, domain.ErrNilBudget
	}
	if b.Amount() <= 0 || b.Amount() > value.MaxMoney {
		return nil, fmt.Errorf("jumlah anggaran %d: %w", b.Amount(), domain.ErrInvalidBudgetAmount)
	}
	period, err := value.NewBudgetPeriod(b.Period().StartDate(), b.Period().EndDate())
	if err != nil {
		return nil, fmt.Errorf("periode anggaran: %w", err)
	}
	if err := b.ActiveDays().Validate(); err != nil {
		return nil, fmt.Errorf("hari aktif: %w", err)
	}
	if b.ActiveDays().CountEligibleDays(period) == 0 {
		return nil, domain.ErrNoEligibleDays
	}
	if !b.AllocationMode().IsValid() {
		return nil, fmt.Errorf("mode alokasi %q: %w", b.AllocationMode(), domain.ErrInvalidAllocationMode)
	}
	if facts.Reserved.IsNegative() {
		return nil, fmt.Errorf("reservasi %d: %w", facts.Reserved, domain.ErrInvalidReservedAmount)
	}
	if facts.ReferenceDate.IsZero() {
		return nil, domain.ErrInvalidReferenceDate
	}

	expensesByDate := make(map[value.LocalDate]value.Money)
	totalSpent := value.Money(0)
	for _, item := range facts.Expenses {
		if item.Amount() <= 0 || item.Amount() > value.MaxMoney {
			return nil, fmt.Errorf("jumlah pengeluaran %d: %w", item.Amount(), domain.ErrInvalidExpenseAmount)
		}
		if item.OccurredOn().IsZero() {
			return nil, domain.ErrInvalidLocalDate
		}
		if !period.Contains(item.OccurredOn()) {
			return nil, fmt.Errorf(
				"pengeluaran %s di luar periode %s..%s: %w",
				item.OccurredOn(),
				period.StartDate(),
				period.EndDate(),
				domain.ErrExpenseOutsidePeriod,
			)
		}
		if !item.Category().IsValid() {
			return nil, fmt.Errorf("kategori %q: %w", item.Category(), domain.ErrInvalidExpenseCategory)
		}
		expensesByDate[item.OccurredOn()] = expensesByDate[item.OccurredOn()].Add(item.Amount())
		totalSpent = totalSpent.Add(item.Amount())
	}

	disposablePool := b.Amount().Sub(facts.Reserved)
	allocatablePool := disposablePool
	if allocatablePool.IsNegative() {
		allocatablePool = 0
	}

	input := calcInput{
		budget:          b,
		expensesByDate:  expensesByDate,
		totalSpent:      totalSpent,
		reserved:        facts.Reserved,
		disposablePool:  disposablePool,
		allocatablePool: allocatablePool,
		referenceDate:   facts.ReferenceDate,
	}

	switch b.AllocationMode() {
	case value.AllocationModeRebalance:
		return runRebalance(input), nil
	default:
		return runCarryForward(input), nil
	}
}

func finalizeState(input calcInput, timeline []AllocationDay, day dayValues) *BudgetState {
	totalBudget := input.budget.Amount()
	remainingBudget := totalBudget.Sub(input.totalSpent)
	state := &BudgetState{
		TotalBudget:     totalBudget,
		ReservedAmount:  input.reserved,
		DisposablePool:  input.disposablePool,
		AllocatablePool: input.allocatablePool,
		TotalSpent:      input.totalSpent,
		RemainingBudget: remainingBudget,
		ReferenceDate:   input.referenceDate,
		Timeline:        timeline,
	}

	period := input.budget.Period()
	beforeStart := input.referenceDate.Before(period.StartDate())
	afterEnd := input.referenceDate.After(period.EndDate())
	switch {
	case input.budget.IsClosed():
		state.Status = budget.StatusCompleted
	case beforeStart:
		state.Status = budget.StatusNotStarted
	case afterEnd:
		state.Status = budget.StatusCompleted
	case day.deficit.IsPositive() || remainingBudget.IsNegative() || input.disposablePool.IsNegative():
		state.Status = budget.StatusAttention
		applyDayValues(state, day)
	default:
		state.Status = budget.StatusActive
		applyDayValues(state, day)
	}

	return state
}

func applyDayValues(state *BudgetState, day dayValues) {
	state.TodayAllocation = day.todayAllocation
	state.TodaySpent = day.todaySpent
	state.SafeToSpendToday = day.safeToSpendToday
	state.Deficit = day.deficit
}

func nonNegativeDifference(left, right value.Money) value.Money {
	if diff := left.Sub(right); diff.IsPositive() {
		return diff
	}
	return 0
}
