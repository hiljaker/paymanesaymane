package value

import (
	"errors"
	"testing"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

func TestNewBudgetPeriod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		start     string
		end       string
		wantDays  int
		wantError error
	}{
		{name: "single day", start: "2026-12-21", end: "2026-12-21", wantDays: 1},
		{name: "three days", start: "2026-12-21", end: "2026-12-23", wantDays: 3},
		{name: "leap year max 366", start: "2024-01-01", end: "2024-12-31", wantDays: 366},
		{name: "367 days rejected", start: "2023-01-01", end: "2024-01-02", wantError: domain.ErrBudgetPeriodTooLong},
		{name: "inverted", start: "2026-12-22", end: "2026-12-21", wantError: domain.ErrInvalidBudgetPeriod},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			period, err := NewBudgetPeriod(mustDate(t, tt.start), mustDate(t, tt.end))
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("err = %v, want %v", err, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if period.Days() != tt.wantDays {
				t.Fatalf("Days() = %d, want %d", period.Days(), tt.wantDays)
			}
		})
	}
}

func TestNewBudgetPeriodZeroDates(t *testing.T) {
	t.Parallel()

	valid := mustDate(t, "2026-12-21")
	if _, err := NewBudgetPeriod(LocalDate{}, valid); !errors.Is(err, domain.ErrInvalidBudgetPeriod) {
		t.Fatalf("zero start err = %v", err)
	}
	if _, err := NewBudgetPeriod(valid, LocalDate{}); !errors.Is(err, domain.ErrInvalidBudgetPeriod) {
		t.Fatalf("zero end err = %v", err)
	}
	var zero BudgetPeriod
	if zero.Days() != 0 {
		t.Fatalf("zero Days() = %d, want 0", zero.Days())
	}
	if len(zero.AllDates()) != 0 {
		t.Fatalf("zero AllDates() should be empty")
	}
	if zero.Contains(valid) {
		t.Fatalf("zero period should not contain any date")
	}
}

func TestBudgetPeriodContainsAndAllDates(t *testing.T) {
	t.Parallel()

	period, err := NewBudgetPeriod(mustDate(t, "2026-12-21"), mustDate(t, "2026-12-23"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !period.Contains(mustDate(t, "2026-12-21")) {
		t.Fatalf("start boundary should be contained")
	}
	if !period.Contains(mustDate(t, "2026-12-23")) {
		t.Fatalf("end boundary should be contained")
	}
	if period.Contains(mustDate(t, "2026-12-20")) || period.Contains(mustDate(t, "2026-12-24")) {
		t.Fatalf("dates outside period should not be contained")
	}
	if period.Contains(LocalDate{}) {
		t.Fatalf("zero date should not be contained")
	}

	dates := period.AllDates()
	want := []string{"2026-12-21", "2026-12-22", "2026-12-23"}
	if len(dates) != len(want) {
		t.Fatalf("len(AllDates()) = %d, want %d", len(dates), len(want))
	}
	for i, date := range dates {
		if date.String() != want[i] {
			t.Fatalf("dates[%d] = %q, want %q", i, date.String(), want[i])
		}
	}
}
