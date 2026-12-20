package goal

import (
	"fmt"
	"math/big"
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
)

type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusArchived Status = "ARCHIVED"
)

func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusArchived
}

type GoalInput struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	Name                  string
	TargetAmount          value.Money
	TargetDate            value.LocalDate
	ContributionPerPeriod value.Money
	BudgetID              uuid.UUID
	Status                Status
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type Goal struct {
	id                    uuid.UUID
	userID                uuid.UUID
	name                  string
	targetAmount          value.Money
	targetDate            value.LocalDate
	contributionPerPeriod value.Money
	budgetID              uuid.UUID
	status                Status
	createdAt             time.Time
	updatedAt             time.Time
}

func New(input GoalInput) (Goal, error) {
	if input.ID == uuid.Nil || input.UserID == uuid.Nil {
		return Goal{}, fmt.Errorf("id goal/user kosong: %w", domain.ErrInvalidID)
	}
	name := strings.TrimSpace(input.Name)
	if count := utf8.RuneCountInString(name); count < 1 || count > MaxNameLength {
		return Goal{}, fmt.Errorf("nama goal %d karakter: %w", count, domain.ErrInvalidGoalName)
	}
	if input.TargetAmount <= 0 || input.TargetAmount > value.MaxMoney {
		return Goal{}, fmt.Errorf("target goal %d: %w", input.TargetAmount, domain.ErrInvalidGoalTarget)
	}
	if input.TargetDate.IsZero() {
		return Goal{}, fmt.Errorf("tanggal target kosong: %w", domain.ErrInvalidGoalDate)
	}
	if input.ContributionPerPeriod < 0 || input.ContributionPerPeriod > value.MaxMoney {
		return Goal{}, fmt.Errorf("setoran periode %d: %w", input.ContributionPerPeriod, domain.ErrInvalidGoalContributionPerPeriod)
	}
	status := input.Status
	if status == "" {
		status = StatusActive
	}
	if !status.IsValid() {
		return Goal{}, fmt.Errorf("status goal %q: %w", status, domain.ErrInvalidGoalStatus)
	}
	updatedAt := input.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = input.CreatedAt
	}
	return Goal{
		id:                    input.ID,
		userID:                input.UserID,
		name:                  name,
		targetAmount:          input.TargetAmount,
		targetDate:            input.TargetDate,
		contributionPerPeriod: input.ContributionPerPeriod,
		budgetID:              input.BudgetID,
		status:                status,
		createdAt:             input.CreatedAt,
		updatedAt:             updatedAt,
	}, nil
}

func (g Goal) ID() uuid.UUID                      { return g.id }
func (g Goal) UserID() uuid.UUID                  { return g.userID }
func (g Goal) Name() string                       { return g.name }
func (g Goal) TargetAmount() value.Money          { return g.targetAmount }
func (g Goal) TargetDate() value.LocalDate        { return g.targetDate }
func (g Goal) ContributionPerPeriod() value.Money { return g.contributionPerPeriod }
func (g Goal) BudgetID() uuid.UUID                { return g.budgetID }
func (g Goal) HasBudget() bool                    { return g.budgetID != uuid.Nil }
func (g Goal) Status() Status                     { return g.status }
func (g Goal) IsActive() bool                     { return g.status == StatusActive }
func (g Goal) CreatedAt() time.Time               { return g.createdAt }
func (g Goal) UpdatedAt() time.Time               { return g.updatedAt }

type ContributionInput struct {
	ID             uuid.UUID
	GoalID         uuid.UUID
	UserID         uuid.UUID
	Amount         value.Money
	OccurredOn     value.LocalDate
	Note           string
	IdempotencyKey string
	CreatedAt      time.Time
}

type Contribution struct {
	id             uuid.UUID
	goalID         uuid.UUID
	userID         uuid.UUID
	amount         value.Money
	occurredOn     value.LocalDate
	note           string
	idempotencyKey string
	createdAt      time.Time
}

