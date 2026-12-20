package planned

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

type failer interface {
	Fatalf(format string, args ...any)
}

func mustDate(t failer, raw string) value.LocalDate {
	date, err := value.ParseLocalDate(raw)
	if err != nil {
		t.Fatalf("ParseLocalDate(%q): %v", raw, err)
	}
	return date
}

func mustSchedule(t failer, frequency Frequency, interval int, start string, end string) Schedule {
	var endDate value.LocalDate
	if end != "" {
		endDate = mustDate(t, end)
	}
	schedule, err := NewSchedule(ScheduleInput{
		Frequency: frequency,
		Interval:  interval,
		StartDate: mustDate(t, start),
		EndDate:   endDate,
	})
	if err != nil {
		t.Fatalf("NewSchedule: %v", err)
	}
	return schedule
}

func dateStrings(dates []value.LocalDate) []string {
	out := make([]string, 0, len(dates))
	for _, date := range dates {
		out = append(out, date.String())
	}
	return out
}

func TestOccurrenceDatesTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		frequency Frequency
		interval  int
		start     string
		end       string
		from      string
		to        string
		want      []string
	}{
		{
			name: "fixed single occurrence", frequency: FrequencyFixed, interval: 1,
			start: "2026-01-10", from: "2026-01-01", to: "2026-02-01",
			want: []string{"2026-01-10"},
		},
		{
			name: "fixed outside range", frequency: FrequencyFixed, interval: 1,
			start: "2026-02-10", from: "2026-01-01", to: "2026-02-01",
			want: []string{},
		},
		{
			name: "fixed after end date excluded", frequency: FrequencyFixed, interval: 1,
			start: "2026-02-10", end: "2026-02-20", from: "2026-03-01", to: "2026-04-01",
			want: []string{},
		},
		{
			name: "weekly every two weeks", frequency: FrequencyWeekly, interval: 2,
			start: "2026-01-07", from: "2026-01-01", to: "2026-02-05",
			want: []string{"2026-01-07", "2026-01-21", "2026-02-04"},
		},
		{
			name: "weekly starts from range later without skipping", frequency: FrequencyWeekly, interval: 1,
			start: "2026-01-01", from: "2026-01-15", to: "2026-01-25",
			want: []string{"2026-01-15", "2026-01-22"},
		},
		{
			name: "monthly day 31 clamped across short months", frequency: FrequencyMonthly, interval: 1,
			start: "2026-01-31", from: "2026-01-01", to: "2026-05-01",
			want: []string{"2026-01-31", "2026-02-28", "2026-03-31", "2026-04-30"},
		},
		{
			name: "monthly range starts mid-sequence", frequency: FrequencyMonthly, interval: 1,
			start: "2026-01-31", from: "2026-03-01", to: "2026-04-30",
			want: []string{"2026-03-31", "2026-04-30"},
		},
		{
			name: "monthly interval two on day 31", frequency: FrequencyMonthly, interval: 2,
			start: "2026-01-31", from: "2026-01-01", to: "2026-06-05",
			want: []string{"2026-01-31", "2026-03-31", "2026-05-31"},
		},
		{
			name: "monthly leap year feb 29", frequency: FrequencyMonthly, interval: 1,
			start: "2024-01-31", from: "2024-02-01", to: "2024-03-01",
			want: []string{"2024-02-29"},
		},
		{
			name: "monthly non leap year feb 28", frequency: FrequencyMonthly, interval: 1,
			start: "2026-01-31", from: "2026-02-01", to: "2026-02-28",
			want: []string{"2026-02-28"},
		},
		{
			name: "yearly leap day clamped", frequency: FrequencyYearly, interval: 1,
			start: "2024-02-29", from: "2024-01-01", to: "2028-12-31",
			want: []string{"2024-02-29", "2025-02-28", "2026-02-28", "2027-02-28", "2028-02-29"},
		},
		{
			name: "yearly interval two from range later", frequency: FrequencyYearly, interval: 2,
			start: "2024-02-29", from: "2025-01-01", to: "2029-01-01",
			want: []string{"2026-02-28", "2028-02-29"},
		},
		{
			name: "weekly end date cuts occurrences", frequency: FrequencyWeekly, interval: 1,
			start: "2026-01-01", end: "2026-01-15", from: "2026-01-01", to: "2026-02-01",
			want: []string{"2026-01-01", "2026-01-08", "2026-01-15"},
		},
		{
			name: "invalid range returns empty", frequency: FrequencyMonthly, interval: 1,
			start: "2026-01-31", from: "2026-03-01", to: "2026-02-01",
			want: []string{},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			schedule := mustSchedule(t, tc.frequency, tc.interval, tc.start, tc.end)
			got := OccurrenceDates(schedule, mustDate(t, tc.from), mustDate(t, tc.to))
			if !reflect.DeepEqual(dateStrings(got), tc.want) {
				t.Fatalf("OccurrenceDates() = %v, want %v", dateStrings(got), tc.want)
			}
			again := OccurrenceDates(schedule, mustDate(t, tc.from), mustDate(t, tc.to))
			if !reflect.DeepEqual(got, again) {
				t.Fatalf("OccurrenceDates tidak deterministik: %v vs %v", got, again)
			}
		})
	}
}

