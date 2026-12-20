package engine

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

var (
	propertyBaseDate = mustPropertyDate("2024-01-01")
	propertyTime     = time.Date(2024, time.January, 1, 9, 0, 0, 0, time.UTC)
	propertyModes    = []value.AllocationMode{value.AllocationModeCarryForward, value.AllocationModeRebalance}
	propertyCats     = []value.ExpenseCategory{
		value.CategoryFood,
		value.CategoryTransport,
		value.CategoryShopping,
		value.CategoryEntertainment,
		value.CategoryBills,
		value.CategoryHealth,
		value.CategoryEducation,
		value.CategoryOther,
	}
)

func mustPropertyDate(raw string) value.LocalDate {
	date, err := value.ParseLocalDate(raw)
	if err != nil {
		panic(err)
	}
	return date
}

func drawActiveDays(t *rapid.T, period value.BudgetPeriod) value.ActiveDays {
	for range 30 {
		kind := rapid.IntRange(0, 3).Draw(t, "activeDaysKind")
		var (
			activeDays value.ActiveDays
			err        error
		)
		switch kind {
		case 0:
			activeDays, err = value.NewActiveDays(value.ActiveDaysEveryDay, nil)
		case 1:
			activeDays, err = value.NewActiveDays(value.ActiveDaysWeekdays, nil)
		case 2:
			activeDays, err = value.NewActiveDays(value.ActiveDaysWeekends, nil)
		default:
			mask := rapid.IntRange(1, 127).Draw(t, "activeDaysMask")
			customDays := make([]int, 0, 7)
			for day := 1; day <= 7; day++ {
				if mask&(1<<(day-1)) != 0 {
					customDays = append(customDays, day)
				}
			}
			activeDays, err = value.NewActiveDays(value.ActiveDaysCustom, customDays)
		}
		if err == nil && activeDays.CountEligibleDays(period) > 0 {
			return activeDays
		}
	}
	everyDay, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
	if err != nil {
		t.Fatalf("fallback active days: %v", err)
	}
	return everyDay
}

