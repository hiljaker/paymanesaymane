package progress

import (
	"fmt"
	"slices"
	"sort"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

const (
	weekDays        = 7
	weeklyTarget    = 5
	closureLookback = 7
)

type BadgeCode string

const (
	BadgeFirstClosure BadgeCode = "first_closure"
	BadgeRhythmWeek   BadgeCode = "rhythm_week"
	BadgeStreak3      BadgeCode = "streak_3"
	BadgeStreak8      BadgeCode = "streak_8"
	BadgeClosed50     BadgeCode = "closed_50"
)

var badgeOrder = []BadgeCode{
	BadgeFirstClosure,
	BadgeRhythmWeek,
	BadgeStreak3,
	BadgeStreak8,
	BadgeClosed50,
}

// Input adalah fakta yang dibutuhkan untuk menurunkan progress review.
type Input struct {
	ReferenceDate value.LocalDate
	ClosureDates  []value.LocalDate
	Budgets       []budget.Budget
	Expenses      []expense.Expense
}

type DayState struct {
	Date       value.LocalDate
	IsEligible bool
	Closed     bool
	HasExpense bool
}

type Week struct {
	StartDate    value.LocalDate
	EndDate      value.LocalDate
	Days         []DayState
	EligibleDays int
	TargetDays   int
	ClosedCount  int
	Achieved     bool
	Applicable   bool
}

type Badge struct {
	Code   BadgeCode
	Earned bool
}

type Progress struct {
	ReferenceDate       value.LocalDate
	Week                Week
	CurrentWeeklyStreak int
	LongestWeeklyStreak int
	LastClosureDate     value.LocalDate
	TotalClosedDays     int
	TotalNoSpendDays    int
	Badges              []Badge
	HasActiveBudget     bool
}

// CanCloseDate menerapkan jendela penulisan Tutup Buku: tanggal harus berada
// pada [referenceDate-7 hari, referenceDate].
func CanCloseDate(closureDate, referenceDate value.LocalDate) bool {
	if closureDate.IsZero() || referenceDate.IsZero() {
		return false
	}
	earliest := referenceDate.AddDays(-closureLookback)
	return !closureDate.Before(earliest) && !closureDate.After(referenceDate)
}

func CalculateProgress(input Input) (*Progress, error) {
	if input.ReferenceDate.IsZero() {
		return nil, domain.ErrInvalidReferenceDate
	}
	if err := validateBudgets(input.Budgets); err != nil {
		return nil, err
	}

	closureSet := make(map[value.LocalDate]struct{})
	for _, date := range input.ClosureDates {
		if date.IsZero() {
			return nil, domain.ErrInvalidClosureDate
		}
		if date.After(input.ReferenceDate) {
			continue
		}
		closureSet[date] = struct{}{}
	}

	expenseDates := make(map[value.LocalDate]struct{})
	for _, item := range input.Expenses {
		if item.Amount() <= 0 || item.Amount() > value.MaxMoney {
			return nil, fmt.Errorf("jumlah pengeluaran %d: %w", item.Amount(), domain.ErrInvalidExpenseAmount)
		}
		if item.OccurredOn().IsZero() {
			return nil, domain.ErrInvalidLocalDate
		}
		expenseDates[item.OccurredOn()] = struct{}{}
	}

	referenceDate := input.ReferenceDate
	weekStart := startOfWeek(referenceDate)
	weekEnd := weekStart.AddDays(weekDays - 1)

	progress := &Progress{
		ReferenceDate: referenceDate,
		Week:          buildWeek(weekStart, weekEnd, referenceDate, input.Budgets, closureSet, expenseDates),
	}

	for date := range closureSet {
		progress.TotalClosedDays++
		if progress.LastClosureDate.IsZero() || date.After(progress.LastClosureDate) {
			progress.LastClosureDate = date
		}
		if _, hasExpense := expenseDates[date]; !hasExpense {
			progress.TotalNoSpendDays++
		}
	}

	progress.HasActiveBudget = hasActiveBudget(input.Budgets, referenceDate)

	applicableWeeks := collectApplicableWeeks(input.Budgets)
	weekStarts := make([]value.LocalDate, 0, len(applicableWeeks))
	for start := range applicableWeeks {
		if !start.After(weekStart) {
			weekStarts = append(weekStarts, start)
		}
	}
	sort.Slice(weekStarts, func(i, j int) bool {
		return weekStarts[i].Before(weekStarts[j])
	})

	completedStreak := 0
	longest := 0
	hasAchievedWeek := false
	currentWeekAchieved := false

	for _, start := range weekStarts {
		achieved := weekAchieved(start, applicableWeeks[start], closureSet)
		if achieved {
			hasAchievedWeek = true
		}
		if start.IsEqual(weekStart) {
			currentWeekAchieved = achieved
			continue
		}
		if achieved {
			completedStreak++
			if completedStreak > longest {
				longest = completedStreak
			}
			continue
		}
		completedStreak = 0
	}

	progress.CurrentWeeklyStreak = completedStreak
	if currentWeekAchieved {
		progress.CurrentWeeklyStreak++
		if progress.CurrentWeeklyStreak > longest {
			longest = progress.CurrentWeeklyStreak
		}
	}
	progress.LongestWeeklyStreak = longest
	progress.Badges = buildBadges(progress.TotalClosedDays, hasAchievedWeek, longest)

	return progress, nil
}

func validateBudgets(budgets []budget.Budget) error {
	for _, b := range budgets {
		if b.Amount() <= 0 || b.Amount() > value.MaxMoney {
			return fmt.Errorf("jumlah anggaran %d: %w", b.Amount(), domain.ErrInvalidBudgetAmount)
		}
		period, err := value.NewBudgetPeriod(b.Period().StartDate(), b.Period().EndDate())
		if err != nil {
			return fmt.Errorf("periode anggaran: %w", err)
		}
		if err := b.ActiveDays().Validate(); err != nil {
			return fmt.Errorf("hari aktif: %w", err)
		}
		if b.ActiveDays().CountEligibleDays(period) == 0 {
			return domain.ErrNoEligibleDays
		}
	}
	return nil
}

func startOfWeek(date value.LocalDate) value.LocalDate {
	return date.AddDays(-(date.ISOWeekday() - 1))
}

func buildWeek(
	weekStart, weekEnd, referenceDate value.LocalDate,
	budgets []budget.Budget,
	closureSet, expenseDates map[value.LocalDate]struct{},
) Week {
	week := Week{
		StartDate: weekStart,
		EndDate:   weekEnd,
		Days:      make([]DayState, 0, weekDays),
	}
	for i := range weekDays {
		date := weekStart.AddDays(i)
		_, closed := closureSet[date]
		_, hasExpense := expenseDates[date]
		eligible := isEligibleOn(date, budgets)
		week.Days = append(week.Days, DayState{
			Date:       date,
			IsEligible: eligible,
			Closed:     closed,
			HasExpense: hasExpense,
		})
		if eligible {
			week.EligibleDays++
		}
		if closed && !date.After(referenceDate) {
			week.ClosedCount++
		}
	}
	if week.EligibleDays > 0 {
		week.Applicable = true
		week.TargetDays = min(weeklyTarget, week.EligibleDays)
		week.Achieved = week.ClosedCount >= week.TargetDays
	}
	return week
}

func isEligibleOn(date value.LocalDate, budgets []budget.Budget) bool {
	for _, b := range budgets {
		if b.Period().Contains(date) && b.ActiveDays().IsEligible(date) {
			return true
		}
	}
	return false
}

func hasActiveBudget(budgets []budget.Budget, referenceDate value.LocalDate) bool {
	for _, b := range budgets {
		if !b.IsClosed() && b.Period().Contains(referenceDate) {
			return true
		}
	}
	return false
}

// collectApplicableWeeks memetakan weekStart -> himpunan tanggal eligible (union semua budget).
func collectApplicableWeeks(budgets []budget.Budget) map[value.LocalDate][]value.LocalDate {
	sets := make(map[value.LocalDate]map[value.LocalDate]struct{})
	for _, b := range budgets {
		for _, date := range b.Period().AllDates() {
			if !b.ActiveDays().IsEligible(date) {
				continue
			}
			weekStart := startOfWeek(date)
			if sets[weekStart] == nil {
				sets[weekStart] = make(map[value.LocalDate]struct{})
			}
			sets[weekStart][date] = struct{}{}
		}
	}

	result := make(map[value.LocalDate][]value.LocalDate, len(sets))
	for weekStart, dates := range sets {
		weekDates := make([]value.LocalDate, 0, len(dates))
		for date := range dates {
			weekDates = append(weekDates, date)
		}
		slices.SortFunc(weekDates, func(a, b value.LocalDate) int {
			switch {
			case a.Before(b):
				return -1
			case b.Before(a):
				return 1
			default:
				return 0
			}
		})
		result[weekStart] = weekDates
	}
	return result
}

func weekAchieved(weekStart value.LocalDate, eligibleDates []value.LocalDate, closureSet map[value.LocalDate]struct{}) bool {
	target := min(weeklyTarget, len(eligibleDates))
	if target == 0 {
		return false
	}
	closed := 0
	for i := range weekDays {
		if _, ok := closureSet[weekStart.AddDays(i)]; ok {
			closed++
		}
	}
	return closed >= target
}

func buildBadges(totalClosedDays int, hasAchievedWeek bool, longestStreak int) []Badge {
	eligible := map[BadgeCode]bool{
		BadgeFirstClosure: totalClosedDays >= 1,
		BadgeRhythmWeek:   hasAchievedWeek,
		BadgeStreak3:      longestStreak >= 3,
		BadgeStreak8:      longestStreak >= 8,
		BadgeClosed50:     totalClosedDays >= 50,
	}
	badges := make([]Badge, 0, len(badgeOrder))
	for _, code := range badgeOrder {
		badges = append(badges, Badge{Code: code, Earned: eligible[code]})
	}
	return badges
}