func TestScheduleAndItemValidation(t *testing.T) {
	t.Parallel()
	if _, err := NewSchedule(ScheduleInput{
		Frequency: FrequencyFixed, Interval: 2,
		StartDate: mustDate(t, "2026-01-01"),
	}); err == nil {
		t.Fatal("FIXED dengan interval 2 harus ditolak")
	}
	if _, err := NewSchedule(ScheduleInput{
		Frequency: FrequencyWeekly, Interval: 1,
		StartDate: mustDate(t, "2026-02-01"), EndDate: mustDate(t, "2026-01-01"),
	}); err == nil {
		t.Fatal("endDate sebelum startDate harus ditolak")
	}
	schedule := mustSchedule(t, FrequencyMonthly, 1, "2026-01-31", "")
	base := ItemInput{
		ID: uuid.New(), UserID: uuid.New(), BudgetID: uuid.New(),
		Direction: DirectionExpense, Name: "Listrik", Amount: 250_000,
		Category: value.CategoryBills, Schedule: schedule, CreatedAt: time.Now().UTC(),
	}
	if _, err := NewItem(base); err != nil {
		t.Fatalf("NewItem valid: %v", err)
	}
	invalid := []ItemInput{
		func() ItemInput { x := base; x.Direction = "other"; return x }(),
		func() ItemInput { x := base; x.BudgetID = uuid.Nil; return x }(),
		func() ItemInput { x := base; x.Name = "   "; return x }(),
		func() ItemInput { x := base; x.Amount = 0; return x }(),
		func() ItemInput { x := base; x.Amount = value.MaxMoney + 1; return x }(),
		func() ItemInput { x := base; x.Category = "Unknown"; return x }(),
		func() ItemInput { x := base; x.Note = string(make([]rune, MaxNoteLength+1)); return x }(),
	}
	for i, input := range invalid {
		if _, err := NewItem(input); err == nil {
			t.Fatalf("invalid case %d seharusnya ditolak", i)
		}
	}
	incomeInput := base
	incomeInput.Direction = DirectionIncome
	incomeInput.BudgetID = uuid.Nil
	incomeInput.Category = "Unknown"
	income, err := NewItem(incomeInput)
	if err != nil {
		t.Fatalf("income valid: %v", err)
	}
	if income.Category() != value.CategoryOther {
		t.Fatalf("kategori income harus fallback Other, got %q", income.Category())
	}
}

