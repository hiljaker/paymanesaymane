package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func goalFromRow(row sqlcgen.Goal) (goal.Goal, error) {
	targetDate, err := localDateFromTime(row.TargetDate)
	if err != nil {
		return goal.Goal{}, err
	}
	item, err := goal.New(goal.GoalInput{
		ID:                    row.ID,
		UserID:                row.UserID,
		Name:                  row.Name,
		TargetAmount:          value.Money(row.TargetAmount),
		TargetDate:            targetDate,
		ContributionPerPeriod: value.Money(row.ContributionPerPeriod),
		BudgetID:              uuidFromPG(row.BudgetID),
		Status:                goal.Status(row.Status),
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
	})
	if err != nil {
		return goal.Goal{}, fmt.Errorf("rehydrate goal %s: %w", row.ID, err)
	}
	return item, nil
}

func goalsFromRows(rows []sqlcgen.Goal) ([]goal.Goal, error) {
	items := make([]goal.Goal, 0, len(rows))
	for _, row := range rows {
		item, err := goalFromRow(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func goalContributionFromRow(row sqlcgen.GoalContribution) (goal.Contribution, error) {
	occurredOn, err := localDateFromTime(row.OccurredOn)
	if err != nil {
		return goal.Contribution{}, err
	}
	key := ""
	if row.IdempotencyKey != nil {
		key = *row.IdempotencyKey
	}
	item, err := goal.NewContribution(goal.ContributionInput{
		ID:             row.ID,
		GoalID:         row.GoalID,
		UserID:         row.UserID,
		Amount:         value.Money(row.Amount),
		OccurredOn:     occurredOn,
		Note:           row.Note,
		IdempotencyKey: key,
		CreatedAt:      row.CreatedAt,
	})
	if err != nil {
		return goal.Contribution{}, fmt.Errorf("rehydrate contribution %s: %w", row.ID, err)
	}
	return item, nil
}

func goalContributionsFromRows(rows []sqlcgen.GoalContribution) ([]goal.Contribution, error) {
	items := make([]goal.Contribution, 0, len(rows))
	for _, row := range rows {
		item, err := goalContributionFromRow(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Store) CreateGoal(ctx context.Context, item goal.Goal) error {
	return s.q.CreateGoal(ctx, sqlcgen.CreateGoalParams{
		ID:                    item.ID(),
		UserID:                item.UserID(),
		Name:                  item.Name(),
		TargetAmount:          item.TargetAmount().Int64(),
		TargetDate:            timeFromLocalDate(item.TargetDate()),
		ContributionPerPeriod: item.ContributionPerPeriod().Int64(),
		BudgetID:              pgUUIDFromUUID(item.BudgetID()),
		Status:                string(item.Status()),
		CreatedAt:             item.CreatedAt(),
		UpdatedAt:             item.UpdatedAt(),
	})
}

func (s *Store) GetGoal(ctx context.Context, id, userID uuid.UUID) (goal.Goal, error) {
	row, err := s.q.GetGoalByIDAndUser(ctx, sqlcgen.GetGoalByIDAndUserParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return goal.Goal{}, ErrNotFound
		}
		return goal.Goal{}, fmt.Errorf("get goal: %w", err)
	}
	return goalFromRow(row)
}

func (s *Store) GetGoalForUpdate(ctx context.Context, id, userID uuid.UUID) (goal.Goal, error) {
	row, err := s.q.GetGoalByIDAndUserForUpdate(ctx, sqlcgen.GetGoalByIDAndUserForUpdateParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return goal.Goal{}, ErrNotFound
		}
		return goal.Goal{}, fmt.Errorf("get goal for update: %w", err)
	}
	return goalFromRow(row)
}

func (s *Store) ListGoalsByUser(ctx context.Context, userID uuid.UUID) ([]goal.Goal, error) {
	rows, err := s.q.ListGoalsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	return goalsFromRows(rows)
}

func (s *Store) ListGoalsByBudgetAndUser(ctx context.Context, budgetID, userID uuid.UUID) ([]goal.Goal, error) {
	rows, err := s.q.ListGoalsByBudgetAndUser(ctx, sqlcgen.ListGoalsByBudgetAndUserParams{
		BudgetID: pgUUIDFromUUID(budgetID), UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list goals by budget: %w", err)
	}
	return goalsFromRows(rows)
}

func (s *Store) UpdateGoal(ctx context.Context, item goal.Goal) error {
	rows, err := s.q.UpdateGoal(ctx, sqlcgen.UpdateGoalParams{
		ID:                    item.ID(),
		UserID:                item.UserID(),
		Name:                  item.Name(),
		TargetAmount:          item.TargetAmount().Int64(),
		TargetDate:            timeFromLocalDate(item.TargetDate()),
		ContributionPerPeriod: item.ContributionPerPeriod().Int64(),
		BudgetID:              pgUUIDFromUUID(item.BudgetID()),
		Status:                string(item.Status()),
		UpdatedAt:             item.UpdatedAt(),
	})
	if err != nil {
		return fmt.Errorf("update goal: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteGoal(ctx context.Context, id, userID uuid.UUID) error {
	rows, err := s.q.DeleteGoal(ctx, sqlcgen.DeleteGoalParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete goal: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateGoalContribution(ctx context.Context, item goal.Contribution) error {
	var key *string
	if item.IdempotencyKey() != "" {
		value := item.IdempotencyKey()
		key = &value
	}
	return s.q.CreateGoalContribution(ctx, sqlcgen.CreateGoalContributionParams{
		ID:             item.ID(),
		GoalID:         item.GoalID(),
		UserID:         item.UserID(),
		Amount:         item.Amount().Int64(),
		OccurredOn:     timeFromLocalDate(item.OccurredOn()),
		Note:           item.Note(),
		IdempotencyKey: key,
		CreatedAt:      item.CreatedAt(),
	})
}

func (s *Store) GetGoalContribution(ctx context.Context, id, userID uuid.UUID) (goal.Contribution, error) {
	row, err := s.q.GetGoalContributionByIDAndUser(ctx, sqlcgen.GetGoalContributionByIDAndUserParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return goal.Contribution{}, ErrNotFound
		}
		return goal.Contribution{}, fmt.Errorf("get goal contribution: %w", err)
	}
	return goalContributionFromRow(row)
}

func (s *Store) GetGoalContributionByIdempotencyKey(ctx context.Context, userID uuid.UUID, key string) (goal.Contribution, error) {
	row, err := s.q.GetGoalContributionByIdempotencyKey(ctx, sqlcgen.GetGoalContributionByIdempotencyKeyParams{
		UserID: userID, IdempotencyKey: &key,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return goal.Contribution{}, ErrNotFound
		}
		return goal.Contribution{}, fmt.Errorf("get goal contribution by key: %w", err)
	}
	return goalContributionFromRow(row)
}

func (s *Store) ListGoalContributionsByGoal(ctx context.Context, goalID, userID uuid.UUID) ([]goal.Contribution, error) {
	rows, err := s.q.ListGoalContributionsByGoal(ctx, sqlcgen.ListGoalContributionsByGoalParams{GoalID: goalID, UserID: userID})
	if err != nil {
		return nil, fmt.Errorf("list goal contributions: %w", err)
	}
	return goalContributionsFromRows(rows)
}

func (s *Store) ListGoalContributionsByUser(ctx context.Context, userID uuid.UUID) ([]goal.Contribution, error) {
	rows, err := s.q.ListGoalContributionsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list all goal contributions: %w", err)
	}
	return goalContributionsFromRows(rows)
}

func (s *Store) DeleteGoalContribution(ctx context.Context, id, goalID, userID uuid.UUID) error {
	rows, err := s.q.DeleteGoalContribution(ctx, sqlcgen.DeleteGoalContributionParams{ID: id, GoalID: goalID, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete goal contribution: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
