package value

import (
	"errors"
	"slices"
	"testing"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

func TestNewActiveDays(t *testing.T) {
	t.Parallel()

	valid := []struct {
		name   string
		kind   ActiveDaysType
		custom []int
	}{
		{name: "every day", kind: ActiveDaysEveryDay},
		{name: "weekdays", kind: ActiveDaysWeekdays},
		{name: "weekends", kind: ActiveDaysWeekends},
		{name: "custom sorted", kind: ActiveDaysCustom, custom: []int{5, 1, 3}},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			activeDays, err := NewActiveDays(tt.kind, tt.custom)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if activeDays.Kind() != tt.kind {
				t.Fatalf("Kind() = %q, want %q", activeDays.Kind(), tt.kind)
			}
			if err := activeDays.Validate(); err != nil {
				t.Fatalf("Validate() = %v", err)
			}
		})
	}

	invalid := []struct {
		name   string
		kind   ActiveDaysType
		custom []int
	}{
		{name: "unknown kind", kind: ActiveDaysType("SOMETIMES")},
		{name: "empty custom", kind: ActiveDaysCustom},
		{name: "custom zero", kind: ActiveDaysCustom, custom: []int{0}},
		{name: "custom eight", kind: ActiveDaysCustom, custom: []int{8}},
		{name: "custom duplicate", kind: ActiveDaysCustom, custom: []int{1, 1}},
		{name: "non custom with custom", kind: ActiveDaysEveryDay, custom: []int{1}},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewActiveDays(tt.kind, tt.custom)
			if !errors.Is(err, domain.ErrInvalidActiveDays) {
				t.Fatalf("err = %v, want ErrInvalidActiveDays", err)
			}
		})
	}

	var zero ActiveDays
	if err := zero.Validate(); !errors.Is(err, domain.ErrInvalidActiveDays) {
		t.Fatalf("zero ActiveDays should be invalid, got %v", err)
	}
}

func TestActiveDaysIsEligible(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		kind   ActiveDaysType
		custom []int
		date   string
		want   bool
	}{
		{name: "every day sunday", kind: ActiveDaysEveryDay, date: "2026-12-27", want: true},
		{name: "weekdays monday", kind: ActiveDaysWeekdays, date: "2026-12-21", want: true},
		{name: "weekdays friday", kind: ActiveDaysWeekdays, date: "2026-12-25", want: true},
		{name: "weekdays saturday", kind: ActiveDaysWeekdays, date: "2026-12-26", want: false},
		{name: "weekdays sunday", kind: ActiveDaysWeekdays, date: "2026-12-27", want: false},
		{name: "weekends saturday", kind: ActiveDaysWeekends, date: "2026-12-26", want: true},
		{name: "weekends sunday", kind: ActiveDaysWeekends, date: "2026-12-27", want: true},
		{name: "weekends monday", kind: ActiveDaysWeekends, date: "2026-12-21", want: false},
		{name: "custom monday", kind: ActiveDaysCustom, custom: []int{1, 3, 5}, date: "2026-12-21", want: true},
		{name: "custom tuesday", kind: ActiveDaysCustom, custom: []int{1, 3, 5}, date: "2026-12-22", want: false},
		{name: "custom wednesday", kind: ActiveDaysCustom, custom: []int{1, 3, 5}, date: "2026-12-23", want: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			activeDays, err := NewActiveDays(tt.kind, tt.custom)
			if err != nil {
				t.Fatalf("NewActiveDays: %v", err)
			}
			if got := activeDays.IsEligible(mustDate(t, tt.date)); got != tt.want {
				t.Fatalf("IsEligible(%s) = %v, want %v", tt.date, got, tt.want)
			}
		})
	}

	activeDays, _ := NewActiveDays(ActiveDaysEveryDay, nil)
	if activeDays.IsEligible(LocalDate{}) {
		t.Fatalf("zero date should not be eligible")
	}
	if (ActiveDays{}).IsEligible(mustDate(t, "2026-12-21")) {
		t.Fatalf("zero ActiveDays should not be eligible")
	}
}

func TestActiveDaysCountEligibleDays(t *testing.T) {
	t.Parallel()

	period, err := NewBudgetPeriod(mustDate(t, "2026-12-21"), mustDate(t, "2026-12-27"))
	if err != nil {
		t.Fatalf("NewBudgetPeriod: %v", err)
	}

	tests := []struct {
		name   string
		kind   ActiveDaysType
		custom []int
		want   int
	}{
		{name: "every day", kind: ActiveDaysEveryDay, want: 7},
		{name: "weekdays", kind: ActiveDaysWeekdays, want: 5},
		{name: "weekends", kind: ActiveDaysWeekends, want: 2},
		{name: "custom monday wednesday friday", kind: ActiveDaysCustom, custom: []int{1, 3, 5}, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			activeDays, err := NewActiveDays(tt.kind, tt.custom)
			if err != nil {
				t.Fatalf("NewActiveDays: %v", err)
			}
			if got := activeDays.CountEligibleDays(period); got != tt.want {
				t.Fatalf("CountEligibleDays() = %d, want %d", got, tt.want)
			}
		})
	}

	activeDays, _ := NewActiveDays(ActiveDaysEveryDay, nil)
	if got := activeDays.CountEligibleDays(BudgetPeriod{}); got != 0 {
		t.Fatalf("zero period count = %d, want 0", got)
	}
}

func TestActiveDaysCustomDaysReturnsCopy(t *testing.T) {
	t.Parallel()

	activeDays, err := NewActiveDays(ActiveDaysCustom, []int{5, 3, 1})
	if err != nil {
		t.Fatalf("NewActiveDays: %v", err)
	}
	got := activeDays.CustomDays()
	if !slices.Equal(got, []int{1, 3, 5}) {
		t.Fatalf("CustomDays() = %v, want [1 3 5]", got)
	}
	got[0] = 7
	if again := activeDays.CustomDays(); !slices.Equal(again, []int{1, 3, 5}) {
		t.Fatalf("CustomDays() mutated through returned slice: %v", again)
	}
}
