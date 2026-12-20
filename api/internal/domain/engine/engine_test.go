package engine

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func mustDate(t *testing.T, raw string) value.LocalDate {
	t.Helper()
	date, err := value.ParseLocalDate(raw)
	if err != nil {
		t.Fatalf("ParseLocalDate(%q): %v", raw, err)
	}
	return date
}

func mustBudget(
	t *testing.T,
	amount value.Money,
	end string,
	kind value.ActiveDaysType,
	mode value.AllocationMode,
) *budget.Budget {
	t.Helper()
	period, err := value.NewBudgetPeriod(mustDate(t, "2026-12-21"), mustDate(t, end))
	if err != nil {
		t.Fatalf("NewBudgetPeriod: %v", err)
	}
	activeDays, err := value.NewActiveDays(kind, nil)
	if err != nil {
		t.Fatalf("NewActiveDays: %v", err)
	}
	b, err := budget.New(budget.NewInput{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		Name:           "Anggaran Uji",
		Amount:         amount,
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: mode,
		CreatedAt:      time.Date(2026, time.December, 20, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("budget.New: %v", err)
	}
	return &b
}

func mustExpense(
	t *testing.T,
	budgetID uuid.UUID,
	amount value.Money,
	occurredOn string,
	category value.ExpenseCategory,
) expense.Expense {
	t.Helper()
	item, err := expense.New(expense.NewInput{
		ID:         uuid.New(),
		BudgetID:   budgetID,
		Amount:     amount,
		OccurredOn: mustDate(t, occurredOn),
		Category:   category,
		CreatedAt:  time.Date(2026, time.December, 21, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("expense.New: %v", err)
	}
	return item
}

func TestCarryForwardConservationAndRemainder(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 100_000, "2026-12-23", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
	state, err := CalculateBudgetState(Facts{
		Budget:        b,
		Expenses:      []expense.Expense{},
		ReferenceDate: mustDate(t, "2026-12-21"),
	})
	if err != nil {
		t.Fatalf("CalculateBudgetState: %v", err)
	}

	if state.TotalBudget != 100_000 || state.DisposablePool != 100_000 || state.AllocatablePool != 100_000 {
		t.Fatalf("pool fields mismatch: %+v", state)
	}
	if state.RemainingBudget != 100_000 || state.TotalSpent != 0 {
		t.Fatalf("remaining/spent mismatch: %+v", state)
	}
	if state.Status != budget.StatusActive {
		t.Fatalf("Status = %q, want ACTIVE", state.Status)
	}
	if state.TodayAllocation != 33_334 || state.SafeToSpendToday != 33_334 || state.Deficit != 0 {
		t.Fatalf("today fields mismatch: %+v", state)
	}

	want := []AllocationDay{
		{Date: mustDate(t, "2026-12-21"), IsEligible: true, BaseAllocation: 33_334, CarryAdjustment: 0, Allocation: 33_334, Spent: 0, RemainingAfterDay: 100_000},
		{Date: mustDate(t, "2026-12-22"), IsEligible: true, BaseAllocation: 33_333, CarryAdjustment: 33_334, Allocation: 66_667, Spent: 0, RemainingAfterDay: 100_000},
		{Date: mustDate(t, "2026-12-23"), IsEligible: true, BaseAllocation: 33_333, CarryAdjustment: 66_667, Allocation: 100_000, Spent: 0, RemainingAfterDay: 100_000},
	}
	if !reflect.DeepEqual(state.Timeline, want) {
		t.Fatalf("timeline mismatch:\ngot  %+v\nwant %+v", state.Timeline, want)
	}
}

func TestCarryForwardSpendingCarryAndInactiveDays(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 100_000, "2026-12-27", value.ActiveDaysWeekdays, value.AllocationModeCarryForward)
	expenses := []expense.Expense{
		mustExpense(t, b.ID(), 25_000, "2026-12-21", value.CategoryFood),
		mustExpense(t, b.ID(), 10_000, "2026-12-22", value.CategoryTransport),
		mustExpense(t, b.ID(), 5_000, "2026-12-26", value.CategoryOther),
	}

	monday, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: mustDate(t, "2026-12-21")})
	if err != nil {
		t.Fatalf("Monday state: %v", err)
	}
	if monday.Status != budget.StatusAttention {
		t.Fatalf("Monday Status = %q, want ATTENTION", monday.Status)
	}
	if monday.TodayAllocation != 20_000 || monday.TodaySpent != 25_000 || monday.SafeToSpendToday != 0 || monday.Deficit != 5_000 {
		t.Fatalf("Monday today fields mismatch: %+v", monday)
	}
	if monday.RemainingBudget != 60_000 {
		t.Fatalf("Monday RemainingBudget = %d, want 60000", monday.RemainingBudget)
	}

	wantAllocations := []value.Money{20_000, 15_000, 25_000, 45_000, 65_000, 0, 0}
	wantCarry := []value.Money{0, -5_000, 5_000, 25_000, 45_000, 0, 0}
	wantRemaining := []value.Money{75_000, 65_000, 65_000, 65_000, 65_000, 60_000, 60_000}
	wantBase := []value.Money{20_000, 20_000, 20_000, 20_000, 20_000, 0, 0}
	wantEligible := []bool{true, true, true, true, true, false, false}
	wantSpent := []value.Money{25_000, 10_000, 0, 0, 0, 5_000, 0}
	if len(monday.Timeline) != 7 {
		t.Fatalf("len(timeline) = %d, want 7", len(monday.Timeline))
	}
	baseSum := value.Money(0)
	for i, day := range monday.Timeline {
		if day.BaseAllocation != wantBase[i] || day.CarryAdjustment != wantCarry[i] ||
			day.Allocation != wantAllocations[i] || day.Spent != wantSpent[i] ||
			day.RemainingAfterDay != wantRemaining[i] || day.IsEligible != wantEligible[i] {
			t.Fatalf("timeline[%d] = %+v; want base=%d carry=%d alloc=%d spent=%d remaining=%d eligible=%v",
				i, day, wantBase[i], wantCarry[i], wantAllocations[i], wantSpent[i], wantRemaining[i], wantEligible[i])
		}
		baseSum = baseSum.Add(day.BaseAllocation)
	}
	if baseSum != 100_000 {
		t.Fatalf("base allocation sum = %d, want 100000", baseSum)
	}

	tuesday, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: mustDate(t, "2026-12-22")})
	if err != nil {
		t.Fatalf("Tuesday state: %v", err)
	}
	if tuesday.Status != budget.StatusActive {
		t.Fatalf("Tuesday Status = %q, want ACTIVE", tuesday.Status)
	}
	if tuesday.TodayAllocation != 15_000 || tuesday.TodaySpent != 10_000 || tuesday.SafeToSpendToday != 5_000 || tuesday.Deficit != 0 {
		t.Fatalf("Tuesday today fields mismatch: %+v", tuesday)
	}
	if tuesday.RemainingBudget != 60_000 {
		t.Fatalf("Tuesday RemainingBudget = %d, want 60000", tuesday.RemainingBudget)
	}

	saturday, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: mustDate(t, "2026-12-26")})
	if err != nil {
		t.Fatalf("Saturday state: %v", err)
	}
	if saturday.TodayAllocation != 0 || saturday.TodaySpent != 5_000 || saturday.SafeToSpendToday != 0 || saturday.Deficit != 0 {
		t.Fatalf("Saturday today fields mismatch: %+v", saturday)
	}
	if saturday.Status != budget.StatusActive {
		t.Fatalf("Saturday Status = %q, want ACTIVE", saturday.Status)
	}
}

