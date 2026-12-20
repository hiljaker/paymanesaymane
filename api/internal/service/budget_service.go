package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type ActiveDaysInput struct {
	Type   string
	Custom []int
}

type CreateBudgetInput struct {
	Name           string
	Amount         int64
	StartDate      string
	EndDate        string
	ActiveDays     ActiveDaysInput
	AllocationMode string
}

type UpdateBudgetInput struct {
	Name           *string
	Amount         *int64
	StartDate      *string
	EndDate        *string
	ActiveDays     *ActiveDaysInput
	AllocationMode *string
}

type BudgetService struct {
	store *repository.Store
	now   func() time.Time
}

func NewBudgetService(store *repository.Store) *BudgetService {
	return &BudgetService{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *BudgetService) Create(ctx context.Context, userID uuid.UUID, input CreateBudgetInput) (budget.Budget, error) {
	name, amount, period, activeDays, mode, err := parseBudgetConfig(
		input.Name, input.Amount, input.StartDate, input.EndDate, input.ActiveDays, input.AllocationMode,
	)
	if err != nil {
		return budget.Budget{}, err
	}
	now := s.now().UTC()
	item, err := budget.New(budget.NewInput{
		ID:             uuid.New(),
		UserID:         userID,
		Name:           name,
		Amount:         amount,
		Period:         period,
		ActiveDays:     activeDays,
		AllocationMode: mode,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		return budget.Budget{}, mapDomainError(err)
	}
	if err := s.store.CreateBudget(ctx, item); err != nil {
		return budget.Budget{}, apperror.Internal(err)
	}
	return item, nil
}

func (s *BudgetService) List(ctx context.Context, userID uuid.UUID) ([]budget.Budget, error) {
	items, err := s.store.ListBudgets(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *BudgetService) Get(ctx context.Context, userID, budgetID uuid.UUID) (budget.Budget, error) {
	item, err := s.store.GetBudget(ctx, budgetID, userID)
	if err != nil {
		return budget.Budget{}, budgetLookupError(err)
	}
	return item, nil
}

func (s *BudgetService) Update(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	input UpdateBudgetInput,
) (budget.Budget, error) {
	var updated budget.Budget
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existing, err := tx.GetBudgetForUpdate(ctx, budgetID, userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if existing.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}

		name := existing.Name()
		if input.Name != nil {
			name = *input.Name
		}
		amount := existing.Amount().Int64()
		if input.Amount != nil {
			amount = *input.Amount
		}
		startRaw := existing.Period().StartDate().String()
		if input.StartDate != nil {
			startRaw = *input.StartDate
		}
		endRaw := existing.Period().EndDate().String()
		if input.EndDate != nil {
			endRaw = *input.EndDate
		}
		activeInput := ActiveDaysInput{
			Type:   string(existing.ActiveDays().Kind()),
			Custom: existing.ActiveDays().CustomDays(),
		}
		if input.ActiveDays != nil {
			activeInput = *input.ActiveDays
		}
		mode := string(existing.AllocationMode())
		if input.AllocationMode != nil {
			mode = *input.AllocationMode
		}

		parsedName, parsedAmount, period, activeDays, parsedMode, err := parseBudgetConfig(
			name, amount, startRaw, endRaw, activeInput, mode,
		)
		if err != nil {
			return err
		}
		outside, err := tx.CountExpensesOutsidePeriod(ctx, budgetID, period.StartDate(), period.EndDate())
		if err != nil {
			return apperror.Internal(err)
		}
		if outside > 0 {
			return apperror.BadRequest(
				"PERIOD_EXCLUDES_EXPENSES",
				"Periode baru tidak mencakup semua pengeluaran yang sudah tercatat.",
			)
		}
		now := s.now().UTC()
		updatedItem, err := budget.New(budget.NewInput{
			ID:             existing.ID(),
			UserID:         existing.UserID(),
			Name:           parsedName,
			Amount:         parsedAmount,
			Period:         period,
			ActiveDays:     activeDays,
			AllocationMode: parsedMode,
			CreatedAt:      existing.CreatedAt(),
			UpdatedAt:      now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.UpdateBudget(ctx, updatedItem); err != nil {
			return mapStoreWriteError(err, "Anggaran tidak ditemukan.")
		}
		updated = updatedItem
		return nil
	})
	if err != nil {
		return budget.Budget{}, err
	}
	return updated, nil
}

func (s *BudgetService) Delete(ctx context.Context, userID, budgetID uuid.UUID) error {
	if err := s.store.DeleteBudget(ctx, budgetID, userID); err != nil {
		return budgetLookupError(err)
	}
	return nil
}

func (s *BudgetService) Complete(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	dateParam *string,
) (budget.Budget, error) {
	var result budget.Budget
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existing, err := tx.GetBudgetForUpdate(ctx, budgetID, userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if existing.IsClosed() {
			result = existing
			return nil
		}
		referenceDate, err := parseReferenceDate(dateParam, s.now().UTC())
		if err != nil {
			return err
		}
		if referenceDate.Before(existing.Period().StartDate()) {
			return apperror.BadRequest("BUDGET_NOT_STARTED", "Periode anggaran belum dimulai.")
		}
		if referenceDate.After(existing.Period().EndDate()) {
			return apperror.BadRequest("BUDGET_PERIOD_ELAPSED", "Periode anggaran sudah berakhir.")
		}
		now := s.now().UTC()
		if err := existing.Close(now); err != nil {
			return mapDomainError(err)
		}
		if err := tx.CloseBudget(ctx, budgetID, userID, now); err != nil {
			return mapStoreWriteError(err, "Anggaran tidak ditemukan.")
		}
		result = existing
		return nil
	})
	if err != nil {
		return budget.Budget{}, err
	}
	return result, nil
}

func (s *BudgetService) State(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	dateParam *string,
) (*engine.BudgetState, error) {
	item, err := s.store.GetBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, budgetLookupError(err)
	}
	referenceDate, err := parseReferenceDate(dateParam, s.now().UTC())
	if err != nil {
		return nil, err
	}
	expenses, err := s.store.ListExpensesByBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	reserved, err := loadReserved(ctx, s.store, item, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return calculateState(item, expenses, reserved, referenceDate)
}

func (s *BudgetService) Preview(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	amount int64,
	dateParam *string,
) (*engine.PreviewResult, error) {
	if amount <= 0 || amount > value.MaxMoney.Int64() {
		return nil, apperror.BadRequest("INVALID_PREVIEW_AMOUNT", "Nominal pratinjau harus lebih dari 0.")
	}
	item, err := s.store.GetBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, budgetLookupError(err)
	}
	if item.IsClosed() {
		return nil, apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
	}
	referenceDate, err := parseReferenceDate(dateParam, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if !item.Period().Contains(referenceDate) {
		return nil, apperror.BadRequest("PREVIEW_OUTSIDE_PERIOD", "Tanggal pratinjau berada di luar periode anggaran.")
	}
	expenses, err := s.store.ListExpensesByBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	reserved, err := loadReserved(ctx, s.store, item, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	beforeState, err := calculateState(item, expenses, reserved, referenceDate)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	hypothetical, err := expense.New(expense.NewInput{
		ID: uuid.New(), BudgetID: budgetID, Amount: value.Money(amount),
		OccurredOn: referenceDate, Category: value.CategoryOther, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		return nil, mapDomainError(err)
	}
	afterExpenses := make([]expense.Expense, 0, len(expenses)+1)
	afterExpenses = append(afterExpenses, expenses...)
	afterExpenses = append(afterExpenses, hypothetical)
	afterState, err := calculateState(item, afterExpenses, reserved, referenceDate)
	if err != nil {
		return nil, err
	}
	result := engine.NewPreview(beforeState, afterState, referenceDate, value.Money(amount))
	if result == nil {
		return nil, apperror.Internal(errors.New("preview result nil"))
	}
	return result, nil
}

func calculateState(
	item budget.Budget,
	expenses []expense.Expense,
	reserved value.Money,
	referenceDate value.LocalDate,
) (*engine.BudgetState, error) {
	state, err := engine.CalculateBudgetState(engine.Facts{
		Budget:        &item,
		Expenses:      expenses,
		Reserved:      reserved,
		ReferenceDate: referenceDate,
	})
	if err != nil {
		return nil, mapDomainError(err)
	}
	return state, nil
}

func parseBudgetConfig(
	name string,
	amount int64,
	startRaw, endRaw string,
	activeInput ActiveDaysInput,
	modeRaw string,
) (string, value.Money, value.BudgetPeriod, value.ActiveDays, value.AllocationMode, error) {
	startDate, err := parseDateField(startRaw, "startDate")
	if err != nil {
		return "", 0, value.BudgetPeriod{}, value.ActiveDays{}, "", err
	}
	endDate, err := parseDateField(endRaw, "endDate")
	if err != nil {
		return "", 0, value.BudgetPeriod{}, value.ActiveDays{}, "", err
	}
	period, err := value.NewBudgetPeriod(startDate, endDate)
	if err != nil {
		return "", 0, value.BudgetPeriod{}, value.ActiveDays{}, "", mapDomainError(err)
	}
	activeDays, err := value.NewActiveDays(value.ActiveDaysType(activeInput.Type), activeInput.Custom)
	if err != nil {
		return "", 0, value.BudgetPeriod{}, value.ActiveDays{}, "", mapDomainError(err)
	}
	mode := value.AllocationMode(modeRaw)
	if !mode.IsValid() {
		return "", 0, value.BudgetPeriod{}, value.ActiveDays{}, "", mapDomainError(
			fmt.Errorf("mode alokasi %q: %w", modeRaw, domain.ErrInvalidAllocationMode),
		)
	}
	return name, value.Money(amount), period, activeDays, mode, nil
}

func budgetLookupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound("Anggaran tidak ditemukan.")
	}
	return apperror.Internal(err)
}

func mapStoreWriteError(err error, message string) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound(message)
	}
	return apperror.Internal(err)
}