func drawBudget(t *rapid.T, mode value.AllocationMode) *budget.Budget {
	startOffset := rapid.IntRange(0, 700).Draw(t, "budgetStartOffset")
	totalDays := rapid.IntRange(1, value.MaxPeriodDays).Draw(t, "budgetTotalDays")
	amount := value.Money(rapid.Int64Range(1, 5_000_000_000).Draw(t, "budgetAmount"))
	start := propertyBaseDate.AddDays(startOffset)
	end := start.AddDays(totalDays - 1)
	period, err := value.NewBudgetPeriod(start, end)
	if err != nil {
		t.Fatalf("NewBudgetPeriod: %v", err)
	}
	activeDays := drawActiveDays(t, period)
	b, err := budget.New(budget.NewInput{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		Name:           "Property Budget",
		Amount:         amount,
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: mode,
		CreatedAt:      propertyTime,
	})
	if err != nil {
		t.Fatalf("budget.New: %v", err)
	}
	if rapid.Bool().Draw(t, "budgetClosed") {
		if err := b.Close(propertyTime.Add(time.Hour)); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
	return &b
}

func drawExpenses(t *rapid.T, b *budget.Budget) []expense.Expense {
	count := rapid.IntRange(0, 10).Draw(t, "expenseCount")
	expenses := make([]expense.Expense, 0, count)
	for range count {
		amount := value.Money(rapid.Int64Range(1, 1_000_000_000).Draw(t, "expenseAmount"))
		dayOffset := rapid.IntRange(0, b.Period().Days()-1).Draw(t, "expenseDayOffset")
		category := rapid.SampledFrom(propertyCats).Draw(t, "expenseCategory")
		item, err := expense.New(expense.NewInput{
			ID:         uuid.New(),
			BudgetID:   b.ID(),
			Amount:     amount,
			OccurredOn: b.Period().StartDate().AddDays(dayOffset),
			Category:   category,
			CreatedAt:  propertyTime,
		})
		if err != nil {
			t.Fatalf("expense.New: %v", err)
		}
		expenses = append(expenses, item)
	}
	return expenses
}

func drawReserved(t *rapid.T, amount value.Money) value.Money {
	switch rapid.IntRange(0, 3).Draw(t, "reservedKind") {
	case 0:
		return 0
	case 1:
		return value.Money(rapid.Int64Range(1, int64(amount)).Draw(t, "reservedWithin"))
	case 2:
		return value.Money(rapid.Int64Range(int64(amount)+1, int64(amount)+5_000_000).Draw(t, "reservedAbove"))
	default:
		return amount
	}
}

func drawReferenceDate(t *rapid.T, b *budget.Budget) value.LocalDate {
	switch rapid.IntRange(0, 5).Draw(t, "referenceKind") {
	case 0:
		return b.Period().StartDate().AddDays(-rapid.IntRange(1, 5).Draw(t, "referenceBeforeDays"))
	case 1:
		return b.Period().EndDate().AddDays(rapid.IntRange(1, 5).Draw(t, "referenceAfterDays"))
	default:
		return b.Period().StartDate().AddDays(rapid.IntRange(0, b.Period().Days()-1).Draw(t, "referenceDuringOffset"))
	}
}

func drawFacts(t *rapid.T, mode value.AllocationMode) Facts {
	b := drawBudget(t, mode)
	return Facts{
		Budget:        b,
		Expenses:      drawExpenses(t, b),
		Reserved:      drawReserved(t, b.Amount()),
		ReferenceDate: drawReferenceDate(t, b),
	}
}

func checkCommonInvariants(t *rapid.T, facts Facts, state *BudgetState) {
	b := facts.Budget
	period := b.Period()

	if len(state.Timeline) != period.Days() {
		t.Fatalf("len(timeline) = %d, want %d", len(state.Timeline), period.Days())
	}
	if state.TotalBudget != b.Amount() {
		t.Fatalf("TotalBudget = %d, want %d", state.TotalBudget, b.Amount())
	}
	if !state.ReferenceDate.IsEqual(facts.ReferenceDate) {
		t.Fatalf("ReferenceDate mismatch")
	}
	if state.SafeToSpendToday.IsNegative() || state.SafeToSpendToday > value.MaxMoney {
		t.Fatalf("SafeToSpendToday out of range: %d", state.SafeToSpendToday)
	}
	if state.Deficit.IsNegative() {
		t.Fatalf("Deficit negative: %d", state.Deficit)
	}

	expectedDisposable := b.Amount().Sub(facts.Reserved)
	expectedAllocatable := expectedDisposable
	if expectedAllocatable.IsNegative() {
		expectedAllocatable = 0
	}
	if state.ReservedAmount != facts.Reserved || state.DisposablePool != expectedDisposable || state.AllocatablePool != expectedAllocatable {
		t.Fatalf("pool fields mismatch: state=%+v reserved=%d amount=%d", state, facts.Reserved, b.Amount())
	}

	spentByDate := make(map[value.LocalDate]value.Money)
	expectedSpent := value.Money(0)
	for _, item := range facts.Expenses {
		spentByDate[item.OccurredOn()] = spentByDate[item.OccurredOn()].Add(item.Amount())
		expectedSpent = expectedSpent.Add(item.Amount())
	}
	if state.TotalSpent != expectedSpent {
		t.Fatalf("TotalSpent = %d, want %d", state.TotalSpent, expectedSpent)
	}
	if state.RemainingBudget != b.Amount().Sub(expectedSpent) {
		t.Fatalf("RemainingBudget = %d, want %d", state.RemainingBudget, b.Amount().Sub(expectedSpent))
	}

	cumulativeSpent := value.Money(0)
	eligibleCount := 0
	var refDay *AllocationDay
	for i, day := range state.Timeline {
		expectedDate := period.StartDate().AddDays(i)
		if !day.Date.IsEqual(expectedDate) {
			t.Fatalf("timeline[%d].Date = %s, want %s", i, day.Date, expectedDate)
		}
		wantEligible := b.ActiveDays().IsEligible(expectedDate)
		if day.IsEligible != wantEligible {
			t.Fatalf("timeline[%d].IsEligible = %v, want %v", i, day.IsEligible, wantEligible)
		}
		if day.Spent != spentByDate[expectedDate] {
			t.Fatalf("timeline[%d].Spent = %d, want %d", i, day.Spent, spentByDate[expectedDate])
		}
		cumulativeSpent = cumulativeSpent.Add(day.Spent)
		if day.RemainingAfterDay != b.Amount().Sub(cumulativeSpent) {
			t.Fatalf("timeline[%d].RemainingAfterDay = %d, want %d", i, day.RemainingAfterDay, b.Amount().Sub(cumulativeSpent))
		}
		if day.IsEligible {
			eligibleCount++
		}
		if day.Date.IsEqual(facts.ReferenceDate) {
			refDay = &state.Timeline[i]
		}
	}
	if eligibleCount != b.ActiveDays().CountEligibleDays(period) {
		t.Fatalf("eligible count = %d, want %d", eligibleCount, b.ActiveDays().CountEligibleDays(period))
	}

	beforeStart := facts.ReferenceDate.Before(period.StartDate())
	afterEnd := facts.ReferenceDate.After(period.EndDate())
	running := !b.IsClosed() && !beforeStart && !afterEnd

	switch {
	case b.IsClosed():
		if state.Status != budget.StatusCompleted {
			t.Fatalf("closed budget status = %q, want COMPLETED", state.Status)
		}
	case beforeStart:
		if state.Status != budget.StatusNotStarted {
			t.Fatalf("before-start status = %q, want NOT_STARTED", state.Status)
		}
	case afterEnd:
		if state.Status != budget.StatusCompleted {
			t.Fatalf("after-end status = %q, want COMPLETED", state.Status)
		}
	default:
		wantStatus := budget.StatusActive
		if state.Deficit > 0 || state.RemainingBudget < 0 || state.DisposablePool < 0 {
			wantStatus = budget.StatusAttention
		}
		if state.Status != wantStatus {
			t.Fatalf("status = %q, want %q", state.Status, wantStatus)
		}
	}

	if !running {
		if state.TodayAllocation != 0 || state.TodaySpent != 0 || state.SafeToSpendToday != 0 || state.Deficit != 0 {
			t.Fatalf("non-running state should zero today values: %+v", state)
		}
		return
	}
	if refDay == nil {
		t.Fatalf("reference day not found in timeline")
	}
	if state.TodayAllocation != refDay.Allocation || state.TodaySpent != refDay.Spent {
		t.Fatalf("today fields mismatch: state=%+v day=%+v", state, *refDay)
	}
	wantSafe := refDay.Allocation.Sub(refDay.Spent)
	if wantSafe.IsNegative() {
		wantSafe = 0
	}
	if state.SafeToSpendToday != wantSafe {
		t.Fatalf("SafeToSpendToday = %d, want %d", state.SafeToSpendToday, wantSafe)
	}
}

func TestPropertyCarryForwardInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t, value.AllocationModeCarryForward)
		state, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		checkCommonInvariants(t, facts, state)

		eligibleCount := facts.Budget.ActiveDays().CountEligibleDays(facts.Budget.Period())
		pool := state.AllocatablePool.Int64()
		baseQuotient := pool / int64(eligibleCount)
		baseRemainder := pool % int64(eligibleCount)

		eligibleIndex := int64(0)
		baseSum := value.Money(0)
		carry := value.Money(0)
		refCarryAfter := value.Money(0)
		foundRef := false
		running := !facts.Budget.IsClosed() &&
			!facts.ReferenceDate.Before(facts.Budget.Period().StartDate()) &&
			!facts.ReferenceDate.After(facts.Budget.Period().EndDate())

		for i, day := range state.Timeline {
			if day.IsEligible {
				wantBase := value.Money(baseQuotient)
				if eligibleIndex < baseRemainder {
					wantBase = wantBase.Add(1)
				}
				if day.BaseAllocation != wantBase {
					t.Fatalf("timeline[%d].BaseAllocation = %d, want %d", i, day.BaseAllocation, wantBase)
				}
				if day.CarryAdjustment != carry {
					t.Fatalf("timeline[%d].CarryAdjustment = %d, want %d", i, day.CarryAdjustment, carry)
				}
				if day.Allocation != day.BaseAllocation.Add(day.CarryAdjustment) {
					t.Fatalf("timeline[%d].Allocation = %d, want base+carry=%d", i, day.Allocation, day.BaseAllocation.Add(day.CarryAdjustment))
				}
				carry = day.Allocation.Sub(day.Spent)
				eligibleIndex++
			} else {
				if day.BaseAllocation != 0 || day.CarryAdjustment != 0 || day.Allocation != 0 {
					t.Fatalf("timeline[%d] inactive day must have zero allocations: %+v", i, day)
				}
				carry = carry.Sub(day.Spent)
			}
			baseSum = baseSum.Add(day.BaseAllocation)
			if day.Date.IsEqual(facts.ReferenceDate) {
				refCarryAfter = carry
				foundRef = true
			}
		}
		if baseSum != state.AllocatablePool {
			t.Fatalf("base allocation sum = %d, want allocatable pool %d", baseSum, state.AllocatablePool)
		}
		if running {
			if !foundRef {
				t.Fatalf("reference date not found in timeline")
			}
			wantDeficit := value.Money(0)
			if refCarryAfter.IsNegative() {
				wantDeficit = refCarryAfter.Abs()
			}
			if state.Deficit != wantDeficit {
				t.Fatalf("Deficit = %d, want %d", state.Deficit, wantDeficit)
			}
		}
	})
}

func TestPropertyRebalanceInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t, value.AllocationModeRebalance)
		state, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		checkCommonInvariants(t, facts, state)

		remainingAllocatable := state.AllocatablePool
		remainingEligible := facts.Budget.ActiveDays().CountEligibleDays(facts.Budget.Period())
		wantRefDeficit := value.Money(0)
		running := !facts.Budget.IsClosed() &&
			!facts.ReferenceDate.Before(facts.Budget.Period().StartDate()) &&
			!facts.ReferenceDate.After(facts.Budget.Period().EndDate())

		for i, day := range state.Timeline {
			expectedAllocation := value.Money(0)
			if day.IsEligible {
				if remainingAllocatable.IsPositive() && remainingEligible > 0 {
					quotient := remainingAllocatable.Int64() / int64(remainingEligible)
					remainder := remainingAllocatable.Int64() % int64(remainingEligible)
					expectedAllocation = value.Money(quotient)
					if remainder > 0 {
						expectedAllocation = expectedAllocation.Add(1)
					}
				}
				remainingEligible--
			}
			if day.Allocation != expectedAllocation || day.BaseAllocation != expectedAllocation {
				t.Fatalf("timeline[%d] allocation = %d/base=%d, want %d", i, day.Allocation, day.BaseAllocation, expectedAllocation)
			}
			if day.CarryAdjustment != 0 {
				t.Fatalf("timeline[%d].CarryAdjustment = %d, want 0", i, day.CarryAdjustment)
			}
			remainingAllocatable = remainingAllocatable.Sub(day.Spent)
			if day.Date.IsEqual(facts.ReferenceDate) {
				if day.Spent > day.Allocation {
					wantRefDeficit = day.Spent.Sub(day.Allocation)
				}
			}
		}
		if running && state.Deficit != wantRefDeficit {
			t.Fatalf("Deficit = %d, want %d", state.Deficit, wantRefDeficit)
		}
	})
}