func TestRebalanceSnapshots(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 100_000, "2026-12-27", value.ActiveDaysWeekdays, value.AllocationModeRebalance)
	expenses := []expense.Expense{
		mustExpense(t, b.ID(), 25_000, "2026-12-21", value.CategoryFood),
		mustExpense(t, b.ID(), 10_000, "2026-12-22", value.CategoryTransport),
	}

	monday, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: mustDate(t, "2026-12-21")})
	if err != nil {
		t.Fatalf("Monday state: %v", err)
	}
	if monday.Status != budget.StatusAttention {
		t.Fatalf("Monday Status = %q, want ATTENTION", monday.Status)
	}
	if monday.TodayAllocation != 20_000 || monday.TodaySpent != 25_000 || monday.SafeToSpendToday != 0 || monday.Deficit != 5_000 {
		t.Fatalf("Monday today fields mismatch: %+v", monday)
	}

	tuesday, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: mustDate(t, "2026-12-22")})
	if err != nil {
		t.Fatalf("Tuesday state: %v", err)
	}
	if tuesday.Status != budget.StatusActive {
		t.Fatalf("Tuesday Status = %q, want ACTIVE", tuesday.Status)
	}
	if tuesday.TodayAllocation != 18_750 || tuesday.TodaySpent != 10_000 || tuesday.SafeToSpendToday != 8_750 || tuesday.Deficit != 0 {
		t.Fatalf("Tuesday today fields mismatch: %+v", tuesday)
	}
	if tuesday.RemainingBudget != 65_000 {
		t.Fatalf("Tuesday RemainingBudget = %d, want 65000", tuesday.RemainingBudget)
	}

	wantAllocations := []value.Money{20_000, 18_750, 21_667, 32_500, 65_000, 0, 0}
	wantRemaining := []value.Money{75_000, 65_000, 65_000, 65_000, 65_000, 65_000, 65_000}
	for i, day := range tuesday.Timeline {
		if day.Allocation != wantAllocations[i] || day.BaseAllocation != wantAllocations[i] || day.CarryAdjustment != 0 {
			t.Fatalf("timeline[%d] allocation mismatch: %+v; want %d", i, day, wantAllocations[i])
		}
		if day.RemainingAfterDay != wantRemaining[i] {
			t.Fatalf("timeline[%d] RemainingAfterDay = %d, want %d", i, day.RemainingAfterDay, wantRemaining[i])
		}
	}
}

