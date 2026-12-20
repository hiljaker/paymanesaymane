package budget

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

const MaxNameLength = 100

type Status string

const (
	StatusNotStarted Status = "NOT_STARTED"
	StatusActive     Status = "ACTIVE"
	StatusAttention  Status = "ATTENTION"
	StatusCompleted  Status = "COMPLETED"
)

type NewInput struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Name           string
	Amount         value.Money
	Period         value.BudgetPeriod
	ActiveDays     value.ActiveDays
	AllocationMode value.AllocationMode
	ClosedAt       *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Budget struct {
	id             uuid.UUID
	userID         uuid.UUID
	name           string
	amount         value.Money
	period         value.BudgetPeriod
	activeDays     value.ActiveDays
	allocationMode value.AllocationMode
	closedAt       *time.Time
	createdAt      time.Time
	updatedAt      time.Time
}

func New(input NewInput) (Budget, error) {
	if input.ID == uuid.Nil || input.UserID == uuid.Nil {
		return Budget{}, fmt.Errorf("budget ID/user ID kosong: %w", domain.ErrInvalidID)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return Budget{}, fmt.Errorf("nama anggaran %q: %w", input.Name, domain.ErrInvalidBudgetName)
	}
	if input.Amount <= 0 || input.Amount > value.MaxMoney {
		return Budget{}, fmt.Errorf("jumlah anggaran %d: %w", input.Amount, domain.ErrInvalidBudgetAmount)
	}
	period, err := value.NewBudgetPeriod(input.Period.StartDate(), input.Period.EndDate())
	if err != nil {
		return Budget{}, fmt.Errorf("periode anggaran: %w", err)
	}
	if err := input.ActiveDays.Validate(); err != nil {
		return Budget{}, fmt.Errorf("hari aktif: %w", err)
	}
	if input.ActiveDays.CountEligibleDays(period) == 0 {
		return Budget{}, fmt.Errorf("anggaran %q: %w", name, domain.ErrNoEligibleDays)
	}
	if !input.AllocationMode.IsValid() {
		return Budget{}, fmt.Errorf("mode alokasi %q: %w", input.AllocationMode, domain.ErrInvalidAllocationMode)
	}

	updatedAt := input.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = input.CreatedAt
	}
	var closedAt *time.Time
	if input.ClosedAt != nil {
		closed := *input.ClosedAt
		closedAt = &closed
	}
	return Budget{
		id:             input.ID,
		userID:         input.UserID,
		name:           name,
		amount:         input.Amount,
		period:         period,
		activeDays:     input.ActiveDays,
		allocationMode: input.AllocationMode,
		closedAt:       closedAt,
		createdAt:      input.CreatedAt,
		updatedAt:      updatedAt,
	}, nil
}

func (b Budget) ID() uuid.UUID {
	return b.id
}

func (b Budget) UserID() uuid.UUID {
	return b.userID
}

func (b Budget) Name() string {
	return b.name
}

func (b Budget) Amount() value.Money {
	return b.amount
}

func (b Budget) Period() value.BudgetPeriod {
	return b.period
}

func (b Budget) ActiveDays() value.ActiveDays {
	return b.activeDays
}

func (b Budget) AllocationMode() value.AllocationMode {
	return b.allocationMode
}

func (b Budget) IsClosed() bool {
	return b.closedAt != nil
}

func (b Budget) ClosedAt() (time.Time, bool) {
	if b.closedAt == nil {
		return time.Time{}, false
	}
	return *b.closedAt, true
}

func (b Budget) CreatedAt() time.Time {
	return b.createdAt
}

func (b Budget) UpdatedAt() time.Time {
	return b.updatedAt
}

func (b *Budget) Close(at time.Time) error {
	if b.closedAt != nil {
		return fmt.Errorf("budget %s: %w", b.id, domain.ErrBudgetAlreadyClosed)
	}
	closedAt := at
	b.closedAt = &closedAt
	b.updatedAt = at
	return nil
}
