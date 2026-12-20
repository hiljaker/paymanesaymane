package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type CreateExpenseInput struct {
	Amount        int64
	OccurredOn    string
	Category      string
	Note          string
	ReferenceDate *string
}

type UpdateExpenseInput struct {
	Amount        *int64
	OccurredOn    *string
	Category      *string
	Note          *string
	ReferenceDate *string
}

type ExpenseMutationResult struct {
	Expense *expense.Expense
	State   *engine.BudgetState
	Impact  *engine.ExpenseImpact
}

type ExpenseService struct {
	store *repository.Store
	now   func() time.Time
}

func NewExpenseService(store *repository.Store) *ExpenseService {
	return &ExpenseService{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *ExpenseService) List(ctx context.Context, userID, budgetID uuid.UUID) ([]expense.Expense, error) {
	if _, err := s.store.GetBudget(ctx, budgetID, userID); err != nil {
		return nil, budgetLookupError(err)
	}
	items, err := s.store.ListExpensesByBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *ExpenseService) Create(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	input CreateExpenseInput,
) (ExpenseMutationResult, error) {
	var result ExpenseMutationResult
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		budgetItem, err := tx.GetBudgetForUpdate(ctx, budgetID, userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		referenceDate, err := parseReferenceDate(input.ReferenceDate, s.now())
		if err != nil {
			return err
		}
		now := s.now().UTC()
		item, err := buildExpense(
			uuid.New(), budgetID, input.Amount, input.OccurredOn, input.Category, input.Note, now, now,
		)
		if err != nil {
			return err
		}
		if !budgetItem.Period().Contains(item.OccurredOn()) {
			return apperror.BadRequest(
				"EXPENSE_OUTSIDE_PERIOD",
				"Tanggal pengeluaran berada di luar periode anggaran.",
			)
		}

		existing, err := tx.ListExpensesByBudget(ctx, budgetID, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		reserved, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		beforeState, err := calculateState(budgetItem, existing, reserved, referenceDate)
		if err != nil {
			return err
		}
		if err := tx.CreateExpense(ctx, item); err != nil {
			return apperror.Internal(err)
		}
		afterExpenses := make([]expense.Expense, 0, len(existing)+1)
		afterExpenses = append(afterExpenses, existing...)
		afterExpenses = append(afterExpenses, item)
		afterState, err := calculateState(budgetItem, afterExpenses, reserved, referenceDate)
		if err != nil {
			return err
		}
		created := item
		result = ExpenseMutationResult{
			Expense: &created,
			State:   afterState,
			Impact:  engine.NewExpenseImpact(beforeState, afterState, referenceDate),
		}
		return nil
	})
	if err != nil {
		return ExpenseMutationResult{}, err
	}
	return result, nil
}

func (s *ExpenseService) Update(
	ctx context.Context,
	userID, expenseID uuid.UUID,
	input UpdateExpenseInput,
) (ExpenseMutationResult, error) {
	var result ExpenseMutationResult
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existingExpense, err := tx.GetExpenseForUser(ctx, expenseID, userID)
		if err != nil {
			return expenseLookupError(err)
		}
		if err := ensureExpenseNotImported(ctx, tx, existingExpense.ID()); err != nil {
			return err
		}
		budgetItem, err := tx.GetBudgetForUpdate(ctx, existingExpense.BudgetID(), userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		referenceDate, err := parseReferenceDate(input.ReferenceDate, s.now())
		if err != nil {
			return err
		}
		existingList, err := tx.ListExpensesByBudget(ctx, budgetItem.ID(), userID)
		if err != nil {
			return apperror.Internal(err)
		}
		reserved, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		beforeState, err := calculateState(budgetItem, existingList, reserved, referenceDate)
		if err != nil {
			return err
		}

		changed := input.Amount != nil || input.OccurredOn != nil || input.Category != nil || input.Note != nil
		if !changed {
			existingCopy := existingExpense
			result = ExpenseMutationResult{Expense: &existingCopy, State: beforeState}
			return nil
		}

		amount := existingExpense.Amount().Int64()
		if input.Amount != nil {
			amount = *input.Amount
		}
		occurredOn := existingExpense.OccurredOn().String()
		if input.OccurredOn != nil {
			occurredOn = *input.OccurredOn
		}
		category := string(existingExpense.Category())
		if input.Category != nil {
			category = *input.Category
		}
		note := existingExpense.Note()
		if input.Note != nil {
			note = *input.Note
		}
		now := s.now().UTC()
		updatedExpense, err := buildExpense(
			existingExpense.ID(), existingExpense.BudgetID(), amount, occurredOn, category, note,
			existingExpense.CreatedAt(), now,
		)
		if err != nil {
			return err
		}
		if !budgetItem.Period().Contains(updatedExpense.OccurredOn()) {
			return apperror.BadRequest(
				"EXPENSE_OUTSIDE_PERIOD",
				"Tanggal pengeluaran berada di luar periode anggaran.",
			)
		}
		if err := tx.UpdateExpense(ctx, updatedExpense); err != nil {
			return mapStoreWriteError(err, "Pengeluaran tidak ditemukan.")
		}

		afterExpenses := make([]expense.Expense, 0, len(existingList))
		for _, item := range existingList {
			if item.ID() == updatedExpense.ID() {
				afterExpenses = append(afterExpenses, updatedExpense)
				continue
			}
			afterExpenses = append(afterExpenses, item)
		}
		afterState, err := calculateState(budgetItem, afterExpenses, reserved, referenceDate)
		if err != nil {
			return err
		}
		updatedCopy := updatedExpense
		result = ExpenseMutationResult{
			Expense: &updatedCopy,
			State:   afterState,
			Impact:  engine.NewExpenseImpact(beforeState, afterState, referenceDate),
		}
		return nil
	})
	if err != nil {
		return ExpenseMutationResult{}, err
	}
	return result, nil
}

