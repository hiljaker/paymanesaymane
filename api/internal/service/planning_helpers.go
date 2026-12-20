package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

// loadReserved menghitung total reserve komitmen belum dibayar + setoran goal untuk budget.
func loadReserved(ctx context.Context, store *repository.Store, item budget.Budget, userID uuid.UUID) (value.Money, error) {
	items, err := store.ListPlannedItemsByBudgetAndUser(ctx, item.ID(), userID)
	if err != nil {
		return 0, err
	}
	exceptions, err := store.ListPlannedOccurrencesByBudget(ctx, item.ID(), userID)
	if err != nil {
		return 0, err
	}
	commitmentReserve := planned.ComputeReserve(
		item.ID(), item.Period().StartDate(), item.Period().EndDate(), items, exceptions,
	)
	goals, err := store.ListGoalsByBudgetAndUser(ctx, item.ID(), userID)
	if err != nil {
		return 0, err
	}
	contributions, err := store.ListGoalContributionsByUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	goalReserve := value.Money(0)
	for _, g := range goals {
		goalReserve = goalReserve.Add(
			goal.ReserveForPeriod(g, contributions, item.Period().StartDate(), item.Period().EndDate()),
		)
	}
	return commitmentReserve.Add(goalReserve), nil
}

func budgetRequiredError() error {
	return apperror.BadRequest("BUDGET_REQUIRED", "Budget wajib dipilih.")
}
