package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/password"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type ExportData struct {
	ExportedAt              time.Time
	Budgets                 []budget.Budget
	Expenses                []expense.Expense
	DayClosures             []value.LocalDate
	PlannedItems            []planned.Item
	Goals                   []goal.Goal
	GoalContributions       []goal.Contribution
	ImportBatches           []repository.ImportBatch
	NotificationPreferences []repository.NotificationPreferences
}

type AccountService struct {
	store *repository.Store
	now   func() time.Time
}

func NewAccountService(store *repository.Store) *AccountService {
	return &AccountService{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *AccountService) Export(ctx context.Context, userID uuid.UUID) (ExportData, error) {
	budgets, err := s.store.ListBudgets(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	expenses, err := s.store.ListAllExpensesByUser(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	closures, err := s.store.ListAllClosureDates(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	plannedItems, err := s.store.ListPlannedItemsByUser(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	goals, err := s.store.ListGoalsByUser(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	contributions, err := s.store.ListGoalContributionsByUser(ctx, userID)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	importBatches, err := s.store.ListImportBatchesByUser(ctx, userID, nil, 10000, 0)
	if err != nil {
		return ExportData{}, apperror.Internal(err)
	}
	preferences := make([]repository.NotificationPreferences, 0, 1)
	if pref, err := s.store.GetNotificationPreferences(ctx, userID); err == nil {
		preferences = append(preferences, pref)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return ExportData{}, apperror.Internal(err)
	}
	return ExportData{
		ExportedAt:              s.now().UTC(),
		Budgets:                 budgets,
		Expenses:                expenses,
		DayClosures:             closures,
		PlannedItems:            plannedItems,
		Goals:                   goals,
		GoalContributions:       contributions,
		ImportBatches:           importBatches,
		NotificationPreferences: preferences,
	}, nil
}

func (s *AccountService) ExportBudgetCSV(ctx context.Context, userID, budgetID uuid.UUID) ([]byte, error) {
	if _, err := s.store.GetBudget(ctx, budgetID, userID); err != nil {
		return nil, budgetLookupError(err)
	}
	expenses, err := s.store.ListExpensesByBudget(ctx, budgetID, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{"occurredOn", "category", "amount", "note"}); err != nil {
		return nil, apperror.Internal(fmt.Errorf("tulis header csv: %w", err))
	}
	for _, item := range expenses {
		record := []string{
			item.OccurredOn().String(),
			string(item.Category()),
			strconv.FormatInt(item.Amount().Int64(), 10),
			item.Note(),
		}
		if err := writer.Write(record); err != nil {
			return nil, apperror.Internal(fmt.Errorf("tulis baris csv: %w", err))
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, apperror.Internal(fmt.Errorf("flush csv: %w", err))
	}
	return buffer.Bytes(), nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, userID uuid.UUID, plainPassword string) error {
	if strings.TrimSpace(plainPassword) == "" {
		return apperror.BadRequest("INVALID_CURRENT_PASSWORD", "Kata sandi saat ini salah.")
	}
	record, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.Unauthorized("Sesi tidak valid.")
		}
		return apperror.Internal(err)
	}
	ok, err := password.Verify(plainPassword, record.PasswordHash)
	if err != nil || !ok {
		return apperror.BadRequest("INVALID_CURRENT_PASSWORD", "Kata sandi saat ini salah.")
	}
	if err := s.store.DeleteUser(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.Unauthorized("Sesi tidak valid.")
		}
		return apperror.Internal(err)
	}
	return nil
}