func TestBudgetStatusBoundariesAndClosedPeriod(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 100_000, "2026-12-27", value.ActiveDaysWeekdays, value.AllocationModeCarryForward)
	expenses := []expense.Expense{mustExpense(t, b.ID(), 10_000, "2026-12-22", value.CategoryBills)}

	tests := []struct {
		name           string
		referenceDate  string
		closeBudget    bool
		wantStatus     budget.Status
		wantTodayAlloc value.Money
		wantTodaySpent value.Money
		wantSafe       value.Money
		wantDeficit    value.Money
	}{
		{
			name:           "before start is not started",
			referenceDate:  "2026-12-20",
			wantStatus:     budget.StatusNotStarted,
			wantTodayAlloc: 0,
		},
		{
			name:           "after end is completed",
			referenceDate:  "2026-12-28",
			wantStatus:     budget.StatusCompleted,
			wantTodayAlloc: 0,
		},
		{
			name:           "closed period zeroes today values",
			referenceDate:  "2026-12-22",
			closeBudget:    true,
			wantStatus:     budget.StatusCompleted,
			wantTodayAlloc: 0,
			wantTodaySpent: 0,
			wantSafe:       0,
			wantDeficit:    0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			testBudget := b
			if tt.closeBudget {
				closed := *b
				if err := closed.Close(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)); err != nil {
					t.Fatalf("Close: %v", err)
				}
				testBudget = &closed
			}
			state, err := CalculateBudgetState(Facts{
				Budget:        testBudget,
				Expenses:      expenses,
				ReferenceDate: mustDate(t, tt.referenceDate),
			})
			if err != nil {
				t.Fatalf("CalculateBudgetState: %v", err)
			}
			if state.Status != tt.wantStatus {
				t.Fatalf("Status = %q, want %q", state.Status, tt.wantStatus)
			}
			if state.TodayAllocation != tt.wantTodayAlloc || state.TodaySpent != tt.wantTodaySpent ||
				state.SafeToSpendToday != tt.wantSafe || state.Deficit != tt.wantDeficit {
				t.Fatalf("today values = %+v; want alloc=%d spent=%d safe=%d deficit=%d",
					state, tt.wantTodayAlloc, tt.wantTodaySpent, tt.wantSafe, tt.wantDeficit)
			}
			if len(state.Timeline) != 7 {
				t.Fatalf("len(timeline) = %d, want 7", len(state.Timeline))
			}
			if state.TotalSpent != 10_000 || state.RemainingBudget != 90_000 {
				t.Fatalf("totalSpent/remaining mismatch: %+v", state)
			}
		})
	}
}

