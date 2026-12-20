package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

func (s *Store) CreateDayClosure(ctx context.Context, userID uuid.UUID, date value.LocalDate, now time.Time) (bool, error) {
	rows, err := s.q.CreateDayClosure(ctx, sqlcgen.CreateDayClosureParams{
		ID:        uuid.New(),
		UserID:    userID,
		LocalDate: timeFromLocalDate(date),
		CreatedAt: now,
	})
	if err != nil {
		return false, fmt.Errorf("create day closure: %w", err)
	}
	return rows > 0, nil
}

func (s *Store) DeleteDayClosure(ctx context.Context, userID uuid.UUID, date value.LocalDate) (bool, error) {
	rows, err := s.q.DeleteDayClosureByUserAndDate(ctx, sqlcgen.DeleteDayClosureByUserAndDateParams{
		UserID:    userID,
		LocalDate: timeFromLocalDate(date),
	})
	if err != nil {
		return false, fmt.Errorf("delete day closure: %w", err)
	}
	return rows > 0, nil
}

func (s *Store) ListClosureDatesUpTo(ctx context.Context, userID uuid.UUID, date value.LocalDate) ([]value.LocalDate, error) {
	rows, err := s.q.ListDayClosuresByUserUpTo(ctx, sqlcgen.ListDayClosuresByUserUpToParams{
		UserID:    userID,
		LocalDate: timeFromLocalDate(date),
	})
	if err != nil {
		return nil, fmt.Errorf("list closures up to: %w", err)
	}
	return closureDatesFromRows(rows)
}

func (s *Store) ListAllClosureDates(ctx context.Context, userID uuid.UUID) ([]value.LocalDate, error) {
	rows, err := s.q.ListDayClosuresByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list all closures: %w", err)
	}
	return closureDatesFromRows(rows)
}

func closureDatesFromRows(rows []sqlcgen.DayClosure) ([]value.LocalDate, error) {
	dates := make([]value.LocalDate, 0, len(rows))
	for _, row := range rows {
		date, err := localDateFromTime(row.LocalDate)
		if err != nil {
			return nil, err
		}
		dates = append(dates, date)
	}
	return dates, nil
}
