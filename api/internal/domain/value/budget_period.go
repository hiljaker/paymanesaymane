package value

import (
	"fmt"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

const MaxPeriodDays = 366

// BudgetPeriod adalah rentang tanggal inklusif startDate..endDate.
type BudgetPeriod struct {
	startDate LocalDate
	endDate   LocalDate
}

func NewBudgetPeriod(startDate, endDate LocalDate) (BudgetPeriod, error) {
	if startDate.IsZero() || endDate.IsZero() || startDate.After(endDate) {
		return BudgetPeriod{}, fmt.Errorf("periode %q..%q: %w", startDate, endDate, domain.ErrInvalidBudgetPeriod)
	}
	if startDate.DaysInclusive(endDate) > MaxPeriodDays {
		return BudgetPeriod{}, fmt.Errorf("periode %q..%q: %w", startDate, endDate, domain.ErrBudgetPeriodTooLong)
	}
	return BudgetPeriod{startDate: startDate, endDate: endDate}, nil
}

func (p BudgetPeriod) StartDate() LocalDate {
	return p.startDate
}

func (p BudgetPeriod) EndDate() LocalDate {
	return p.endDate
}

// Days mengembalikan jumlah hari inklusif; 0 untuk periode nol.
func (p BudgetPeriod) Days() int {
	if p.startDate.IsZero() || p.endDate.IsZero() {
		return 0
	}
	return p.startDate.DaysInclusive(p.endDate)
}

func (p BudgetPeriod) Contains(date LocalDate) bool {
	if date.IsZero() || p.startDate.IsZero() || p.endDate.IsZero() {
		return false
	}
	return !date.Before(p.startDate) && !date.After(p.endDate)
}

func (p BudgetPeriod) AllDates() []LocalDate {
	days := p.Days()
	if days <= 0 {
		return []LocalDate{}
	}
	dates := make([]LocalDate, 0, days)
	for date := p.startDate; !date.After(p.endDate); date = date.AddDays(1) {
		dates = append(dates, date)
	}
	return dates
}
