package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func customDaysForStorage(activeDays value.ActiveDays) []int {
	if activeDays.Kind() != value.ActiveDaysCustom {
		return nil
	}
	return activeDays.CustomDays()
}

func (s *Store) CreateBudget(ctx context.Context, item budget.Budget) error {
	var closedAt *time.Time
	if closed, ok := item.ClosedAt(); ok {
		closedAt = &closed
	}
	return s.q.CreateBudget(ctx, sqlcgen.CreateBudgetParams{
		ID:               item.ID(),
		UserID:           item.UserID(),
		Name:             item.Name(),
		Amount:           item.Amount().Int64(),
		StartDate:        timeFromLocalDate(item.Period().StartDate()),
		EndDate:          timeFromLocalDate(item.Period().EndDate()),
		ActiveDaysType:   string(item.ActiveDays().Kind()),
		ActiveDaysCustom: customDaysForStorage(item.ActiveDays()),
		AllocationMode:   string(item.AllocationMode()),
		ClosedAt:         timestamptzFromTimePtr(closedAt),
		CreatedAt:        item.CreatedAt(),
		UpdatedAt:        item.UpdatedAt(),
	})
}

func (s *Store) GetBudget(ctx context.Context, id, userID uuid.UUID) (budget.Budget, error) {
	row, err := s.q.GetBudgetByIDAndUser(ctx, sqlcgen.GetBudgetByIDAndUserParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return budget.Budget{}, ErrNotFound
		}
		return budget.Budget{}, fmt.Errorf("get budget: %w", err)
	}
	return budgetFromRow(row)
}

func (s *Store) GetBudgetForUpdate(ctx context.Context, id, userID uuid.UUID) (budget.Budget, error) {
	row, err := s.q.GetBudgetByIDAndUserForUpdate(ctx, sqlcgen.GetBudgetByIDAndUserForUpdateParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return budget.Budget{}, ErrNotFound
		}
		return budget.Budget{}, fmt.Errorf("get budget for update: %w", err)
	}
	return budgetFromRow(row)
}

func (s *Store) ListBudgets(ctx context.Context, userID uuid.UUID) ([]budget.Budget, error) {
	rows, err := s.q.ListBudgetsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}
	budgets := make([]budget.Budget, 0, len(rows))
	for _, row := range rows {
		item, err := budgetFromRow(row)
		if err != nil {
			return nil, err
		}
		budgets = append(budgets, item)
	}
	return budgets, nil
}

func (s *Store) UpdateBudget(ctx context.Context, item budget.Budget) error {
	rows, err := s.q.UpdateBudget(ctx, sqlcgen.UpdateBudgetParams{
		ID:               item.ID(),
		UserID:           item.UserID(),
		Name:             item.Name(),
		Amount:           item.Amount().Int64(),
		StartDate:        timeFromLocalDate(item.Period().StartDate()),
		EndDate:          timeFromLocalDate(item.Period().EndDate()),
		ActiveDaysType:   string(item.ActiveDays().Kind()),
		ActiveDaysCustom: customDaysForStorage(item.ActiveDays()),
		AllocationMode:   string(item.AllocationMode()),
		UpdatedAt:        item.UpdatedAt(),
	})
	if err != nil {
		return fmt.Errorf("update budget: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CloseBudget(ctx context.Context, id, userID uuid.UUID, closedAt time.Time) error {
	rows, err := s.q.CloseBudget(ctx, sqlcgen.CloseBudgetParams{
		ID:       id,
		UserID:   userID,
		ClosedAt: timestamptzFromTimePtr(&closedAt),
	})
	if err != nil {
		return fmt.Errorf("close budget: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteBudget(ctx context.Context, id, userID uuid.UUID) error {
	rows, err := s.q.DeleteBudget(ctx, sqlcgen.DeleteBudgetParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete budget: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CountExpensesOutsidePeriod(ctx context.Context, budgetID uuid.UUID, start, end value.LocalDate) (int64, error) {
	count, err := s.q.CountExpensesOutsidePeriod(ctx, sqlcgen.CountExpensesOutsidePeriodParams{
		BudgetID:     budgetID,
		OccurredOn:   timeFromLocalDate(start),
		OccurredOn_2: timeFromLocalDate(end),
	})
	if err != nil {
		return 0, fmt.Errorf("count expenses outside period: %w", err)
	}
	return count, nil
}
