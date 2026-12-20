package planned

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

const (
	MaxNameLength = 100
	MaxNoteLength = 200
	MaxInterval   = 120
)

type Direction string

const (
	DirectionExpense Direction = "expense"
	DirectionIncome  Direction = "income"
)

func (d Direction) IsValid() bool {
	return d == DirectionExpense || d == DirectionIncome
}

type Frequency string

const (
	FrequencyFixed   Frequency = "FIXED"
	FrequencyWeekly  Frequency = "WEEKLY"
	FrequencyMonthly Frequency = "MONTHLY"
	FrequencyYearly  Frequency = "YEARLY"
)

func (f Frequency) IsValid() bool {
	switch f {
	case FrequencyFixed, FrequencyWeekly, FrequencyMonthly, FrequencyYearly:
		return true
	default:
		return false
	}
}

type ExceptionStatus string

const (
	ExceptionStatusPaid    ExceptionStatus = "paid"
	ExceptionStatusSkipped ExceptionStatus = "skipped"
)

type OccurrenceStatus string

const (
	OccurrenceStatusPlanned OccurrenceStatus = "PLANNED"
	OccurrenceStatusPaid    OccurrenceStatus = "PAID"
	OccurrenceStatusSkipped OccurrenceStatus = "SKIPPED"
	OccurrenceStatusOverdue OccurrenceStatus = "OVERDUE"
)

type ScheduleInput struct {
	Frequency Frequency
	Interval  int
	StartDate value.LocalDate
	EndDate   value.LocalDate
}

type Schedule struct {
	frequency Frequency
	interval  int
	startDate value.LocalDate
	endDate   value.LocalDate
}

func NewSchedule(input ScheduleInput) (Schedule, error) {
	schedule := Schedule{
		frequency: input.Frequency,
		interval:  input.Interval,
		startDate: input.StartDate,
		endDate:   input.EndDate,
	}
	if err := schedule.Validate(); err != nil {
		return Schedule{}, err
	}
	return schedule, nil
}

func (s Schedule) Validate() error {
	if !s.frequency.IsValid() {
		return fmt.Errorf("frekuensi %q: %w", s.frequency, domain.ErrInvalidSchedule)
	}
	if s.interval < 1 || s.interval > MaxInterval {
		return fmt.Errorf("interval %d: %w", s.interval, domain.ErrInvalidPlannedInterval)
	}
	if s.frequency == FrequencyFixed && s.interval != 1 {
		return fmt.Errorf("interval FIXED harus 1: %w", domain.ErrInvalidSchedule)
	}
	if s.startDate.IsZero() {
		return fmt.Errorf("tanggal mulai kosong: %w", domain.ErrInvalidSchedule)
	}
	if !s.endDate.IsZero() && s.endDate.Before(s.startDate) {
		return fmt.Errorf("tanggal selesai sebelum tanggal mulai: %w", domain.ErrInvalidSchedule)
	}
	return nil
}

func (s Schedule) Frequency() Frequency       { return s.frequency }
func (s Schedule) Interval() int              { return s.interval }
func (s Schedule) StartDate() value.LocalDate { return s.startDate }
func (s Schedule) EndDate() value.LocalDate   { return s.endDate }
func (s Schedule) HasEndDate() bool           { return !s.endDate.IsZero() }

type ItemInput struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	BudgetID  uuid.UUID
	Direction Direction
	Name      string
	Amount    value.Money
	Category  value.ExpenseCategory
	Note      string
	Schedule  Schedule
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Item struct {
	id        uuid.UUID
	userID    uuid.UUID
	budgetID  uuid.UUID
	direction Direction
	name      string
	amount    value.Money
	category  value.ExpenseCategory
	note      string
	schedule  Schedule
	createdAt time.Time
	updatedAt time.Time
}