func TestPropertyDeterministicAndNoMutation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom(propertyModes).Draw(t, "mode")
		facts := drawFacts(t, mode)
		expensesSnapshot := slices.Clone(facts.Expenses)
		budgetSnapshot := *facts.Budget

		first, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("first calculation: %v", err)
		}
		second, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("second calculation: %v", err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("engine is not idempotent")
		}
		if !reflect.DeepEqual(facts.Expenses, expensesSnapshot) {
			t.Fatalf("engine mutated expenses input")
		}
		if !reflect.DeepEqual(*facts.Budget, budgetSnapshot) {
			t.Fatalf("engine mutated budget input")
		}
		if first.SafeToSpendToday.IsNegative() {
			t.Fatalf("safeToSpendToday negative: %d", first.SafeToSpendToday)
		}
	})
}

func TestPropertyOrderIndependence(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom(propertyModes).Draw(t, "mode")
		facts := drawFacts(t, mode)

		baseline, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("baseline calculation: %v", err)
		}

		reversed := slices.Clone(facts.Expenses)
		slices.Reverse(reversed)
		permuted := facts
		permuted.Expenses = reversed
		other, err := CalculateBudgetState(permuted)
		if err != nil {
			t.Fatalf("permuted calculation: %v", err)
		}
		if !reflect.DeepEqual(baseline, other) {
			t.Fatalf("state depends on expense order")
		}
	})
}

