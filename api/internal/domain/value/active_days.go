package value

import (
	"fmt"
	"slices"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

type ActiveDaysType string

const (
	ActiveDaysEveryDay ActiveDaysType = "EVERY_DAY"
	ActiveDaysWeekdays ActiveDaysType = "WEEKDAYS"
	ActiveDaysWeekends ActiveDaysType = "WEEKENDS"
	ActiveDaysCustom   ActiveDaysType = "CUSTOM"
)

// ActiveDays menentukan hari kalender yang dianggap aktif (ISO weekday 1=Senin..7=Minggu).
type ActiveDays struct {
	kind   ActiveDaysType
	custom []int
}

func NewActiveDays(kind ActiveDaysType, custom []int) (ActiveDays, error) {
	switch kind {
	case ActiveDaysEveryDay, ActiveDaysWeekdays, ActiveDaysWeekends:
		if len(custom) > 0 {
			return ActiveDays{}, fmt.Errorf("hari aktif %q tidak menerima custom: %w", kind, domain.ErrInvalidActiveDays)
		}
		return ActiveDays{kind: kind, custom: []int{}}, nil
	case ActiveDaysCustom:
		if len(custom) == 0 {
			return ActiveDays{}, fmt.Errorf("hari aktif CUSTOM kosong: %w", domain.ErrInvalidActiveDays)
		}
		sorted := slices.Clone(custom)
		slices.Sort(sorted)
		for i, day := range sorted {
			if day < 1 || day > 7 {
				return ActiveDays{}, fmt.Errorf("hari ISO %d di luar 1..7: %w", day, domain.ErrInvalidActiveDays)
			}
			if i > 0 && day == sorted[i-1] {
				return ActiveDays{}, fmt.Errorf("hari ISO %d duplikat: %w", day, domain.ErrInvalidActiveDays)
			}
		}
		return ActiveDays{kind: kind, custom: sorted}, nil
	default:
		return ActiveDays{}, fmt.Errorf("tipe hari aktif %q: %w", kind, domain.ErrInvalidActiveDays)
	}
}

func (a ActiveDays) Validate() error {
	_, err := NewActiveDays(a.kind, a.custom)
	return err
}

func (a ActiveDays) Kind() ActiveDaysType {
	return a.kind
}

func (a ActiveDays) CustomDays() []int {
	if len(a.custom) == 0 {
		return []int{}
	}
	return slices.Clone(a.custom)
}

func (a ActiveDays) IsEligible(date LocalDate) bool {
	if date.IsZero() {
		return false
	}
	day := date.ISOWeekday()
	switch a.kind {
	case ActiveDaysEveryDay:
		return true
	case ActiveDaysWeekdays:
		return day >= 1 && day <= 5
	case ActiveDaysWeekends:
		return day >= 6 && day <= 7
	case ActiveDaysCustom:
		return slices.Contains(a.custom, day)
	default:
		return false
	}
}

func (a ActiveDays) CountEligibleDays(period BudgetPeriod) int {
	count := 0
	for _, date := range period.AllDates() {
		if a.IsEligible(date) {
			count++
		}
	}
	return count
}
