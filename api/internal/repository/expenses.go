package repository

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func (s *Store) CreateExpense(ctx context.Context, item expense.Expense) error {
	return s.q.CreateExpense(ctx, sqlcgen.CreateExpenseParams{
		ID:         item.ID(),
		BudgetID:   item.BudgetID(),
		Amount:     item.Amount().Int64(),
		OccurredOn: timeFromLocalDate(item.OccurredOn()),
		Category:   string(item.Category()),
		Note:       item.Note(),
		CreatedAt:  item.CreatedAt(),
		UpdatedAt:  item.UpdatedAt(),
	})
}

func (s *Store) GetExpenseForUser(ctx context.Context, id, userID uuid.UUID) (expense.Expense, error) {
	row, err := s.q.GetExpenseByIDForUser(ctx, sqlcgen.GetExpenseByIDForUserParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return expense.Expense{}, ErrNotFound
		}
		return expense.Expense{}, fmt.Errorf("get expense: %w", err)
	}
	return expenseFromColumns(row.ID, row.BudgetID, row.Amount, row.OccurredOn, row.Category, row.Note, row.CreatedAt, row.UpdatedAt)
}

func (s *Store) ListExpensesByBudget(ctx context.Context, budgetID, userID uuid.UUID) ([]expense.Expense, error) {
	rows, err := s.q.ListExpensesByBudgetForUser(ctx, sqlcgen.ListExpensesByBudgetForUserParams{
		BudgetID: budgetID,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list expenses by budget: %w", err)
	}
	items := make([]expense.Expense, 0, len(rows))
	for _, row := range rows {
		item, err := expenseFromColumns(row.ID, row.BudgetID, row.Amount, row.OccurredOn, row.Category, row.Note, row.CreatedAt, row.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Store) ListAllExpensesByUser(ctx context.Context, userID uuid.UUID) ([]expense.Expense, error) {
	rows, err := s.q.ListAllExpensesByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list all expenses: %w", err)
	}
	items := make([]expense.Expense, 0, len(rows))
	for _, row := range rows {
		item, err := expenseFromColumns(row.ID, row.BudgetID, row.Amount, row.OccurredOn, row.Category, row.Note, row.CreatedAt, row.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Store) UpdateExpense(ctx context.Context, item expense.Expense) error {
	rows, err := s.q.UpdateExpense(ctx, sqlcgen.UpdateExpenseParams{
		ID:         item.ID(),
		BudgetID:   item.BudgetID(),
		Amount:     item.Amount().Int64(),
		OccurredOn: timeFromLocalDate(item.OccurredOn()),
		Category:   string(item.Category()),
		Note:       item.Note(),
		UpdatedAt:  item.UpdatedAt(),
	})
	if err != nil {
		return fmt.Errorf("update expense: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteExpense(ctx context.Context, id, budgetID uuid.UUID) error {
	rows, err := s.q.DeleteExpense(ctx, sqlcgen.DeleteExpenseParams{ID: id, BudgetID: budgetID})
	if err != nil {
		return fmt.Errorf("delete expense: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func expenseFromColumns(
	id, budgetID uuid.UUID,
	amount int64,
	occurredOn time.Time,
	category, note string,
	createdAt, updatedAt time.Time,
) (expense.Expense, error) {
	occurred, err := localDateFromTime(occurredOn)
	if err != nil {
		return expense.Expense{}, err
	}
	return expense.New(expense.NewInput{
		ID: id, BudgetID: budgetID, Amount: value.Money(amount), OccurredOn: occurred,
		Category: value.ExpenseCategory(category), Note: note, CreatedAt: createdAt, UpdatedAt: updatedAt,
	})
}
