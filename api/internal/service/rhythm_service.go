package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/progress"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type RhythmService struct {
	store *repository.Store
	now   func() time.Time
}

func NewRhythmService(store *repository.Store) *RhythmService {
	return &RhythmService{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *RhythmService) CreateClosure(
	ctx context.Context,
	userID uuid.UUID,
	dateRaw string,
	referenceRaw *string,
) (value.LocalDate, bool, error) {
	date, err := parseDateField(dateRaw, "date")
	if err != nil {
		return value.LocalDate{}, false, err
	}
	referenceDate, err := parseReferenceDate(referenceRaw, s.now())
	if err != nil {
		return value.LocalDate{}, false, err
	}
	if !progress.CanCloseDate(date, referenceDate) {
		return value.LocalDate{}, false, apperror.BadRequest(
			"INVALID_CLOSURE_DATE",
			"Tanggal tutup buku harus hari ini atau maksimal 7 hari ke belakang.",
		)
	}
	created, err := s.store.CreateDayClosure(ctx, userID, date, s.now().UTC())
	if err != nil {
		return value.LocalDate{}, false, apperror.Internal(err)
	}
	return date, created, nil
}

func (s *RhythmService) DeleteClosure(ctx context.Context, userID uuid.UUID, dateRaw string) error {
	date, err := parseDateField(dateRaw, "date")
	if err != nil {
		return err
	}
	deleted, err := s.store.DeleteDayClosure(ctx, userID, date)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("Tutup buku tidak ditemukan.")
	}
	return nil
}

func (s *RhythmService) Progress(
	ctx context.Context,
	userID uuid.UUID,
	dateRaw *string,
) (*progress.Progress, error) {
	referenceDate, err := parseReferenceDate(dateRaw, s.now())
	if err != nil {
		return nil, err
	}
	budgets, err := s.store.ListBudgets(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	expenses, err := s.store.ListAllExpensesByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	closures, err := s.store.ListClosureDatesUpTo(ctx, userID, referenceDate)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	result, err := progress.CalculateProgress(progress.Input{
		ReferenceDate: referenceDate,
		ClosureDates:  closures,
		Budgets:       budgets,
		Expenses:      expenses,
	})
	if err != nil {
		return nil, mapDomainError(err)
	}
	return result, nil
}