func NewContribution(input ContributionInput) (Contribution, error) {
	if input.ID == uuid.Nil || input.GoalID == uuid.Nil || input.UserID == uuid.Nil {
		return Contribution{}, fmt.Errorf("id setoran/goal/user kosong: %w", domain.ErrInvalidID)
	}
	if input.Amount <= 0 || input.Amount > value.MaxMoney {
		return Contribution{}, fmt.Errorf("jumlah setoran %d: %w", input.Amount, domain.ErrInvalidContributionAmount)
	}
	if input.OccurredOn.IsZero() {
		return Contribution{}, fmt.Errorf("tanggal setoran kosong: %w", domain.ErrInvalidLocalDate)
	}
	note := strings.TrimSpace(input.Note)
	if count := utf8.RuneCountInString(note); count > MaxNoteLength {
		return Contribution{}, fmt.Errorf("catatan setoran %d karakter: %w", count, domain.ErrContributionNoteTooLong)
	}
	if input.CreatedAt.IsZero() {
		return Contribution{}, fmt.Errorf("createdAt setoran kosong: %w", domain.ErrInvalidID)
	}
	return Contribution{
		id:             input.ID,
		goalID:         input.GoalID,
		userID:         input.UserID,
		amount:         input.Amount,
		occurredOn:     input.OccurredOn,
		note:           note,
		idempotencyKey: strings.TrimSpace(input.IdempotencyKey),
		createdAt:      input.CreatedAt,
	}, nil
}

func (c Contribution) ID() uuid.UUID               { return c.id }
func (c Contribution) GoalID() uuid.UUID           { return c.goalID }
func (c Contribution) UserID() uuid.UUID           { return c.userID }
func (c Contribution) Amount() value.Money         { return c.amount }
func (c Contribution) OccurredOn() value.LocalDate { return c.occurredOn }
func (c Contribution) Note() string                { return c.note }
func (c Contribution) IdempotencyKey() string      { return c.idempotencyKey }
func (c Contribution) CreatedAt() time.Time        { return c.createdAt }

type Progress struct {
	SavedAmount     value.Money
	RemainingAmount value.Money
	ProgressBps     int
	Achieved        bool
	Overdue         bool
	ShortfallAmount value.Money
}

func CalculateProgress(goal Goal, contributions []Contribution, referenceDate value.LocalDate) Progress {
	saved := value.Money(0)
	for _, contribution := range contributions {
		if contribution.GoalID() != goal.ID() {
			continue
		}
		saved = saved.Add(contribution.Amount())
	}
	remaining := value.Money(0)
	if goal.TargetAmount() > saved {
		remaining = goal.TargetAmount().Sub(saved)
	}
	achieved := saved >= goal.TargetAmount()
	progressBps := 10_000
	if !achieved {
		progressBps = floorBps(saved, goal.TargetAmount())
	}
	overdue := !achieved && !referenceDate.IsZero() && goal.TargetDate().Before(referenceDate)
	shortfall := value.Money(0)
	if overdue {
		shortfall = remaining
	}
	return Progress{
		SavedAmount:     saved,
		RemainingAmount: remaining,
		ProgressBps:     progressBps,
		Achieved:        achieved,
		Overdue:         overdue,
		ShortfallAmount: shortfall,
	}
}

func floorBps(saved, target value.Money) int {
	if saved <= 0 || target <= 0 {
		return 0
	}
	if saved >= target {
		return 10_000
	}
	numerator := new(big.Int).Mul(big.NewInt(saved.Int64()), big.NewInt(10_000))
	numerator.Quo(numerator, big.NewInt(target.Int64()))
	if numerator.Cmp(big.NewInt(10_000)) > 0 {
		return 10_000
	}
	return int(numerator.Int64())
}

// ReserveForPeriod menghitung porsi goal yang direservasi untuk budget pada periode berjalan.
func ReserveForPeriod(
	goal Goal,
	contributions []Contribution,
	periodStart, periodEnd value.LocalDate,
) value.Money {
	if !goal.IsActive() || !goal.HasBudget() || goal.ContributionPerPeriod() <= 0 {
		return 0
	}
	if periodStart.IsZero() || periodEnd.IsZero() || periodEnd.Before(periodStart) {
		return 0
	}
	if goal.TargetDate().Before(periodStart) {
		return 0
	}
	savedBefore := value.Money(0)
	for _, contribution := range contributions {
		if contribution.GoalID() != goal.ID() {
			continue
		}
		if contribution.OccurredOn().Before(periodStart) {
			savedBefore = savedBefore.Add(contribution.Amount())
		}
	}
	remainingAtStart := value.Money(0)
	if goal.TargetAmount() > savedBefore {
		remainingAtStart = goal.TargetAmount().Sub(savedBefore)
	}
	if remainingAtStart <= 0 {
		return 0
	}
	if !goal.TargetDate().After(periodEnd) {
		return remainingAtStart
	}
	if goal.ContributionPerPeriod() < remainingAtStart {
		return goal.ContributionPerPeriod()
	}
	return remainingAtStart
}
