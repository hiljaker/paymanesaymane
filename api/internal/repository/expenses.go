package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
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
	return expenseFromRow(row)
}

func (s *Store) ListExpensesByBudget(ctx context.Context, budgetID, userID uuid.UUID) ([]expense.Expense, error) {
	rows, err := s.q.ListExpensesByBudgetForUser(ctx, sqlcgen.ListExpensesByBudgetForUserParams{
		BudgetID: budgetID,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list expenses by budget: %w", err)
	}
	return expensesFromRows(rows)
}

func (s *Store) ListAllExpensesByUser(ctx context.Context, userID uuid.UUID) ([]expense.Expense, error) {
	rows, err := s.q.ListAllExpensesByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list all expenses: %w", err)
	}
	return expensesFromRows(rows)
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

func expensesFromRows(rows []sqlcgen.Expense) ([]expense.Expense, error) {
	items := make([]expense.Expense, 0, len(rows))
	for _, row := range rows {
		item, err := expenseFromRow(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
