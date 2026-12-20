package progress

import (
	"errors"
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

func parseDates(t *testing.T, raws ...string) []value.LocalDate {
	t.Helper()
	dates := make([]value.LocalDate, 0, len(raws))
	for _, raw := range raws {
		dates = append(dates, mustDate(t, raw))
	}
	return dates
}

func makeBudget(t *testing.T, start, end string, kind value.ActiveDaysType) budget.Budget {
	t.Helper()
	period, err := value.NewBudgetPeriod(mustDate(t, start), mustDate(t, end))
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
		Amount:         100_000,
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: value.AllocationModeCarryForward,
		CreatedAt:      time.Date(2026, time.December, 20, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("budget.New: %v", err)
	}
	return b
}

func makeExpense(t *testing.T, budgetID uuid.UUID, occurredOn string) expense.Expense {
	t.Helper()
	item, err := expense.New(expense.NewInput{
		ID:         uuid.New(),
		BudgetID:   budgetID,
		Amount:     10_000,
		OccurredOn: mustDate(t, occurredOn),
		Category:   value.CategoryFood,
		CreatedAt:  time.Date(2026, time.December, 21, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("expense.New: %v", err)
	}
	return item
}

func badgeEarned(t *testing.T, p *Progress, code BadgeCode) bool {
	t.Helper()
	for _, badge := range p.Badges {
		if badge.Code == code {
			return badge.Earned
		}
	}
	t.Fatalf("badge %q not found", code)
	return false
}

func TestCalculateProgressWithoutBudget(t *testing.T) {
	t.Parallel()

	got, err := CalculateProgress(Input{ReferenceDate: mustDate(t, "2026-12-23")})
	if err != nil {
		t.Fatalf("CalculateProgress: %v", err)
	}
	if !got.Week.StartDate.IsEqual(mustDate(t, "2026-12-21")) || !got.Week.EndDate.IsEqual(mustDate(t, "2026-12-27")) {
		t.Fatalf("week bounds mismatch: %s..%s", got.Week.StartDate, got.Week.EndDate)
	}
	if len(got.Week.Days) != 7 {
		t.Fatalf("len(Week.Days) = %d, want 7", len(got.Week.Days))
	}
	if !got.Week.Days[0].Date.IsEqual(mustDate(t, "2026-12-21")) || !got.Week.Days[6].Date.IsEqual(mustDate(t, "2026-12-27")) {
		t.Fatalf("week day bounds mismatch: %s..%s", got.Week.Days[0].Date, got.Week.Days[6].Date)
	}
	if got.Week.Applicable || got.Week.Achieved || got.Week.TargetDays != 0 || got.Week.ClosedCount != 0 || got.Week.EligibleDays != 0 {
		t.Fatalf("week should be inactive: %+v", got.Week)
	}
	if got.CurrentWeeklyStreak != 0 || got.LongestWeeklyStreak != 0 {
		t.Fatalf("streak should be zero: %+v", got)
	}
	if !got.LastClosureDate.IsZero() || got.TotalClosedDays != 0 || got.TotalNoSpendDays != 0 {
		t.Fatalf("closure counters should be zero: %+v", got)
	}
	if got.HasActiveBudget {
		t.Fatalf("HasActiveBudget = true, want false")
	}
	if len(got.Badges) != len(badgeOrder) {
		t.Fatalf("len(Badges) = %d, want %d", len(got.Badges), len(badgeOrder))
	}
	for _, badge := range got.Badges {
		if badge.Earned {
			t.Fatalf("badge %q should not be earned: %+v", badge.Code, got.Badges)
		}
	}
}

func TestWeekendOnlyTargetAndAchievement(t *testing.T) {
	t.Parallel()

	b := makeBudget(t, "2026-12-21", "2026-12-27", value.ActiveDaysWeekends)
	got, err := CalculateProgress(Input{
		ReferenceDate: mustDate(t, "2026-12-27"),
		ClosureDates:  parseDates(t, "2026-12-26", "2026-12-27"),
		Budgets:       []budget.Budget{b},
	})
	if err != nil {
		t.Fatalf("CalculateProgress: %v", err)
	}
	if !got.Week.Applicable || got.Week.EligibleDays != 2 || got.Week.TargetDays != 2 {
		t.Fatalf("week target mismatch: %+v", got.Week)
	}
	if got.Week.ClosedCount != 2 || !got.Week.Achieved {
		t.Fatalf("week should be achieved: %+v", got.Week)
	}
	for i, day := range got.Week.Days {
		wantEligible := i >= 5
		if day.IsEligible != wantEligible {
			t.Fatalf("day %s eligible = %v, want %v", day.Date, day.IsEligible, wantEligible)
		}
		wantClosed := i == 5 || i == 6
		if day.Closed != wantClosed {
			t.Fatalf("day %s closed = %v, want %v", day.Date, day.Closed, wantClosed)
		}
	}
	if got.CurrentWeeklyStreak != 1 || got.LongestWeeklyStreak != 1 {
		t.Fatalf("streak = %d/%d, want 1/1", got.CurrentWeeklyStreak, got.LongestWeeklyStreak)
	}
	if got.TotalClosedDays != 2 || got.TotalNoSpendDays != 2 {
		t.Fatalf("closure counters = %d/%d, want 2/2", got.TotalClosedDays, got.TotalNoSpendDays)
	}
	if !got.LastClosureDate.IsEqual(mustDate(t, "2026-12-27")) {
		t.Fatalf("LastClosureDate = %s, want 2026-12-27", got.LastClosureDate)
	}
	if !badgeEarned(t, got, BadgeFirstClosure) || !badgeEarned(t, got, BadgeRhythmWeek) {
		t.Fatalf("expected first_closure and rhythm_week earned: %+v", got.Badges)
	}
	if badgeEarned(t, got, BadgeStreak3) || badgeEarned(t, got, BadgeStreak8) || badgeEarned(t, got, BadgeClosed50) {
		t.Fatalf("unexpected higher badges earned: %+v", got.Badges)
	}
}

func TestWeekdaysTargetCappedAtFive(t *testing.T) {
	t.Parallel()

	b := makeBudget(t, "2026-12-21", "2026-12-27", value.ActiveDaysWeekdays)
	tests := []struct {
		name         string
		closures     []string
		wantAchieved bool
	}{
		{name: "five closures achieved", closures: []string{"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25"}, wantAchieved: true},
		{name: "four closures not achieved", closures: []string{"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24"}, wantAchieved: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CalculateProgress(Input{
				ReferenceDate: mustDate(t, "2026-12-27"),
				ClosureDates:  parseDates(t, tt.closures...),
				Budgets:       []budget.Budget{b},
			})
			if err != nil {
				t.Fatalf("CalculateProgress: %v", err)
			}
			if got.Week.EligibleDays != 5 || got.Week.TargetDays != 5 {
				t.Fatalf("eligible/target = %d/%d, want 5/5", got.Week.EligibleDays, got.Week.TargetDays)
			}
			if got.Week.ClosedCount != len(tt.closures) || got.Week.Achieved != tt.wantAchieved {
				t.Fatalf("closed/achieved = %d/%v, want %d/%v", got.Week.ClosedCount, got.Week.Achieved, len(tt.closures), tt.wantAchieved)
			}
		})
	}
}

func TestStreakRules(t *testing.T) {
	t.Parallel()

	t.Run("current week in progress does not break streak", func(t *testing.T) {
		t.Parallel()
		b := makeBudget(t, "2026-12-21", "2027-01-03", value.ActiveDaysWeekdays)
		got, err := CalculateProgress(Input{
			ReferenceDate: mustDate(t, "2026-12-30"),
			ClosureDates:  parseDates(t, "2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25"),
			Budgets:       []budget.Budget{b},
		})
		if err != nil {
			t.Fatalf("CalculateProgress: %v", err)
		}
		if got.Week.Achieved {
			t.Fatalf("current week should not be achieved yet: %+v", got.Week)
		}
		if got.CurrentWeeklyStreak != 1 || got.LongestWeeklyStreak != 1 {
			t.Fatalf("streak = %d/%d, want 1/1", got.CurrentWeeklyStreak, got.LongestWeeklyStreak)
		}
		if !badgeEarned(t, got, BadgeRhythmWeek) {
			t.Fatalf("rhythm_week should be earned from previous week")
		}
	})

	t.Run("non applicable gap does not break streak", func(t *testing.T) {
		t.Parallel()
		first := makeBudget(t, "2026-12-21", "2026-12-27", value.ActiveDaysWeekdays)
		second := makeBudget(t, "2027-01-11", "2027-01-17", value.ActiveDaysWeekdays)
		closures := parseDates(
			t,
			"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25",
			"2027-01-11", "2027-01-12", "2027-01-13", "2027-01-14", "2027-01-15",
		)
		got, err := CalculateProgress(Input{
			ReferenceDate: mustDate(t, "2027-01-17"),
			ClosureDates:  closures,
			Budgets:       []budget.Budget{first, second},
		})
		if err != nil {
			t.Fatalf("CalculateProgress: %v", err)
		}
		if got.CurrentWeeklyStreak != 2 || got.LongestWeeklyStreak != 2 {
			t.Fatalf("streak = %d/%d, want 2/2", got.CurrentWeeklyStreak, got.LongestWeeklyStreak)
		}
	})

	t.Run("past missed week resets streak", func(t *testing.T) {
		t.Parallel()
		b := makeBudget(t, "2026-12-21", "2027-01-03", value.ActiveDaysWeekdays)
		got, err := CalculateProgress(Input{
			ReferenceDate: mustDate(t, "2027-01-04"),
			ClosureDates:  parseDates(t, "2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25"),
			Budgets:       []budget.Budget{b},
		})
		if err != nil {
			t.Fatalf("CalculateProgress: %v", err)
		}
		if got.Week.Applicable {
			t.Fatalf("current week should not be applicable: %+v", got.Week)
		}
		if got.CurrentWeeklyStreak != 0 || got.LongestWeeklyStreak != 1 {
			t.Fatalf("streak = %d/%d, want 0/1", got.CurrentWeeklyStreak, got.LongestWeeklyStreak)
		}
		if !badgeEarned(t, got, BadgeRhythmWeek) {
			t.Fatalf("rhythm_week should remain earned from earlier achieved week")
		}
	})
}

func TestClosureFutureIgnoredAndNoSpendCounters(t *testing.T) {
	t.Parallel()

	b := makeBudget(t, "2026-12-21", "2026-12-27", value.ActiveDaysEveryDay)
	got, err := CalculateProgress(Input{
		ReferenceDate: mustDate(t, "2026-12-24"),
		ClosureDates: parseDates(
			t,
			"2026-12-21",
			"2026-12-21",
			"2026-12-22",
			"2026-12-24",
			"2026-12-25",
			"2027-01-01",
		),
		Budgets:  []budget.Budget{b},
		Expenses: []expense.Expense{makeExpense(t, b.ID(), "2026-12-21")},
	})
	if err != nil {
		t.Fatalf("CalculateProgress: %v", err)
	}
	if got.TotalClosedDays != 3 || got.TotalNoSpendDays != 2 {
		t.Fatalf("counters = %d/%d, want 3/2", got.TotalClosedDays, got.TotalNoSpendDays)
	}
	if !got.LastClosureDate.IsEqual(mustDate(t, "2026-12-24")) {
		t.Fatalf("LastClosureDate = %s, want 2026-12-24", got.LastClosureDate)
	}
	if got.Week.ClosedCount != 3 {
		t.Fatalf("ClosedCount = %d, want 3", got.Week.ClosedCount)
	}
	for _, day := range got.Week.Days {
		if day.Date.IsEqual(mustDate(t, "2026-12-25")) && day.Closed {
			t.Fatalf("future closure 2026-12-25 should be ignored")
		}
		if day.Date.IsEqual(mustDate(t, "2026-12-21")) && !day.HasExpense {
			t.Fatalf("2026-12-21 should have expense")
		}
	}
	if got.Week.TargetDays != 5 || got.Week.Achieved {
		t.Fatalf("week target/achieved mismatch: %+v", got.Week)
	}
}

func TestBadgesEightWeekStreakAndClosed50(t *testing.T) {
	t.Parallel()

	start := mustDate(t, "2026-12-21")
	end := mustDate(t, "2027-02-14")
	period, err := value.NewBudgetPeriod(start, end)
	if err != nil {
		t.Fatalf("NewBudgetPeriod: %v", err)
	}
	activeDays, err := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
	if err != nil {
		t.Fatalf("NewActiveDays: %v", err)
	}
	b, err := budget.New(budget.NewInput{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		Name:           "Anggaran Dua Bulan",
		Amount:         1_000_000,
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: value.AllocationModeCarryForward,
		CreatedAt:      time.Date(2026, time.December, 20, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("budget.New: %v", err)
	}

	closures := make([]value.LocalDate, 0, period.Days())
	for date := start; !date.After(end); date = date.AddDays(1) {
		closures = append(closures, date)
	}
	if len(closures) != 56 {
		t.Fatalf("len(closures) = %d, want 56", len(closures))
	}

	got, err := CalculateProgress(Input{
		ReferenceDate: end,
		ClosureDates:  closures,
		Budgets:       []budget.Budget{b},
	})
	if err != nil {
		t.Fatalf("CalculateProgress: %v", err)
	}
	if got.TotalClosedDays != 56 || got.TotalNoSpendDays != 56 {
		t.Fatalf("counters = %d/%d, want 56/56", got.TotalClosedDays, got.TotalNoSpendDays)
	}
	if got.CurrentWeeklyStreak != 8 || got.LongestWeeklyStreak != 8 {
		t.Fatalf("streak = %d/%d, want 8/8", got.CurrentWeeklyStreak, got.LongestWeeklyStreak)
	}
	for _, code := range badgeOrder {
		if !badgeEarned(t, got, code) {
			t.Fatalf("badge %q should be earned: %+v", code, got.Badges)
		}
	}
	if got.Week.ClosedCount != 7 || got.Week.TargetDays != 5 || !got.Week.Achieved {
		t.Fatalf("final week mismatch: %+v", got.Week)
	}
}

func TestWeekBoundariesAcrossYearAndLeap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		reference string
		wantStart string
		wantEnd   string
	}{
		{name: "year boundary", reference: "2027-01-01", wantStart: "2026-12-28", wantEnd: "2027-01-03"},
		{name: "leap day", reference: "2024-02-29", wantStart: "2024-02-26", wantEnd: "2024-03-03"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CalculateProgress(Input{ReferenceDate: mustDate(t, tt.reference)})
			if err != nil {
				t.Fatalf("CalculateProgress: %v", err)
			}
			if !got.Week.StartDate.IsEqual(mustDate(t, tt.wantStart)) || !got.Week.EndDate.IsEqual(mustDate(t, tt.wantEnd)) {
				t.Fatalf("week = %s..%s, want %s..%s", got.Week.StartDate, got.Week.EndDate, tt.wantStart, tt.wantEnd)
			}
			if !got.Week.Days[0].Date.IsEqual(mustDate(t, tt.wantStart)) || !got.Week.Days[6].Date.IsEqual(mustDate(t, tt.wantEnd)) {
				t.Fatalf("Days bounds mismatch: %+v", got.Week.Days)
			}
		})
	}
}

func TestHasActiveBudget(t *testing.T) {
	t.Parallel()

	b := makeBudget(t, "2026-12-21", "2026-12-27", value.ActiveDaysEveryDay)
	open, err := CalculateProgress(Input{ReferenceDate: mustDate(t, "2026-12-23"), Budgets: []budget.Budget{b}})
	if err != nil {
		t.Fatalf("open progress: %v", err)
	}
	if !open.HasActiveBudget {
		t.Fatalf("HasActiveBudget = false, want true for open budget in period")
	}

	outside, err := CalculateProgress(Input{ReferenceDate: mustDate(t, "2026-12-28"), Budgets: []budget.Budget{b}})
	if err != nil {
		t.Fatalf("outside progress: %v", err)
	}
	if outside.HasActiveBudget {
		t.Fatalf("HasActiveBudget = true, want false outside period")
	}

	closedBudget := b
	if err := closedBudget.Close(time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Close: %v", err)
	}
	closed, err := CalculateProgress(Input{ReferenceDate: mustDate(t, "2026-12-23"), Budgets: []budget.Budget{closedBudget}})
	if err != nil {
		t.Fatalf("closed progress: %v", err)
	}
	if closed.HasActiveBudget {
		t.Fatalf("HasActiveBudget = true, want false for closed budget")
	}
}

func TestCanCloseDate(t *testing.T) {
	t.Parallel()

	reference := mustDate(t, "2026-12-24")
	tests := []struct {
		name     string
		closure  string
		refer    string
		expected bool
	}{
		{name: "today", closure: "2026-12-24", refer: "2026-12-24", expected: true},
		{name: "seven days back", closure: "2026-12-17", refer: "2026-12-24", expected: true},
		{name: "eight days back", closure: "2026-12-16", refer: "2026-12-24", expected: false},
		{name: "tomorrow", closure: "2026-12-25", refer: "2026-12-24", expected: false},
		{name: "zero closure", closure: "", refer: "2026-12-24", expected: false},
		{name: "zero reference", closure: "2026-12-24", refer: "", expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var closureDate value.LocalDate
			if tt.closure != "" {
				closureDate = mustDate(t, tt.closure)
			}
			var refDate value.LocalDate
			if tt.refer != "" {
				refDate = mustDate(t, tt.refer)
			}
			if got := CanCloseDate(closureDate, refDate); got != tt.expected {
				t.Fatalf("CanCloseDate = %v, want %v", got, tt.expected)
			}
		})
	}
	if !CanCloseDate(reference, reference) {
		t.Fatalf("sanity reference should be closable")
	}
}

func TestCalculateProgressValidation(t *testing.T) {
	t.Parallel()

	validRef := mustDate(t, "2026-12-23")
	tests := []struct {
		name      string
		input     Input
		wantError error
	}{
		{
			name:      "zero reference date",
			input:     Input{},
			wantError: domain.ErrInvalidReferenceDate,
		},
		{
			name:      "zero closure date",
			input:     Input{ReferenceDate: validRef, ClosureDates: []value.LocalDate{{}}},
			wantError: domain.ErrInvalidClosureDate,
		},
		{
			name: "zero budget",
			input: Input{
				ReferenceDate: validRef,
				Budgets:       []budget.Budget{{}},
			},
			wantError: domain.ErrInvalidBudgetAmount,
		},
		{
			name: "zero expense",
			input: Input{
				ReferenceDate: validRef,
				Expenses:      []expense.Expense{{}},
			},
			wantError: domain.ErrInvalidExpenseAmount,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := CalculateProgress(tt.input)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("err = %v, want %v", err, tt.wantError)
			}
		})
	}
}