func (s *ExpenseService) Delete(
	ctx context.Context,
	userID, expenseID uuid.UUID,
	dateParam *string,
) (ExpenseMutationResult, error) {
	var result ExpenseMutationResult
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existingExpense, err := tx.GetExpenseForUser(ctx, expenseID, userID)
		if err != nil {
			return expenseLookupError(err)
		}
		if err := ensureExpenseNotImported(ctx, tx, existingExpense.ID()); err != nil {
			return err
		}
		budgetItem, err := tx.GetBudgetForUpdate(ctx, existingExpense.BudgetID(), userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		referenceDate, err := parseReferenceDate(dateParam, s.now())
		if err != nil {
			return err
		}
		existingList, err := tx.ListExpensesByBudget(ctx, budgetItem.ID(), userID)
		if err != nil {
			return apperror.Internal(err)
		}
		reservedBefore, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		beforeState, err := calculateState(budgetItem, existingList, reservedBefore, referenceDate)
		if err != nil {
			return err
		}
		if err := tx.DeleteExpense(ctx, existingExpense.ID(), existingExpense.BudgetID()); err != nil {
			return mapStoreWriteError(err, "Pengeluaran tidak ditemukan.")
		}
		afterExpenses := make([]expense.Expense, 0, len(existingList)-1)
		for _, item := range existingList {
			if item.ID() == existingExpense.ID() {
				continue
			}
			afterExpenses = append(afterExpenses, item)
		}
		reservedAfter, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		afterState, err := calculateState(budgetItem, afterExpenses, reservedAfter, referenceDate)
		if err != nil {
			return err
		}
		result = ExpenseMutationResult{
			State:  afterState,
			Impact: engine.NewExpenseImpact(beforeState, afterState, referenceDate),
		}
		return nil
	})
	if err != nil {
		return ExpenseMutationResult{}, err
	}
	return result, nil
}

func buildExpense(
	id, budgetID uuid.UUID,
	amount int64,
	occurredOnRaw, categoryRaw, note string,
	createdAt, updatedAt time.Time,
) (expense.Expense, error) {
	occurredOn, err := parseDateField(occurredOnRaw, "occurredOn")
	if err != nil {
		return expense.Expense{}, err
	}
	item, err := expense.New(expense.NewInput{
		ID:         id,
		BudgetID:   budgetID,
		Amount:     value.Money(amount),
		OccurredOn: occurredOn,
		Category:   value.ExpenseCategory(categoryRaw),
		Note:       note,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	})
	if err != nil {
		return expense.Expense{}, mapDomainError(err)
	}
	return item, nil
}

func expenseLookupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound("Pengeluaran tidak ditemukan.")
	}
	return apperror.Internal(err)
}

func ensureExpenseNotImported(ctx context.Context, tx *repository.Store, expenseID uuid.UUID) error {
	status, err := tx.GetExpenseImportBatchStatus(ctx, expenseID)
	if err != nil {
		return apperror.Internal(err)
	}
	if status == "committed" {
		return apperror.Conflict(
			"IMPORTED_EXPENSE_LOCKED",
			"Pengeluaran hasil impor tidak dapat diubah manual selama batch masih aktif. Gunakan undo batch impor.",
		)
	}
	return nil
}
