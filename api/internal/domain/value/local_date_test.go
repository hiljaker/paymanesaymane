package value

import (
	"errors"
	"testing"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

func mustDate(t *testing.T, raw string) LocalDate {
	t.Helper()
	date, err := ParseLocalDate(raw)
	if err != nil {
		t.Fatalf("ParseLocalDate(%q): %v", raw, err)
	}
	return date
}

func TestParseLocalDate(t *testing.T) {
	t.Parallel()

	valid := []struct {
		raw       string
		wantYear  int
		wantMonth time.Month
		wantDay   int
	}{
		{raw: "2024-02-29", wantYear: 2024, wantMonth: time.February, wantDay: 29},
		{raw: "2026-12-21", wantYear: 2026, wantMonth: time.December, wantDay: 21},
		{raw: "0001-01-01", wantYear: 1, wantMonth: time.January, wantDay: 1},
		{raw: "9999-12-31", wantYear: 9999, wantMonth: time.December, wantDay: 31},
	}
	for _, tt := range valid {
		t.Run("valid "+tt.raw, func(t *testing.T) {
			t.Parallel()
			got, err := ParseLocalDate(tt.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Year() != tt.wantYear || got.Month() != tt.wantMonth || got.Day() != tt.wantDay {
				t.Fatalf("got %04d-%02d-%02d", got.Year(), got.Month(), got.Day())
			}
			if got.String() != tt.raw {
				t.Fatalf("String() = %q, want %q", got.String(), tt.raw)
			}
		})
	}

	invalid := []string{
		"",
		"2023-02-29",
		"2026-02-30",
		"2026-13-01",
		"2026-00-10",
		"2026-1-01",
		"2026-01-01T00:00:00",
		"abcd-ef-gh",
		"0000-01-01",
	}
	for _, raw := range invalid {
		t.Run("invalid "+raw, func(t *testing.T) {
			t.Parallel()
			_, err := ParseLocalDate(raw)
			if !errors.Is(err, domain.ErrInvalidLocalDate) {
				t.Fatalf("err = %v, want ErrInvalidLocalDate", err)
			}
		})
	}
}

func TestNewLocalDate(t *testing.T) {
	t.Parallel()

	got, err := NewLocalDate(2024, time.February, 29)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.String() != "2024-02-29" {
		t.Fatalf("String() = %q", got.String())
	}

	invalid := []struct {
		name  string
		year  int
		month time.Month
		day   int
	}{
		{name: "year zero", year: 0, month: time.January, day: 1},
		{name: "year too large", year: 10_000, month: time.January, day: 1},
		{name: "month zero", year: 2026, month: 0, day: 1},
		{name: "month too large", year: 2026, month: time.Month(13), day: 1},
		{name: "day zero", year: 2026, month: time.January, day: 0},
		{name: "day too large", year: 2026, month: time.January, day: 32},
		{name: "non-leap february", year: 2023, month: time.February, day: 29},
		{name: "april 31", year: 2026, month: time.April, day: 31},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewLocalDate(tt.year, tt.month, tt.day)
			if !errors.Is(err, domain.ErrInvalidLocalDate) {
				t.Fatalf("err = %v, want ErrInvalidLocalDate", err)
			}
		})
	}
}

func TestLocalDateAddDaysAndCompare(t *testing.T) {
	t.Parallel()

	date := mustDate(t, "2024-02-28")
	if got := date.AddDays(1).String(); got != "2024-02-29" {
		t.Fatalf("leap day = %q", got)
	}
	if got := date.AddDays(2).String(); got != "2024-03-01" {
		t.Fatalf("after leap day = %q", got)
	}
	if got := mustDate(t, "2026-12-31").AddDays(1).String(); got != "2027-01-01" {
		t.Fatalf("year boundary = %q", got)
	}
	if got := (LocalDate{}).AddDays(3); !got.IsZero() {
		t.Fatalf("zero date AddDays should stay zero, got %q", got.String())
	}

	before := mustDate(t, "2026-12-20")
	after := mustDate(t, "2026-12-21")
	if !before.Before(after) || before.After(after) || before.IsEqual(after) {
		t.Fatalf("before/after comparison mismatch")
	}
	if !before.IsEqual(before) {
		t.Fatalf("date should equal itself")
	}
}

func TestLocalDateWeekdayAndDaysInclusive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw      string
		weekday  time.Weekday
		isoDay   int
		daysNext int
	}{
		{raw: "2026-12-21", weekday: time.Monday, isoDay: 1},
		{raw: "2026-12-26", weekday: time.Saturday, isoDay: 6},
		{raw: "2026-12-27", weekday: time.Sunday, isoDay: 7},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()
			date := mustDate(t, tt.raw)
			if date.Weekday() != tt.weekday {
				t.Fatalf("Weekday() = %v, want %v", date.Weekday(), tt.weekday)
			}
			if date.ISOWeekday() != tt.isoDay {
				t.Fatalf("ISOWeekday() = %d, want %d", date.ISOWeekday(), tt.isoDay)
			}
		})
	}

	if got := (LocalDate{}).ISOWeekday(); got != 0 {
		t.Fatalf("zero ISOWeekday = %d, want 0", got)
	}
	if got := mustDate(t, "2024-01-01").DaysInclusive(mustDate(t, "2024-12-31")); got != 366 {
		t.Fatalf("leap year days = %d, want 366", got)
	}
	if got := mustDate(t, "2026-12-21").DaysInclusive(mustDate(t, "2026-12-21")); got != 1 {
		t.Fatalf("single day span = %d, want 1", got)
	}
	if got := (LocalDate{}).DaysInclusive(mustDate(t, "2026-12-21")); got != 0 {
		t.Fatalf("zero span = %d, want 0", got)
	}
	if (LocalDate{}).String() != "" {
		t.Fatalf("zero String should be empty")
	}
}