func NewItem(input ItemInput) (Item, error) {
	if input.ID == uuid.Nil || input.UserID == uuid.Nil {
		return Item{}, fmt.Errorf("id komitmen/user kosong: %w", domain.ErrInvalidID)
	}
	if !input.Direction.IsValid() {
		return Item{}, fmt.Errorf("arah %q: %w", input.Direction, domain.ErrInvalidPlannedDirection)
	}
	if input.Direction == DirectionExpense && input.BudgetID == uuid.Nil {
		return Item{}, fmt.Errorf("expense tanpa budget: %w", domain.ErrInvalidPlannedBudget)
	}
	if input.Direction == DirectionIncome && input.BudgetID != uuid.Nil {
		return Item{}, fmt.Errorf("income dengan budget: %w", domain.ErrInvalidPlannedBudget)
	}
	name := strings.TrimSpace(input.Name)
	if count := utf8.RuneCountInString(name); count < 1 || count > MaxNameLength {
		return Item{}, fmt.Errorf("nama komitmen %d karakter: %w", count, domain.ErrInvalidPlannedName)
	}
	if input.Amount <= 0 || input.Amount > value.MaxMoney {
		return Item{}, fmt.Errorf("jumlah komitmen %d: %w", input.Amount, domain.ErrInvalidPlannedAmount)
	}
	category := input.Category
	if input.Direction == DirectionIncome {
		category = value.CategoryOther
	} else if !category.IsValid() {
		return Item{}, fmt.Errorf("kategori %q: %w", category, domain.ErrInvalidExpenseCategory)
	}
	note := strings.TrimSpace(input.Note)
	if count := utf8.RuneCountInString(note); count > MaxNoteLength {
		return Item{}, fmt.Errorf("catatan komitmen %d karakter: %w", count, domain.ErrPlannedNoteTooLong)
	}
	if err := input.Schedule.Validate(); err != nil {
		return Item{}, err
	}
	updatedAt := input.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = input.CreatedAt
	}
	return Item{
		id:        input.ID,
		userID:    input.UserID,
		budgetID:  input.BudgetID,
		direction: input.Direction,
		name:      name,
		amount:    input.Amount,
		category:  category,
		note:      note,
		schedule:  input.Schedule,
		createdAt: input.CreatedAt,
		updatedAt: updatedAt,
	}, nil
}

func (i Item) ID() uuid.UUID                   { return i.id }
func (i Item) UserID() uuid.UUID               { return i.userID }
func (i Item) BudgetID() uuid.UUID             { return i.budgetID }
func (i Item) Direction() Direction            { return i.direction }
func (i Item) Name() string                    { return i.name }
func (i Item) Amount() value.Money             { return i.amount }
func (i Item) Category() value.ExpenseCategory { return i.category }
func (i Item) Note() string                    { return i.note }
func (i Item) Schedule() Schedule              { return i.schedule }
func (i Item) CreatedAt() time.Time            { return i.createdAt }
func (i Item) UpdatedAt() time.Time            { return i.updatedAt }

type ExceptionInput struct {
	ID             uuid.UUID
	PlannedItemID  uuid.UUID
	OccurrenceDate value.LocalDate
	Status         ExceptionStatus
	ExpenseID      uuid.UUID
	CreatedAt      time.Time
}

type Exception struct {
	id             uuid.UUID
	plannedItemID  uuid.UUID
	occurrenceDate value.LocalDate
	status         ExceptionStatus
	expenseID      uuid.UUID
	createdAt      time.Time
}

func NewException(input ExceptionInput) (Exception, error) {
	if input.ID == uuid.Nil || input.PlannedItemID == uuid.Nil || input.CreatedAt.IsZero() {
		return Exception{}, fmt.Errorf("exception id/item/createdAt kosong: %w", domain.ErrInvalidID)
	}
	if input.OccurrenceDate.IsZero() {
		return Exception{}, fmt.Errorf("tanggal occurrence kosong: %w", domain.ErrInvalidOccurrenceException)
	}
	switch input.Status {
	case ExceptionStatusPaid:
		if input.ExpenseID == uuid.Nil {
			return Exception{}, fmt.Errorf("paid tanpa expense: %w", domain.ErrInvalidOccurrenceException)
		}
	case ExceptionStatusSkipped:
		if input.ExpenseID != uuid.Nil {
			return Exception{}, fmt.Errorf("skipped dengan expense: %w", domain.ErrInvalidOccurrenceException)
		}
	default:
		return Exception{}, fmt.Errorf("status exception %q: %w", input.Status, domain.ErrInvalidOccurrenceException)
	}
	return Exception{
		id:             input.ID,
		plannedItemID:  input.PlannedItemID,
		occurrenceDate: input.OccurrenceDate,
		status:         input.Status,
		expenseID:      input.ExpenseID,
		createdAt:      input.CreatedAt,
	}, nil
}

