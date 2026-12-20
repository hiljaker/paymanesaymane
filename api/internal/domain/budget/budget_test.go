package budget

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func mustPeriod(t *testing.T, start, end string) value.BudgetPeriod {
	t.Helper()
	startDate, err := value.ParseLocalDate(start)
	if err != nil {
		t.Fatalf("parse start: %v", err)
	}
	endDate, err := value.ParseLocalDate(end)
	if err != nil {
		t.Fatalf("parse end: %v", err)
	}
	period, err := value.NewBudgetPeriod(startDate, endDate)
	if err != nil {
		t.Fatalf("NewBudgetPeriod: %v", err)
	}
	return period
}

func validInput(t *testing.T) NewInput {
	t.Helper()
	activeDays, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
	if err != nil {
		t.Fatalf("NewActiveDays: %v", err)
	}
	createdAt := time.Date(2026, time.December, 20, 9, 0, 0, 0, time.UTC)
	return NewInput{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		Name:           "Dana Bulan Ini",
		Amount:         value.Money(3_000_000),
		Period:         mustPeriod(t, "2026-12-21", "2027-01-20"),
		ActiveDays:     activeDays,
		AllocationMode: value.AllocationModeCarryForward,
		CreatedAt:      createdAt,
	}
}

func TestNewBudgetValid(t *testing.T) {
	t.Parallel()

	input := validInput(t)
	input.Name = "  Dana Bulan Ini  "
	got, err := New(input)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got.Name() != "Dana Bulan Ini" {
		t.Fatalf("Name() = %q", got.Name())
	}
	if !got.UpdatedAt().Equal(input.CreatedAt) {
		t.Fatalf("UpdatedAt() should default to CreatedAt")
	}
	if got.IsClosed() {
		t.Fatalf("new budget should not be closed")
	}
	if _, ok := got.ClosedAt(); ok {
		t.Fatalf("new budget should not have closedAt")
	}
	if got.ID() != input.ID || got.UserID() != input.UserID {
		t.Fatalf("ID/UserID getter mismatch")
	}
	if got.Amount() != input.Amount || !got.Period().StartDate().IsEqual(input.Period.StartDate()) {
		t.Fatalf("Amount/Period getter mismatch")
	}
}

func TestNewBudgetValidation(t *testing.T) {
	t.Parallel()

	invalidActiveDays, _ := value.NewActiveDays(value.ActiveDaysType("BROKEN"), nil)
	saturdayOnly, _ := value.NewActiveDays(value.ActiveDaysWeekends, nil)

	tests := []struct {
		name      string
		mutate    func(*NewInput)
		wantError error
	}{
		{
			name:      "nil id",
			mutate:    func(in *NewInput) { in.ID = uuid.Nil },
			wantError: domain.ErrInvalidID,
		},
		{
			name:      "nil user id",
			mutate:    func(in *NewInput) { in.UserID = uuid.Nil },
			wantError: domain.ErrInvalidID,
		},
		{
			name:      "empty name",
			mutate:    func(in *NewInput) { in.Name = "   " },
			wantError: domain.ErrInvalidBudgetName,
		},
		{
			name:      "name too long",
			mutate:    func(in *NewInput) { in.Name = strings.Repeat("a", MaxNameLength+1) },
			wantError: domain.ErrInvalidBudgetName,
		},
		{
			name:      "zero amount",
			mutate:    func(in *NewInput) { in.Amount = 0 },
			wantError: domain.ErrInvalidBudgetAmount,
		},
		{
			name:      "negative amount",
			mutate:    func(in *NewInput) { in.Amount = -1 },
			wantError: domain.ErrInvalidBudgetAmount,
		},
		{
			name:      "amount beyond max",
			mutate:    func(in *NewInput) { in.Amount = value.MaxMoney + 1 },
			wantError: domain.ErrInvalidBudgetAmount,
		},
		{
			name:      "zero period",
			mutate:    func(in *NewInput) { in.Period = value.BudgetPeriod{} },
			wantError: domain.ErrInvalidBudgetPeriod,
		},
		{
			name:      "invalid active days zero value",
			mutate:    func(in *NewInput) { in.ActiveDays = value.ActiveDays{} },
			wantError: domain.ErrInvalidActiveDays,
		},
		{
			name: "invalid active days kind",
			mutate: func(in *NewInput) {
				in.ActiveDays = invalidActiveDays
			},
			wantError: domain.ErrInvalidActiveDays,
		},
		{
			name: "no eligible days",
			mutate: func(in *NewInput) {
				in.Period = mustPeriod(t, "2026-12-26", "2026-12-27")
				in.ActiveDays = saturdayOnly
				// WEEKENDS on Sat-Sun is eligible; use WEEKDAYS instead below.
				in.ActiveDays, _ = value.NewActiveDays(value.ActiveDaysWeekdays, nil)
			},
			wantError: domain.ErrNoEligibleDays,
		},
		{
			name:      "invalid allocation mode",
			mutate:    func(in *NewInput) { in.AllocationMode = "UNKNOWN" },
			wantError: domain.ErrInvalidAllocationMode,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			input := validInput(t)
			tt.mutate(&input)
			_, err := New(input)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("err = %v, want %v", err, tt.wantError)
			}
		})
	}
}

func TestNewBudgetAcceptsMaxNameLength(t *testing.T) {
	t.Parallel()

	input := validInput(t)
	input.Name = strings.Repeat("é", MaxNameLength)
	if _, err := New(input); err != nil {
		t.Fatalf("name with exactly %d runes should be accepted: %v", MaxNameLength, err)
	}
}

func TestBudgetClose(t *testing.T) {
	t.Parallel()

	input := validInput(t)
	budget, err := New(input)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closedAt := time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC)
	if err := budget.Close(closedAt); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !budget.IsClosed() {
		t.Fatalf("IsClosed() = false after Close")
	}
	gotClosedAt, ok := budget.ClosedAt()
	if !ok || !gotClosedAt.Equal(closedAt) {
		t.Fatalf("ClosedAt() = %v, %v; want %v, true", gotClosedAt, ok, closedAt)
	}
	if !budget.UpdatedAt().Equal(closedAt) {
		t.Fatalf("UpdatedAt() = %v, want %v", budget.UpdatedAt(), closedAt)
	}

	if err := budget.Close(closedAt.Add(time.Hour)); !errors.Is(err, domain.ErrBudgetAlreadyClosed) {
		t.Fatalf("second Close err = %v, want ErrBudgetAlreadyClosed", err)
	}
}
