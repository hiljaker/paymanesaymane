package engine

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func BenchmarkCalculateBudgetStateLongTimeline(b *testing.B) {
	start, err := value.ParseLocalDate("2026-01-01")
	if err != nil {
		b.Fatal(err)
	}
	period, err := value.NewBudgetPeriod(start, start.AddDays(365))
	if err != nil {
		b.Fatal(err)
	}
	activeDays, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
	if err != nil {
		b.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	budgetItem, err := budget.New(budget.NewInput{
		ID: uuid.New(), UserID: uuid.New(), Name: "Benchmark", Amount: 120_000_000,
		Period: period, ActiveDays: activeDays, AllocationMode: value.AllocationModeCarryForward, CreatedAt: now,
	})
	if err != nil {
		b.Fatal(err)
	}
	expenses := make([]expense.Expense, 0, 1000)
	for i := 0; i < 1000; i++ {
		item, err := expense.New(expense.NewInput{
			ID: uuid.New(), BudgetID: budgetItem.ID(), Amount: value.Money(10_000 + i),
			OccurredOn: start.AddDays(i % 366), Category: value.CategoryFood, Note: "benchmark", CreatedAt: now,
		})
		if err != nil {
			b.Fatal(err)
		}
		expenses = append(expenses, item)
	}
	facts := Facts{
		Budget: &budgetItem, Expenses: expenses, Reserved: 12_000_000, ReferenceDate: start.AddDays(180),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state, err := CalculateBudgetState(facts)
		if err != nil {
			b.Fatal(err)
		}
		if state.SafeToSpendToday < 0 {
			b.Fatal("safe-to-spend negatif")
		}
	}
}
