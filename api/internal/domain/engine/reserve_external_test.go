package engine_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func reserveDate(raw string) value.LocalDate {
	date, err := value.ParseLocalDate(raw)
	if err != nil {
		panic(err)
	}
	return date
}

func TestReservedCommitmentAndGoalFlow(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	start, end := reserveDate("2026-12-01"), reserveDate("2026-12-10")
	period, err := value.NewBudgetPeriod(start, end)
	if err != nil {
		t.Fatal(err)
	}
	activeDays, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	b, err := budget.New(budget.NewInput{
		ID: uuid.New(), UserID: userID, Name: "Desember", Amount: 1_000_000,
		Period: period, ActiveDays: activeDays, AllocationMode: value.AllocationModeCarryForward, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := planned.NewSchedule(planned.ScheduleInput{
		Frequency: planned.FrequencyFixed, Interval: 1, StartDate: reserveDate("2026-12-05"),
	})
	if err != nil {
		t.Fatal(err)
	}
	item, err := planned.NewItem(planned.ItemInput{
		ID: uuid.New(), UserID: userID, BudgetID: b.ID(), Direction: planned.DirectionExpense,
		Name: "Tagihan Listrik", Amount: 200_000, Category: value.CategoryBills, Schedule: schedule, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	linkedGoal, err := goal.New(goal.GoalInput{
		ID: uuid.New(), UserID: userID, Name: "Dana Darurat", TargetAmount: 100_000,
		TargetDate: reserveDate("2026-12-20"), ContributionPerPeriod: 50_000, BudgetID: b.ID(),
		Status: goal.StatusActive, CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	contributions := []goal.Contribution{}

	calc := func(expenses []expense.Expense, exceptions []planned.Exception, referenceDate value.LocalDate) *engine.BudgetState {
		t.Helper()
		reserved := planned.ComputeReserve(b.ID(), b.Period().StartDate(), b.Period().EndDate(), []planned.Item{item}, exceptions)
		for _, g := range []goal.Goal{linkedGoal} {
			reserved = reserved.Add(goal.ReserveForPeriod(g, contributions, b.Period().StartDate(), b.Period().EndDate()))
		}
		state, err := engine.CalculateBudgetState(engine.Facts{
			Budget: &b, Expenses: expenses, Reserved: reserved, ReferenceDate: referenceDate,
		})
		if err != nil {
			t.Fatalf("CalculateBudgetState: %v", err)
		}
		return state
	}

	before := calc([]expense.Expense{}, nil, reserveDate("2026-12-05"))
	if before.ReservedAmount != 250_000 || before.DisposablePool != 750_000 || before.AllocatablePool != 750_000 {
		t.Fatalf("reserve sebelum bayar salah: %+v", before)
	}
	if before.SafeToSpendToday < 0 {
		t.Fatalf("safe-to-spend negatif: %d", before.SafeToSpendToday)
	}

	paidExpense, err := expense.New(expense.NewInput{
		ID: uuid.New(), BudgetID: b.ID(), Amount: 200_000, OccurredOn: reserveDate("2026-12-05"),
		Category: value.CategoryBills, Note: "Tagihan Listrik", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	paid, err := planned.NewException(planned.ExceptionInput{
		ID: uuid.New(), PlannedItemID: item.ID(), OccurrenceDate: reserveDate("2026-12-05"),
		Status: planned.ExceptionStatusPaid, ExpenseID: paidExpense.ID(), CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	after := calc([]expense.Expense{paidExpense}, []planned.Exception{paid}, reserveDate("2026-12-05"))
	if after.ReservedAmount != 50_000 || after.DisposablePool != 950_000 || after.TotalSpent != 200_000 || after.RemainingBudget != 800_000 {
		t.Fatalf("state sesudah bayar salah: %+v", after)
	}
	if after.SafeToSpendToday < 0 || after.DisposablePool != before.DisposablePool.Add(200_000) || after.RemainingBudget != before.RemainingBudget.Sub(200_000) {
		t.Fatalf("tidak konservasi / double count: before=%+v after=%+v", before, after)
	}
}

func TestReservePropertyConservation(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		periodStart := reserveDate("2026-01-01")
		periodEnd := periodStart.AddDays(rapid.IntRange(0, 60).Draw(t, "days"))
		period, err := value.NewBudgetPeriod(periodStart, periodEnd)
		if err != nil {
			t.Fatalf("period: %v", err)
		}
		activeDays, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
		if err != nil {
			t.Fatalf("activeDays: %v", err)
		}
		userID := uuid.New()
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		b, err := budget.New(budget.NewInput{
			ID: uuid.New(), UserID: userID, Name: "Property", Amount: value.Money(rapid.Int64Range(1, 5_000_000).Draw(t, "budget")),
			Period: period, ActiveDays: activeDays, AllocationMode: value.AllocationModeRebalance, CreatedAt: now,
		})
		if err != nil {
			t.Fatalf("budget: %v", err)
		}
		schedule, err := planned.NewSchedule(planned.ScheduleInput{
			Frequency: planned.FrequencyFixed, Interval: 1, StartDate: periodStart.AddDays(rapid.IntRange(0, period.Days()-1).Draw(t, "itemDay")),
		})
		if err != nil {
			t.Fatalf("schedule: %v", err)
		}
		amount := value.Money(rapid.Int64Range(1, 500_000).Draw(t, "amount"))
		item, err := planned.NewItem(planned.ItemInput{
			ID: uuid.New(), UserID: userID, BudgetID: b.ID(), Direction: planned.DirectionExpense,
			Name: "Item", Amount: amount, Category: value.CategoryOther, Schedule: schedule, CreatedAt: now,
		})
		if err != nil {
			t.Fatalf("item: %v", err)
		}
		occurredOn := item.Schedule().StartDate()
		reservedBefore := planned.ComputeReserve(b.ID(), periodStart, periodEnd, []planned.Item{item}, nil)
		if reservedBefore != amount {
			t.Fatalf("reserve sebelum bayar = %d, want %d", reservedBefore, amount)
		}
		paidExpense, err := expense.New(expense.NewInput{
			ID: uuid.New(), BudgetID: b.ID(), Amount: amount, OccurredOn: occurredOn, Category: value.CategoryOther, CreatedAt: now,
		})
		if err != nil {
			t.Fatalf("expense: %v", err)
		}
		exception, err := planned.NewException(planned.ExceptionInput{
			ID: uuid.New(), PlannedItemID: item.ID(), OccurrenceDate: occurredOn,
			Status: planned.ExceptionStatusPaid, ExpenseID: paidExpense.ID(), CreatedAt: now,
		})
		if err != nil {
			t.Fatalf("exception: %v", err)
		}
		reservedAfter := planned.ComputeReserve(b.ID(), periodStart, periodEnd, []planned.Item{item}, []planned.Exception{exception})
		if reservedAfter != 0 {
			t.Fatalf("reserve sesudah bayar = %d, want 0", reservedAfter)
		}
		beforeState, err := engine.CalculateBudgetState(engine.Facts{Budget: &b, Reserved: reservedBefore, ReferenceDate: occurredOn})
		if err != nil {
			t.Fatalf("state before: %v", err)
		}
		afterState, err := engine.CalculateBudgetState(engine.Facts{Budget: &b, Expenses: []expense.Expense{paidExpense}, Reserved: reservedAfter, ReferenceDate: occurredOn})
		if err != nil {
			t.Fatalf("state after: %v", err)
		}
		if beforeState.SafeToSpendToday < 0 || afterState.SafeToSpendToday < 0 {
			t.Fatalf("safe-to-spend negatif: before=%d after=%d", beforeState.SafeToSpendToday, afterState.SafeToSpendToday)
		}
		if afterState.DisposablePool != beforeState.DisposablePool.Add(amount) {
			t.Fatalf("disposable pool tidak konservasi: before=%d after=%d amount=%d", beforeState.DisposablePool, afterState.DisposablePool, amount)
		}
	})
}