func (e Exception) ID() uuid.UUID                   { return e.id }
func (e Exception) PlannedItemID() uuid.UUID        { return e.plannedItemID }
func (e Exception) OccurrenceDate() value.LocalDate { return e.occurrenceDate }
func (e Exception) Status() ExceptionStatus         { return e.status }
func (e Exception) ExpenseID() uuid.UUID            { return e.expenseID }
func (e Exception) CreatedAt() time.Time            { return e.createdAt }

func OccurrenceDates(schedule Schedule, from, to value.LocalDate) []value.LocalDate {
	dates := make([]value.LocalDate, 0)
	if from.IsZero() || to.IsZero() || to.Before(from) || schedule.startDate.IsZero() {
		return dates
	}
	start := schedule.startDate
	end := schedule.endDate
	hasEnd := !end.IsZero()
	add := func(date value.LocalDate) {
		if date.Before(from) || date.After(to) {
			return
		}
		if hasEnd && date.After(end) {
			return
		}
		dates = append(dates, date)
	}

	switch schedule.frequency {
	case FrequencyFixed:
		add(start)
	case FrequencyWeekly:
		step := 7 * schedule.interval
		index := 0
		if start.Before(from) {
			diff := start.DaysInclusive(from) - 1
			index = (diff + step - 1) / step
		}
		for {
			date := start.AddDays(index * step)
			if date.After(to) || (hasEnd && date.After(end)) {
				break
			}
			add(date)
			index++
		}
	case FrequencyMonthly:
		startIndex := start.Year()*12 + int(start.Month()) - 1
		index := 0
		if start.Before(from) {
			fromIndex := from.Year()*12 + int(from.Month()) - 1
			if diff := fromIndex - startIndex; diff > 0 {
				index = diff / schedule.interval
			}
		}
		for {
			total := startIndex + index*schedule.interval
			year := total / 12
			month := time.Month(total%12 + 1)
			if year < 1 || year > 9999 {
				break
			}
			day := min(start.Day(), daysInMonth(year, month))
			date, err := value.NewLocalDate(year, month, day)
			if err != nil {
				break
			}
			if date.After(to) || (hasEnd && date.After(end)) {
				break
			}
			add(date)
			index++
		}
	case FrequencyYearly:
		index := 0
		if start.Before(from) {
			if diff := from.Year() - start.Year(); diff > 0 {
				index = diff / schedule.interval
			}
		}
		for {
			year := start.Year() + index*schedule.interval
			if year > 9999 {
				break
			}
			month := start.Month()
			day := start.Day()
			if month == time.February && day == 29 && !isLeapYear(year) {
				day = 28
			}
			date, err := value.NewLocalDate(year, month, day)
			if err != nil {
				break
			}
			if date.After(to) || (hasEnd && date.After(end)) {
				break
			}
			add(date)
			index++
		}
	}
	return dates
}

func StatusForOccurrence(
	item Item,
	exception *Exception,
	occurrenceDate, referenceDate value.LocalDate,
) OccurrenceStatus {
	if item.Direction() == DirectionIncome {
		return OccurrenceStatusPlanned
	}
	if exception != nil {
		switch exception.Status() {
		case ExceptionStatusPaid:
			return OccurrenceStatusPaid
		case ExceptionStatusSkipped:
			return OccurrenceStatusSkipped
		}
	}
	if !referenceDate.IsZero() && occurrenceDate.Before(referenceDate) {
		return OccurrenceStatusOverdue
	}
	return OccurrenceStatusPlanned
}

type exceptionKey struct {
	itemID uuid.UUID
	date   value.LocalDate
}

func ComputeReserve(
	budgetID uuid.UUID,
	periodStart, periodEnd value.LocalDate,
	items []Item,
	exceptions []Exception,
) value.Money {
	if budgetID == uuid.Nil || periodStart.IsZero() || periodEnd.IsZero() || periodEnd.Before(periodStart) {
		return 0
	}
	excluded := make(map[exceptionKey]struct{}, len(exceptions))
	for _, exception := range exceptions {
		excluded[exceptionKey{itemID: exception.PlannedItemID(), date: exception.OccurrenceDate()}] = struct{}{}
	}
	total := value.Money(0)
	for _, item := range items {
		if item.Direction() != DirectionExpense || item.BudgetID() != budgetID {
			continue
		}
		for _, date := range OccurrenceDates(item.Schedule(), periodStart, periodEnd) {
			if _, skip := excluded[exceptionKey{itemID: item.ID(), date: date}]; skip {
				continue
			}
			total = total.Add(item.Amount())
		}
	}
	return total
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
