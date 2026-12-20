package repository

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func localDateFromTime(t time.Time) (value.LocalDate, error) {
	date, err := value.NewLocalDate(t.Year(), t.Month(), t.Day())
	if err != nil {
		return value.LocalDate{}, fmt.Errorf("convert date %s: %w", t.Format(time.RFC3339), err)
	}
	return date, nil
}

func timeFromLocalDate(d value.LocalDate) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func optionalLocalDate(d pgtype.Date) (value.LocalDate, error) {
	if !d.Valid {
		return value.LocalDate{}, nil
	}
	return localDateFromTime(d.Time)
}

func pgDateFromLocalDate(d value.LocalDate) pgtype.Date {
	if d.IsZero() {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: timeFromLocalDate(d), Valid: true}
}

func pgUUIDFromUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: [16]byte(id), Valid: true}
}

func uuidFromPG(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

func optionalTime(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func timestamptzFromTimePtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func budgetFromRow(row sqlcgen.Budget) (budget.Budget, error) {
	startDate, err := localDateFromTime(row.StartDate)
	if err != nil {
		return budget.Budget{}, err
	}
	endDate, err := localDateFromTime(row.EndDate)
	if err != nil {
		return budget.Budget{}, err
	}
	period, err := value.NewBudgetPeriod(startDate, endDate)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("budget %s period: %w", row.ID, err)
	}
	activeDays, err := value.NewActiveDays(value.ActiveDaysType(row.ActiveDaysType), row.ActiveDaysCustom)
	if err != nil {
		return budget.Budget{}, fmt.Errorf("budget %s active days: %w", row.ID, err)
	}
	result, err := budget.New(budget.NewInput{
		ID:             row.ID,
		UserID:         row.UserID,
		Name:           row.Name,
		Amount:         value.Money(row.Amount),
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: value.AllocationMode(row.AllocationMode),
		ClosedAt:       optionalTime(row.ClosedAt),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	})
	if err != nil {
		return budget.Budget{}, fmt.Errorf("rehydrate budget %s: %w", row.ID, err)
	}
	return result, nil
}

func expenseFromRow(row sqlcgen.Expense) (expense.Expense, error) {
	occurredOn, err := localDateFromTime(row.OccurredOn)
	if err != nil {
		return expense.Expense{}, err
	}
	result, err := expense.New(expense.NewInput{
		ID:         row.ID,
		BudgetID:   row.BudgetID,
		Amount:     value.Money(row.Amount),
		OccurredOn: occurredOn,
		Category:   value.ExpenseCategory(row.Category),
		Note:       row.Note,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	})
	if err != nil {
		return expense.Expense{}, fmt.Errorf("rehydrate expense %s: %w", row.ID, err)
	}
	return result, nil
}
