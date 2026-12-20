package seed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/password"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

const (
	DemoEmail      = "demo@paymanesaymane.test"
	DemoAmount     = value.Money(3_000_000)
	demoBudgetName = "Demo Bulanan"
)

type Summary struct {
	Email           string
	UserID          uuid.UUID
	BudgetID        uuid.UUID
	CreatedUser     bool
	CreatedBudget   bool
	CreatedExpenses int
	CreatedClosures int
}

func Run(ctx context.Context, store *repository.Store, plainPassword string) (Summary, error) {
	now := time.Now().UTC()
	today, err := value.NewLocalDate(now.Year(), now.Month(), now.Day())
	if err != nil {
		return Summary{}, fmt.Errorf("tanggal hari ini: %w", err)
	}

	var summary Summary
	summary.Email = DemoEmail

	user, err := store.GetUserByEmail(ctx, DemoEmail)
	switch {
	case err == nil:
		summary.UserID = user.ID
	case errors.Is(err, repository.ErrNotFound):
		passwordHash, hashErr := password.Hash(plainPassword)
		if hashErr != nil {
			return Summary{}, fmt.Errorf("hash password seed: %w", hashErr)
		}
		summary.UserID = uuid.New()
		if createErr := store.CreateUser(ctx, summary.UserID, DemoEmail, passwordHash, now); createErr != nil {
			return Summary{}, fmt.Errorf("buat user demo: %w", createErr)
		}
		summary.CreatedUser = true
	default:
		return Summary{}, fmt.Errorf("cari user demo: %w", err)
	}

	budgetName := fmt.Sprintf("%s %s", demoBudgetName, today.String()[:7])
	budgetItems, err := store.ListBudgets(ctx, summary.UserID)
	if err != nil {
		return Summary{}, fmt.Errorf("daftar budget demo: %w", err)
	}
	var demoBudget *budget.Budget
	for i := range budgetItems {
		if budgetItems[i].Name() == budgetName {
			demoBudget = &budgetItems[i]
			break
		}
	}
	if demoBudget == nil {
		startTime := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		endTime := startTime.AddDate(0, 1, -1)
		startDate, dateErr := value.NewLocalDate(startTime.Year(), startTime.Month(), startTime.Day())
		if dateErr != nil {
			return Summary{}, dateErr
		}
		endDate, dateErr := value.NewLocalDate(endTime.Year(), endTime.Month(), endTime.Day())
		if dateErr != nil {
			return Summary{}, dateErr
		}
		period, periodErr := value.NewBudgetPeriod(startDate, endDate)
		if periodErr != nil {
			return Summary{}, fmt.Errorf("periode demo: %w", periodErr)
		}
		activeDays, activeErr := value.NewActiveDays(value.ActiveDaysEveryDay, nil)
		if activeErr != nil {
			return Summary{}, activeErr
		}
		createdBudget, budgetErr := budget.New(budget.NewInput{
			ID:             uuid.New(),
			UserID:         summary.UserID,
			Name:           budgetName,
			Amount:         DemoAmount,
			Period:         period,
			ActiveDays:     activeDays,
			AllocationMode: value.AllocationModeCarryForward,
			CreatedAt:      now,
			UpdatedAt:      now,
		})
		if budgetErr != nil {
			return Summary{}, fmt.Errorf("buat budget demo: %w", budgetErr)
		}
		if createErr := store.CreateBudget(ctx, createdBudget); createErr != nil {
			return Summary{}, fmt.Errorf("simpan budget demo: %w", createErr)
		}
		demoBudget = &createdBudget
		summary.CreatedBudget = true
	}
	summary.BudgetID = demoBudget.ID()

	existingExpenses, err := store.ListExpensesByBudget(ctx, demoBudget.ID(), summary.UserID)
	if err != nil {
		return Summary{}, fmt.Errorf("daftar expense demo: %w", err)
	}
	if len(existingExpenses) == 0 {
		startDate := demoBudget.Period().StartDate()
		yesterday := today.AddDays(-1)
		if yesterday.Before(startDate) {
			yesterday = startDate
		}
		drafts := []struct {
			amount   value.Money
			date     value.LocalDate
			category value.ExpenseCategory
			note     string
		}{
			{amount: 25_000, date: today, category: value.CategoryFood, note: "Makan siang demo"},
			{amount: 15_000, date: yesterday, category: value.CategoryTransport, note: "Ojek demo"},
			{amount: 50_000, date: startDate, category: value.CategoryBills, note: "Listrik demo"},
		}
		for _, draft := range drafts {
			item, createErr := expense.New(expense.NewInput{
				ID:         uuid.New(),
				BudgetID:   demoBudget.ID(),
				Amount:     draft.amount,
				OccurredOn: draft.date,
				Category:   draft.category,
				Note:       draft.note,
				CreatedAt:  now,
				UpdatedAt:  now,
			})
			if createErr != nil {
				return Summary{}, fmt.Errorf("buat expense demo: %w", createErr)
			}
			if createErr := store.CreateExpense(ctx, item); createErr != nil {
				return Summary{}, fmt.Errorf("simpan expense demo: %w", createErr)
			}
			summary.CreatedExpenses++
		}
	}

	closures, err := store.ListAllClosureDates(ctx, summary.UserID)
	if err != nil {
		return Summary{}, fmt.Errorf("daftar closure demo: %w", err)
	}
	if len(closures) == 0 {
		for offset := range 3 {
			date := today.AddDays(-offset)
			created, createErr := store.CreateDayClosure(ctx, summary.UserID, date, now)
			if createErr != nil {
				return Summary{}, fmt.Errorf("simpan closure demo: %w", createErr)
			}
			if created {
				summary.CreatedClosures++
			}
		}
	}

	return summary, nil
}
