package engine

import (
	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

// Facts adalah seluruh input murni untuk Budget Engine.
type Facts struct {
	Budget        *budget.Budget
	Expenses      []expense.Expense
	Reserved      value.Money
	ReferenceDate value.LocalDate
}

// AllocationDay adalah proyeksi satu hari dalam periode budget.
type AllocationDay struct {
	Date              value.LocalDate
	IsEligible        bool
	BaseAllocation    value.Money
	CarryAdjustment   value.Money
	Allocation        value.Money
	Spent             value.Money
	RemainingAfterDay value.Money
}

// BudgetState adalah state turunan deterministik pada ReferenceDate.
type BudgetState struct {
	TotalBudget      value.Money
	ReservedAmount   value.Money
	DisposablePool   value.Money
	AllocatablePool  value.Money
	TotalSpent       value.Money
	RemainingBudget  value.Money
	Status           budget.Status
	ReferenceDate    value.LocalDate
	TodayAllocation  value.Money
	TodaySpent       value.Money
	SafeToSpendToday value.Money
	Deficit          value.Money
	Timeline         []AllocationDay
}

// calcInput adalah input yang sudah divalidasi dan diagregasi.
type calcInput struct {
	budget          *budget.Budget
	expensesByDate  map[value.LocalDate]value.Money
	totalSpent      value.Money
	reserved        value.Money
	disposablePool  value.Money
	allocatablePool value.Money
	referenceDate   value.LocalDate
}

type dayValues struct {
	todayAllocation  value.Money
	todaySpent       value.Money
	safeToSpendToday value.Money
	deficit          value.Money
}