func TestStatusAndCommitmentReserve(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	budgetID := uuid.New()
	schedule := mustSchedule(t, FrequencyMonthly, 1, "2026-01-31", "")
	expenseItem, err := NewItem(ItemInput{
		ID: uuid.New(), UserID: uuid.New(), BudgetID: budgetID,
		Direction: DirectionExpense, Name: "Internet", Amount: 50_000,
		Category: value.CategoryBills, Schedule: schedule, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("NewItem expense: %v", err)
	}
	incomeItem, err := NewItem(ItemInput{
		ID: uuid.New(), UserID: expenseItem.UserID(),
		Direction: DirectionIncome, Name: "Gaji", Amount: 9_000_000,
		Category: value.CategoryOther, Schedule: schedule, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("NewItem income: %v", err)
	}
	paid, err := NewException(ExceptionInput{
		ID: uuid.New(), PlannedItemID: expenseItem.ID(),
		OccurrenceDate: mustDate(t, "2026-02-28"),
		Status:         ExceptionStatusPaid, ExpenseID: uuid.New(), CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("NewException paid: %v", err)
	}
	skipped, err := NewException(ExceptionInput{
		ID: uuid.New(), PlannedItemID: expenseItem.ID(),
		OccurrenceDate: mustDate(t, "2026-03-31"),
		Status:         ExceptionStatusSkipped, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("NewException skipped: %v", err)
	}
	if _, err := NewException(ExceptionInput{
		ID: uuid.New(), PlannedItemID: expenseItem.ID(),
		OccurrenceDate: mustDate(t, "2026-02-28"),
		Status:         ExceptionStatusPaid, CreatedAt: now,
	}); err == nil {
		t.Fatal("paid tanpa expense harus ditolak")
	}

	items := []Item{expenseItem, incomeItem}
	exceptions := []Exception{paid, skipped}
	periodStart, periodEnd := mustDate(t, "2026-01-31"), mustDate(t, "2026-03-31")
	got := ComputeReserve(budgetID, periodStart, periodEnd, items, exceptions)
	if got != 50_000 {
		t.Fatalf("reserve = %d, want 50000 (hanya Jan 31 yang belum dibayar/dilewati)", got)
	}
	if got := ComputeReserve(budgetID, mustDate(t, "2026-02-01"), periodEnd, items, exceptions); got != 0 {
		t.Fatalf("reserve Feb-March = %d, want 0", got)
	}
	if got := ComputeReserve(uuid.New(), periodStart, periodEnd, items, exceptions); got != 0 {
		t.Fatalf("reserve budget lain = %d, want 0", got)
	}

	reference := mustDate(t, "2026-03-01")
	if status := StatusForOccurrence(expenseItem, &paid, paid.OccurrenceDate(), reference); status != OccurrenceStatusPaid {
		t.Fatalf("status paid = %q", status)
	}
	if status := StatusForOccurrence(expenseItem, &skipped, skipped.OccurrenceDate(), reference); status != OccurrenceStatusSkipped {
		t.Fatalf("status skipped = %q", status)
	}
	if status := StatusForOccurrence(expenseItem, nil, mustDate(t, "2026-02-28"), reference); status != OccurrenceStatusOverdue {
		t.Fatalf("status overdue = %q", status)
	}
	if status := StatusForOccurrence(expenseItem, nil, mustDate(t, "2026-03-31"), reference); status != OccurrenceStatusPlanned {
		t.Fatalf("status planned = %q", status)
	}
	if status := StatusForOccurrence(incomeItem, nil, mustDate(t, "2026-01-31"), reference); status != OccurrenceStatusPlanned {
		t.Fatalf("status income = %q", status)
	}
}

func TestOccurrenceDatesProperties(t *testing.T) {
	t.Parallel()
	frequencies := []Frequency{FrequencyFixed, FrequencyWeekly, FrequencyMonthly, FrequencyYearly}
	rapid.Check(t, func(t *rapid.T) {
		frequency := rapid.SampledFrom(frequencies).Draw(t, "frequency")
		interval := 1
		if frequency != FrequencyFixed {
			interval = rapid.IntRange(1, 12).Draw(t, "interval")
		}
		startOffset := rapid.IntRange(0, 3650).Draw(t, "startOffset")
		start := mustDate(t, "2020-01-01").AddDays(startOffset)
		scheduleInput := ScheduleInput{Frequency: frequency, Interval: interval, StartDate: start}
		if rapid.Bool().Draw(t, "hasEnd") {
			scheduleInput.EndDate = start.AddDays(rapid.IntRange(0, 800).Draw(t, "endOffset"))
		}
		schedule, err := NewSchedule(scheduleInput)
		if err != nil {
			t.Fatalf("NewSchedule: %v", err)
		}
		from := start.AddDays(rapid.IntRange(-30, 30).Draw(t, "fromOffset"))
		to := from.AddDays(rapid.IntRange(0, 400).Draw(t, "span"))
		if to.Before(from) {
			to = from
		}
		dates := OccurrenceDates(schedule, from, to)
		again := OccurrenceDates(schedule, from, to)
		if !reflect.DeepEqual(dates, again) {
			t.Fatalf("tidak deterministik: %v vs %v", dates, again)
		}
		for i, date := range dates {
			if date.Before(start) || date.Before(from) || date.After(to) {
				t.Fatalf("tanggal %s di luar batas", date)
			}
			if schedule.HasEndDate() && date.After(schedule.EndDate()) {
				t.Fatalf("tanggal %s melewati endDate", date)
			}
			if i > 0 && !dates[i-1].Before(date) {
				t.Fatalf("tanggal tidak naik ketat: %v", dateStrings(dates))
			}
		}
		if frequency == FrequencyFixed && len(dates) > 1 {
			t.Fatalf("FIXED menghasilkan lebih dari satu occurrence: %v", dateStrings(dates))
		}
	})
}

func TestNewExceptionValidationErrorWrapping(t *testing.T) {
	t.Parallel()
	_, err := NewException(ExceptionInput{
		ID: uuid.New(), PlannedItemID: uuid.New(),
		OccurrenceDate: mustDate(t, "2026-01-01"),
		Status:         ExceptionStatusSkipped, ExpenseID: uuid.New(), CreatedAt: time.Now().UTC(),
	})
	if err == nil || !errorsIs(err, domain.ErrInvalidOccurrenceException) {
		t.Fatalf("error = %v, want ErrInvalidOccurrenceException", err)
	}
}

func errorsIs(err, target error) bool {
	for err != nil {
		if err == target {
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