func TestReserveAndNegativeStates(t *testing.T) {
	t.Parallel()

	t.Run("reserve shrinks allocatable pool but not remaining budget", func(t *testing.T) {
		t.Parallel()
		b := mustBudget(t, 100_000, "2026-12-21", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
		expenses := []expense.Expense{mustExpense(t, b.ID(), 10_000, "2026-12-21", value.CategoryFood)}
		state, err := CalculateBudgetState(Facts{
			Budget:        b,
			Expenses:      expenses,
			Reserved:      20_000,
			ReferenceDate: mustDate(t, "2026-12-21"),
		})
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		if state.ReservedAmount != 20_000 || state.DisposablePool != 80_000 || state.AllocatablePool != 80_000 {
			t.Fatalf("pool fields mismatch: %+v", state)
		}
		if state.TodayAllocation != 80_000 || state.TodaySpent != 10_000 || state.SafeToSpendToday != 70_000 {
			t.Fatalf("today fields mismatch: %+v", state)
		}
		if state.RemainingBudget != 90_000 || state.TotalSpent != 10_000 {
			t.Fatalf("remaining/spent mismatch: %+v", state)
		}
		if state.Status != budget.StatusActive {
			t.Fatalf("Status = %q, want ACTIVE", state.Status)
		}
	})

	t.Run("reserve exceeding budget yields attention and zero safe", func(t *testing.T) {
		t.Parallel()
		b := mustBudget(t, 100_000, "2026-12-21", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
		state, err := CalculateBudgetState(Facts{
			Budget:        b,
			Expenses:      []expense.Expense{},
			Reserved:      120_000,
			ReferenceDate: mustDate(t, "2026-12-21"),
		})
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		if state.DisposablePool != -20_000 || state.AllocatablePool != 0 {
			t.Fatalf("pool fields mismatch: %+v", state)
		}
		if state.TodayAllocation != 0 || state.SafeToSpendToday != 0 || state.Deficit != 0 {
			t.Fatalf("today fields mismatch: %+v", state)
		}
		if state.RemainingBudget != 100_000 || state.Status != budget.StatusAttention {
			t.Fatalf("remaining/status mismatch: %+v", state)
		}
		if len(state.Timeline) != 1 || state.Timeline[0].BaseAllocation != 0 || state.Timeline[0].Allocation != 0 {
			t.Fatalf("timeline mismatch: %+v", state.Timeline)
		}
	})

	t.Run("expense beyond budget yields negative remaining and clamped safe", func(t *testing.T) {
		t.Parallel()
		b := mustBudget(t, 100_000, "2026-12-21", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
		expenses := []expense.Expense{mustExpense(t, b.ID(), 150_000, "2026-12-21", value.CategoryShopping)}
		state, err := CalculateBudgetState(Facts{
			Budget:        b,
			Expenses:      expenses,
			ReferenceDate: mustDate(t, "2026-12-21"),
		})
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		if state.RemainingBudget != -50_000 || state.TotalSpent != 150_000 {
			t.Fatalf("remaining/spent mismatch: %+v", state)
		}
		if state.SafeToSpendToday != 0 || state.Deficit != 50_000 || state.Status != budget.StatusAttention {
			t.Fatalf("today/status mismatch: %+v", state)
		}
	})
}

func TestCalculateBudgetStateValidation(t *testing.T) {
	t.Parallel()

	validBudget := mustBudget(t, 100_000, "2026-12-27", value.ActiveDaysWeekdays, value.AllocationModeCarryForward)
	validRef := mustDate(t, "2026-12-21")

	tests := []struct {
		name      string
		facts     Facts
		wantError error
	}{
		{
			name:      "nil budget",
			facts:     Facts{ReferenceDate: validRef},
			wantError: domain.ErrNilBudget,
		},
		{
			name: "zero value budget has invalid amount",
			facts: Facts{
				Budget:        &budget.Budget{},
				ReferenceDate: validRef,
			},
			wantError: domain.ErrInvalidBudgetAmount,
		},
		{
			name: "negative reserved",
			facts: Facts{
				Budget:        validBudget,
				Reserved:      -1,
				ReferenceDate: validRef,
			},
			wantError: domain.ErrInvalidReservedAmount,
		},
		{
			name: "zero reference date",
			facts: Facts{
				Budget:   validBudget,
				Expenses: []expense.Expense{},
			},
			wantError: domain.ErrInvalidReferenceDate,
		},
		{
			name: "expense outside period",
			facts: Facts{
				Budget:        validBudget,
				Expenses:      []expense.Expense{mustExpense(t, validBudget.ID(), 10_000, "2026-12-20", value.CategoryFood)},
				ReferenceDate: validRef,
			},
			wantError: domain.ErrExpenseOutsidePeriod,
		},
		{
			name: "zero value expense has invalid amount",
			facts: Facts{
				Budget:        validBudget,
				Expenses:      []expense.Expense{{}},
				ReferenceDate: validRef,
			},
			wantError: domain.ErrInvalidExpenseAmount,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := CalculateBudgetState(tt.facts)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("err = %v, want %v", err, tt.wantError)
			}
		})
	}
}

func TestCalculateBudgetStateOrderIndependent(t *testing.T) {
	t.Parallel()

	b := mustBudget(t, 100_000, "2026-12-23", value.ActiveDaysEveryDay, value.AllocationModeCarryForward)
	expenses := []expense.Expense{
		mustExpense(t, b.ID(), 10_000, "2026-12-21", value.CategoryFood),
		mustExpense(t, b.ID(), 5_000, "2026-12-22", value.CategoryTransport),
		mustExpense(t, b.ID(), 7_000, "2026-12-21", value.CategoryOther),
	}
	reversed := []expense.Expense{expenses[2], expenses[1], expenses[0]}

	ref := mustDate(t, "2026-12-22")
	first, err := CalculateBudgetState(Facts{Budget: b, Expenses: expenses, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("first state: %v", err)
	}
	second, err := CalculateBudgetState(Facts{Budget: b, Expenses: reversed, ReferenceDate: ref})
	if err != nil {
		t.Fatalf("second state: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("state depends on expense order:\nfirst  %+v\nsecond %+v", first, second)
	}
}
