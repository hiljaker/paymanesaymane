package goal

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

type failer interface {
	Fatalf(format string, args ...any)
}

func testDate(t failer, raw string) value.LocalDate {
	date, err := value.ParseLocalDate(raw)
	if err != nil {
		t.Fatalf("ParseLocalDate(%q): %v", raw, err)
	}
	return date
}

func testGoal(t failer, target int64, targetDate string, contribution int64, budgetID uuid.UUID) Goal {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	item, err := New(GoalInput{
		ID: uuid.New(), UserID: uuid.New(), Name: "Dana Darurat",
		TargetAmount: value.Money(target), TargetDate: testDate(t, targetDate),
		ContributionPerPeriod: value.Money(contribution), BudgetID: budgetID,
		Status: StatusActive, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("New goal: %v", err)
	}
	return item
}

func testContribution(t failer, goalID, userID uuid.UUID, amount int64, occurredOn string) Contribution {
	item, err := NewContribution(ContributionInput{
		ID: uuid.New(), GoalID: goalID, UserID: userID, Amount: value.Money(amount),
		OccurredOn: testDate(t, occurredOn), CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("NewContribution: %v", err)
	}
	return item
}

func TestProgressCalculations(t *testing.T) {
	t.Parallel()
	goal := testGoal(t, 1_000_000, "2026-12-31", 0, uuid.Nil)
	contributions := []Contribution{
		testContribution(t, goal.ID(), goal.UserID(), 250_000, "2026-01-10"),
		testContribution(t, goal.ID(), goal.UserID(), 250_000, "2026-02-10"),
	}
	progress := CalculateProgress(goal, contributions, testDate(t, "2026-06-01"))
	if progress.SavedAmount != 500_000 || progress.RemainingAmount != 500_000 || progress.ProgressBps != 5_000 {
		t.Fatalf("progress tidak sesuai: %+v", progress)
	}
	if progress.Achieved || progress.Overdue || progress.ShortfallAmount != 0 {
		t.Fatalf("status belum jatuh tempo salah: %+v", progress)
	}

	overdue := CalculateProgress(goal, contributions, testDate(t, "2027-01-01"))
	if !overdue.Overdue || overdue.ShortfallAmount != 500_000 {
		t.Fatalf("overdue tidak terdeteksi: %+v", overdue)
	}

	over := append(append([]Contribution{}, contributions...), testContribution(t, goal.ID(), goal.UserID(), 700_000, "2026-03-10"))
	achieved := CalculateProgress(goal, over, testDate(t, "2027-02-01"))
	if !achieved.Achieved || achieved.RemainingAmount != 0 || achieved.ProgressBps != 10_000 || achieved.Overdue || achieved.ShortfallAmount != 0 {
		t.Fatalf("achieved salah: %+v", achieved)
	}

	bigTarget := int64(999_999_999_999_999)
	bigSaved := int64(499_999_999_999_999)
	bigGoal := testGoal(t, bigTarget, "2030-01-01", 0, uuid.Nil)
	bigProgress := CalculateProgress(bigGoal, []Contribution{
		testContribution(t, bigGoal.ID(), bigGoal.UserID(), bigSaved, "2026-01-05"),
	}, testDate(t, "2026-02-01"))
	if bigProgress.ProgressBps != 4_999 {
		t.Fatalf("ProgressBps big = %d, want 4999 (tanpa overflow)", bigProgress.ProgressBps)
	}
}

func TestReserveForPeriod(t *testing.T) {
	t.Parallel()
	budgetID := uuid.New()
	periodStart, periodEnd := testDate(t, "2026-12-01"), testDate(t, "2026-12-31")
	goal := testGoal(t, 1_000_000, "2027-03-31", 200_000, budgetID)
	contributions := []Contribution{
		testContribution(t, goal.ID(), goal.UserID(), 300_000, "2026-11-15"), // sebelum periode
		testContribution(t, goal.ID(), goal.UserID(), 400_000, "2026-12-10"), // dalam periode
	}
	got := ReserveForPeriod(goal, contributions, periodStart, periodEnd)
	if got != 200_000 {
		t.Fatalf("ReserveForPeriod kontribusi dalam periode tidak boleh menurunkan reserve: got %d", got)
	}

	inPeriodGoal := testGoal(t, 1_000_000, "2026-12-20", 200_000, budgetID)
	got = ReserveForPeriod(inPeriodGoal, []Contribution{
		testContribution(t, inPeriodGoal.ID(), inPeriodGoal.UserID(), 300_000, "2026-11-15"),
	}, periodStart, periodEnd)
	if got != 700_000 {
		t.Fatalf("goal due dalam periode harus reserve seluruh remainingAtStart: got %d", got)
	}

	nearDueGoal := testGoal(t, 500_000, "2026-12-20", 200_000, budgetID)
	got = ReserveForPeriod(nearDueGoal, nil, periodStart, periodEnd)
	if got != 500_000 {
		t.Fatalf("goal due dalam periode reserve harus remainingAtStart: got %d", got)
	}

	archived := testGoal(t, 1_000_000, "2027-03-31", 200_000, budgetID)
	archivedInput, err := New(GoalInput{
		ID: archived.ID(), UserID: archived.UserID(), Name: archived.Name(),
		TargetAmount: archived.TargetAmount(), TargetDate: archived.TargetDate(),
		ContributionPerPeriod: archived.ContributionPerPeriod(), BudgetID: archived.BudgetID(),
		Status: StatusArchived, CreatedAt: archived.CreatedAt(),
	})
	if err != nil {
		t.Fatalf("New archived: %v", err)
	}
	if got := ReserveForPeriod(archivedInput, nil, periodStart, periodEnd); got != 0 {
		t.Fatalf("goal archived reserve = %d, want 0", got)
	}
	noBudget := testGoal(t, 1_000_000, "2027-03-31", 200_000, uuid.Nil)
	if got := ReserveForPeriod(noBudget, nil, periodStart, periodEnd); got != 0 {
		t.Fatalf("goal tanpa budget reserve = %d, want 0", got)
	}
	zeroContribution := testGoal(t, 1_000_000, "2027-03-31", 0, budgetID)
	if got := ReserveForPeriod(zeroContribution, nil, periodStart, periodEnd); got != 0 {
		t.Fatalf("goal tanpa setoran per periode reserve = %d, want 0", got)
	}
	beforeStart := testGoal(t, 1_000_000, "2026-11-01", 200_000, budgetID)
	if got := ReserveForPeriod(beforeStart, nil, periodStart, periodEnd); got != 0 {
		t.Fatalf("goal target sebelum periode reserve = %d, want 0", got)
	}
	covered := testGoal(t, 1_000_000, "2027-03-31", 200_000, budgetID)
	if got := ReserveForPeriod(covered, []Contribution{
		testContribution(t, covered.ID(), covered.UserID(), 1_200_000, "2026-10-01"),
	}, periodStart, periodEnd); got != 0 {
		t.Fatalf("goal yang sudah tercapai sebelum periode reserve = %d, want 0", got)
	}
}

func TestProgressAndReserveProperties(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		target := rapid.Int64Range(1, 10_000_000_000).Draw(t, "target")
		budgetID := uuid.New()
		goal := testGoal(t, target, "2026-12-31", rapid.Int64Range(0, target).Draw(t, "contribution"), budgetID)
		count := rapid.IntRange(0, 5).Draw(t, "count")
		contributions := make([]Contribution, 0, count)
		for i := 0; i < count; i++ {
			amount := rapid.Int64Range(1, target).Draw(t, "amount")
			day := rapid.IntRange(1, 28).Draw(t, "day")
			occurred := testDate(t, "2026-11-01").AddDays(day - 1)
			contributions = append(contributions, testContribution(t, goal.ID(), goal.UserID(), amount, occurred.String()))
		}
		progress := CalculateProgress(goal, contributions, testDate(t, "2026-12-15"))
		if progress.RemainingAmount < 0 || progress.RemainingAmount > goal.TargetAmount() {
			t.Fatalf("remaining di luar batas: %+v", progress)
		}
		if progress.Achieved != (progress.SavedAmount >= goal.TargetAmount()) {
			t.Fatalf("achieved tidak konsisten: %+v", progress)
		}
		if progress.ProgressBps < 0 || progress.ProgressBps > 10_000 {
			t.Fatalf("progress bps di luar batas: %+v", progress)
		}
		if progress.Overdue && (progress.Achieved || progress.ShortfallAmount != progress.RemainingAmount) {
			t.Fatalf("overdue tidak konsisten: %+v", progress)
		}
		savedBefore := value.Money(0)
		for _, c := range contributions {
			if c.OccurredOn().Before(testDate(t, "2026-12-01")) {
				savedBefore = savedBefore.Add(c.Amount())
			}
		}
		expectedReserve := value.Money(0)
		if goal.ContributionPerPeriod() > 0 && goal.TargetAmount() > savedBefore {
			expectedReserve = goal.TargetAmount().Sub(savedBefore)
		}
		reserve := ReserveForPeriod(goal, contributions, testDate(t, "2026-12-01"), testDate(t, "2026-12-31"))
		if reserve != expectedReserve {
			t.Fatalf("reserve due dalam periode = %d, want %d", reserve, expectedReserve)
		}
	})
}
