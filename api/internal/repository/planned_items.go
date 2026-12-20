package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func plannedItemFromRow(row sqlcgen.PlannedItem) (planned.Item, error) {
	startDate, err := localDateFromTime(row.StartDate)
	if err != nil {
		return planned.Item{}, err
	}
	endDate, err := optionalLocalDate(row.EndDate)
	if err != nil {
		return planned.Item{}, err
	}
	schedule, err := planned.NewSchedule(planned.ScheduleInput{
		Frequency: planned.Frequency(row.Frequency),
		Interval:  row.Interval,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return planned.Item{}, fmt.Errorf("rehydrate planned schedule %s: %w", row.ID, err)
	}
	item, err := planned.NewItem(planned.ItemInput{
		ID:        row.ID,
		UserID:    row.UserID,
		BudgetID:  uuidFromPG(row.BudgetID),
		Direction: planned.Direction(row.Direction),
		Name:      row.Name,
		Amount:    value.Money(row.Amount),
		Category:  value.ExpenseCategory(row.Category),
		Note:      row.Note,
		Schedule:  schedule,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	})
	if err != nil {
		return planned.Item{}, fmt.Errorf("rehydrate planned item %s: %w", row.ID, err)
	}
	return item, nil
}

func plannedItemsFromRows(rows []sqlcgen.PlannedItem) ([]planned.Item, error) {
	items := make([]planned.Item, 0, len(rows))
	for _, row := range rows {
		item, err := plannedItemFromRow(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func plannedExceptionFromRow(row sqlcgen.PlannedItemOccurrence) (planned.Exception, error) {
	date, err := localDateFromTime(row.OccurrenceDate)
	if err != nil {
		return planned.Exception{}, err
	}
	exception, err := planned.NewException(planned.ExceptionInput{
		ID:             row.ID,
		PlannedItemID:  row.PlannedItemID,
		OccurrenceDate: date,
		Status:         planned.ExceptionStatus(row.Status),
		ExpenseID:      uuidFromPG(row.ExpenseID),
		CreatedAt:      row.CreatedAt,
	})
	if err != nil {
		return planned.Exception{}, fmt.Errorf("rehydrate occurrence exception %s: %w", row.ID, err)
	}
	return exception, nil
}

func plannedExceptionsFromRows(rows []sqlcgen.PlannedItemOccurrence) ([]planned.Exception, error) {
	items := make([]planned.Exception, 0, len(rows))
	for _, row := range rows {
		item, err := plannedExceptionFromRow(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Store) CreatePlannedItem(ctx context.Context, item planned.Item) error {
	return s.q.CreatePlannedItem(ctx, sqlcgen.CreatePlannedItemParams{
		ID:        item.ID(),
		UserID:    item.UserID(),
		BudgetID:  pgUUIDFromUUID(item.BudgetID()),
		Direction: string(item.Direction()),
		Name:      item.Name(),
		Amount:    item.Amount().Int64(),
		Category:  string(item.Category()),
		Note:      item.Note(),
		Frequency: string(item.Schedule().Frequency()),
		Interval:  item.Schedule().Interval(),
		StartDate: timeFromLocalDate(item.Schedule().StartDate()),
		EndDate:   pgDateFromLocalDate(item.Schedule().EndDate()),
		CreatedAt: item.CreatedAt(),
		UpdatedAt: item.UpdatedAt(),
	})
}

func (s *Store) GetPlannedItem(ctx context.Context, id, userID uuid.UUID) (planned.Item, error) {
	row, err := s.q.GetPlannedItemByIDAndUser(ctx, sqlcgen.GetPlannedItemByIDAndUserParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return planned.Item{}, ErrNotFound
		}
		return planned.Item{}, fmt.Errorf("get planned item: %w", err)
	}
	return plannedItemFromRow(row)
}

func (s *Store) GetPlannedItemForUpdate(ctx context.Context, id, userID uuid.UUID) (planned.Item, error) {
	row, err := s.q.GetPlannedItemByIDAndUserForUpdate(ctx, sqlcgen.GetPlannedItemByIDAndUserForUpdateParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return planned.Item{}, ErrNotFound
		}
		return planned.Item{}, fmt.Errorf("get planned item for update: %w", err)
	}
	return plannedItemFromRow(row)
}

func (s *Store) ListPlannedItemsByUser(ctx context.Context, userID uuid.UUID) ([]planned.Item, error) {
	rows, err := s.q.ListPlannedItemsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list planned items: %w", err)
	}
	return plannedItemsFromRows(rows)
}

func (s *Store) ListPlannedItemsByBudgetAndUser(ctx context.Context, budgetID, userID uuid.UUID) ([]planned.Item, error) {
	rows, err := s.q.ListPlannedItemsByBudgetAndUser(ctx, sqlcgen.ListPlannedItemsByBudgetAndUserParams{
		BudgetID: pgUUIDFromUUID(budgetID), UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list planned items by budget: %w", err)
	}
	return plannedItemsFromRows(rows)
}

func (s *Store) UpdatePlannedItem(ctx context.Context, item planned.Item) error {
	rows, err := s.q.UpdatePlannedItem(ctx, sqlcgen.UpdatePlannedItemParams{
		ID:        item.ID(),
		UserID:    item.UserID(),
		BudgetID:  pgUUIDFromUUID(item.BudgetID()),
		Direction: string(item.Direction()),
		Name:      item.Name(),
		Amount:    item.Amount().Int64(),
		Category:  string(item.Category()),
		Note:      item.Note(),
		Frequency: string(item.Schedule().Frequency()),
		Interval:  item.Schedule().Interval(),
		StartDate: timeFromLocalDate(item.Schedule().StartDate()),
		EndDate:   pgDateFromLocalDate(item.Schedule().EndDate()),
		UpdatedAt: item.UpdatedAt(),
	})
	if err != nil {
		return fmt.Errorf("update planned item: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeletePlannedItem(ctx context.Context, id, userID uuid.UUID) error {
	rows, err := s.q.DeletePlannedItem(ctx, sqlcgen.DeletePlannedItemParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete planned item: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CountPaidOccurrencesByItem(ctx context.Context, itemID uuid.UUID) (int64, error) {
	count, err := s.q.CountPaidOccurrencesByItem(ctx, itemID)
	if err != nil {
		return 0, fmt.Errorf("count paid occurrences: %w", err)
	}
	return count, nil
}

func (s *Store) CreatePlannedOccurrence(ctx context.Context, exception planned.Exception) error {
	return s.q.CreatePlannedOccurrence(ctx, sqlcgen.CreatePlannedOccurrenceParams{
		ID:             exception.ID(),
		PlannedItemID:  exception.PlannedItemID(),
		OccurrenceDate: timeFromLocalDate(exception.OccurrenceDate()),
		Status:         string(exception.Status()),
		ExpenseID:      pgUUIDFromUUID(exception.ExpenseID()),
		CreatedAt:      exception.CreatedAt(),
	})
}

func (s *Store) GetPlannedOccurrence(ctx context.Context, itemID uuid.UUID, date value.LocalDate) (planned.Exception, error) {
	row, err := s.q.GetPlannedOccurrence(ctx, sqlcgen.GetPlannedOccurrenceParams{
		PlannedItemID: itemID, OccurrenceDate: timeFromLocalDate(date),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return planned.Exception{}, ErrNotFound
		}
		return planned.Exception{}, fmt.Errorf("get planned occurrence: %w", err)
	}
	return plannedExceptionFromRow(row)
}

func (s *Store) DeletePlannedOccurrence(ctx context.Context, itemID uuid.UUID, date value.LocalDate) error {
	rows, err := s.q.DeletePlannedOccurrence(ctx, sqlcgen.DeletePlannedOccurrenceParams{
		PlannedItemID: itemID, OccurrenceDate: timeFromLocalDate(date),
	})
	if err != nil {
		return fmt.Errorf("delete planned occurrence: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListPlannedOccurrencesByItem(ctx context.Context, itemID uuid.UUID) ([]planned.Exception, error) {
	rows, err := s.q.ListPlannedOccurrencesByItem(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("list planned occurrences by item: %w", err)
	}
	return plannedExceptionsFromRows(rows)
}

func (s *Store) ListPlannedOccurrencesByBudget(ctx context.Context, budgetID, userID uuid.UUID) ([]planned.Exception, error) {
	rows, err := s.q.ListPlannedOccurrencesByBudget(ctx, sqlcgen.ListPlannedOccurrencesByBudgetParams{
		BudgetID: pgUUIDFromUUID(budgetID), UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list planned occurrences by budget: %w", err)
	}
	return plannedExceptionsFromRows(rows)
}

func (s *Store) ListPlannedOccurrencesByUser(ctx context.Context, userID uuid.UUID) ([]planned.Exception, error) {
	rows, err := s.q.ListPlannedOccurrencesByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list planned occurrences by user: %w", err)
	}
	return plannedExceptionsFromRows(rows)
}