func TestPropertyReversibility(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom(propertyModes).Draw(t, "mode")
		facts := drawFacts(t, mode)

		baseline, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("baseline calculation: %v", err)
		}

		extraAmount := value.Money(rapid.Int64Range(1, 500_000_000).Draw(t, "extraAmount"))
		extraDayOffset := rapid.IntRange(0, facts.Budget.Period().Days()-1).Draw(t, "extraDayOffset")
		extraExpense, err := expense.New(expense.NewInput{
			ID:         uuid.New(),
			BudgetID:   facts.Budget.ID(),
			Amount:     extraAmount,
			OccurredOn: facts.Budget.Period().StartDate().AddDays(extraDayOffset),
			Category:   value.CategoryOther,
			CreatedAt:  propertyTime,
		})
		if err != nil {
			t.Fatalf("extra expense: %v", err)
		}

		withExpense := facts
		withExpense.Expenses = append(slices.Clone(facts.Expenses), extraExpense)
		withState, err := CalculateBudgetState(withExpense)
		if err != nil {
			t.Fatalf("calculation with extra expense: %v", err)
		}
		if reflect.DeepEqual(baseline, withState) {
			t.Fatalf("adding an expense did not change state")
		}

		afterRemoval := facts
		afterRemoval.Expenses = slices.Clone(facts.Expenses)
		afterState, err := CalculateBudgetState(afterRemoval)
		if err != nil {
			t.Fatalf("calculation after removal: %v", err)
		}
		if !reflect.DeepEqual(baseline, afterState) {
			t.Fatalf("adding then removing an expense did not restore state")
		}
	})
}

func TestPropertyReserveOnlyAffectsAllocation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom(propertyModes).Draw(t, "mode")
		facts := drawFacts(t, mode)
		withoutReserve := facts
		withoutReserve.Reserved = 0

		noReserveState, err := CalculateBudgetState(withoutReserve)
		if err != nil {
			t.Fatalf("no-reserve calculation: %v", err)
		}
		withReserveState, err := CalculateBudgetState(facts)
		if err != nil {
			t.Fatalf("with-reserve calculation: %v", err)
		}

		if noReserveState.TotalSpent != withReserveState.TotalSpent ||
			noReserveState.RemainingBudget != withReserveState.RemainingBudget {
			t.Fatalf("reserve changed spent/remaining: noReserve=%+v withReserve=%+v", noReserveState, withReserveState)
		}
		if len(noReserveState.Timeline) != len(withReserveState.Timeline) {
			t.Fatalf("timeline length mismatch")
		}
		for i := range noReserveState.Timeline {
			if noReserveState.Timeline[i].Spent != withReserveState.Timeline[i].Spent ||
				noReserveState.Timeline[i].RemainingAfterDay != withReserveState.Timeline[i].RemainingAfterDay {
				t.Fatalf("reserve changed timeline spent/remaining at %d", i)
			}
		}
		if noReserveState.AllocatablePool != facts.Budget.Amount() {
			t.Fatalf("baseline allocatable pool = %d, want amount %d", noReserveState.AllocatablePool, facts.Budget.Amount())
		}
		if withReserveState.AllocatablePool > noReserveState.AllocatablePool {
			t.Fatalf("reserve increased allocatable pool")
		}
		if withReserveState.DisposablePool != facts.Budget.Amount().Sub(facts.Reserved) {
			t.Fatalf("DisposablePool mismatch")
		}
	})
}

func TestPropertyBudgetIsolation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		modeA := rapid.SampledFrom(propertyModes).Draw(t, "modeA")
		factsA := drawFacts(t, modeA)
		stateA1, err := CalculateBudgetState(factsA)
		if err != nil {
			t.Fatalf("state A first: %v", err)
		}

		modeB := rapid.SampledFrom(propertyModes).Draw(t, "modeB")
		factsB := drawFacts(t, modeB)
		if _, err := CalculateBudgetState(factsB); err != nil {
			t.Fatalf("state B: %v", err)
		}

		stateA2, err := CalculateBudgetState(factsA)
		if err != nil {
			t.Fatalf("state A second: %v", err)
		}
		if !reflect.DeepEqual(stateA1, stateA2) {
			t.Fatalf("calculation of budget B affected budget A")
		}
	})
}
