package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type CreateGoalInput struct {
	Name                  string
	TargetAmount          int64
	TargetDate            string
	ContributionPerPeriod int64
	BudgetID              *string
}

type UpdateGoalInput struct {
	Name                  *string
	TargetAmount          *int64
	TargetDate            *string
	ContributionPerPeriod *int64
	BudgetID              *string
	Status                *string
}

type CreateContributionInput struct {
	Amount        int64
	OccurredOn    string
	Note          string
	ReferenceDate *string
}

type GoalProgressView struct {
	Goal     goal.Goal
	Progress goal.Progress
}

type ContributionResult struct {
	Contribution goal.Contribution
	Progress     goal.Progress
}

type GoalService struct {
	store *repository.Store
	now   func() time.Time
}

func NewGoalService(store *repository.Store) *GoalService {
	return &GoalService{store: store, now: func() time.Time { return time.Now().UTC() }}
}

func (s *GoalService) List(ctx context.Context, userID uuid.UUID, dateParam *string) ([]GoalProgressView, error) {
	referenceDate, err := parseReferenceDate(dateParam, s.now().UTC())
	if err != nil {
		return nil, err
	}
	goals, err := s.store.ListGoalsByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	contributions, err := s.store.ListGoalContributionsByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	views := make([]GoalProgressView, 0, len(goals))
	for _, item := range goals {
		views = append(views, GoalProgressView{
			Goal:     item,
			Progress: goal.CalculateProgress(item, contributions, referenceDate),
		})
	}
	return views, nil
}

func (s *GoalService) Create(ctx context.Context, userID uuid.UUID, input CreateGoalInput) (GoalProgressView, error) {
	targetDate, err := parseDateField(input.TargetDate, "targetDate")
	if err != nil {
		return GoalProgressView{}, err
	}
	budgetID, err := parseOptionalUUID(input.BudgetID, "budgetId")
	if err != nil {
		return GoalProgressView{}, err
	}
	if budgetID != uuid.Nil {
		if err := ensureGoalBudgetOwned(ctx, s.store, userID, budgetID); err != nil {
			return GoalProgressView{}, err
		}
	}
	now := s.now().UTC()
	item, err := goal.New(goal.GoalInput{
		ID: uuid.New(), UserID: userID, Name: input.Name,
		TargetAmount: value.Money(input.TargetAmount), TargetDate: targetDate,
		ContributionPerPeriod: value.Money(input.ContributionPerPeriod),
		BudgetID:              budgetID, Status: goal.StatusActive, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		return GoalProgressView{}, mapDomainError(err)
	}
	if err := s.store.CreateGoal(ctx, item); err != nil {
		return GoalProgressView{}, apperror.Internal(err)
	}
	return GoalProgressView{
		Goal:     item,
		Progress: goal.CalculateProgress(item, nil, parseDateOrNow(nil, now)),
	}, nil
}

func (s *GoalService) Update(
	ctx context.Context,
	userID, goalID uuid.UUID,
	input UpdateGoalInput,
) (GoalProgressView, error) {
	var result GoalProgressView
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existing, err := tx.GetGoalForUpdate(ctx, goalID, userID)
		if err != nil {
			return goalLookupError(err)
		}
		name := existing.Name()
		if input.Name != nil {
			name = *input.Name
		}
		targetAmount := existing.TargetAmount().Int64()
		if input.TargetAmount != nil {
			targetAmount = *input.TargetAmount
		}
		targetDate := existing.TargetDate()
		if input.TargetDate != nil {
			parsed, err := parseDateField(*input.TargetDate, "targetDate")
			if err != nil {
				return err
			}
			targetDate = parsed
		}
		contributionPerPeriod := existing.ContributionPerPeriod().Int64()
		if input.ContributionPerPeriod != nil {
			contributionPerPeriod = *input.ContributionPerPeriod
		}
		budgetID := existing.BudgetID()
		if input.BudgetID != nil {
			parsed, err := parseOptionalUUID(input.BudgetID, "budgetId")
			if err != nil {
				return err
			}
			budgetID = parsed
		}
		if budgetID != uuid.Nil {
			if err := ensureGoalBudgetOwned(ctx, tx, userID, budgetID); err != nil {
				return err
			}
		}
		status := existing.Status()
		if input.Status != nil {
			status = goal.Status(strings.TrimSpace(*input.Status))
		}
		now := s.now().UTC()
		updated, err := goal.New(goal.GoalInput{
			ID: existing.ID(), UserID: existing.UserID(), Name: name,
			TargetAmount: value.Money(targetAmount), TargetDate: targetDate,
			ContributionPerPeriod: value.Money(contributionPerPeriod),
			BudgetID:              budgetID, Status: status,
			CreatedAt: existing.CreatedAt(), UpdatedAt: now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.UpdateGoal(ctx, updated); err != nil {
			return mapStoreWriteError(err, "Goal tidak ditemukan.")
		}
		contributions, err := tx.ListGoalContributionsByGoal(ctx, goalID, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		result = GoalProgressView{
			Goal:     updated,
			Progress: goal.CalculateProgress(updated, contributions, parseDateOrNow(nil, now)),
		}
		return nil
	})
	if err != nil {
		return GoalProgressView{}, err
	}
	return result, nil
}

func (s *GoalService) Delete(ctx context.Context, userID, goalID uuid.UUID) error {
	if err := s.store.DeleteGoal(ctx, goalID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("Goal tidak ditemukan.")
		}
		return apperror.Internal(err)
	}
	return nil
}

func (s *GoalService) ListContributions(
	ctx context.Context,
	userID, goalID uuid.UUID,
) ([]goal.Contribution, error) {
	if _, err := s.store.GetGoal(ctx, goalID, userID); err != nil {
		return nil, goalLookupError(err)
	}
	items, err := s.store.ListGoalContributionsByGoal(ctx, goalID, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *GoalService) CreateContribution(
	ctx context.Context,
	userID, goalID uuid.UUID,
	input CreateContributionInput,
	idempotencyKey string,
) (ContributionResult, error) {
	key := strings.TrimSpace(idempotencyKey)
	if len(key) > 200 {
		return ContributionResult{}, apperror.BadRequest("INVALID_IDEMPOTENCY_KEY", "Idempotency-Key maksimal 200 karakter.")
	}
	var result ContributionResult
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		goalItem, err := tx.GetGoalForUpdate(ctx, goalID, userID)
		if err != nil {
			return goalLookupError(err)
		}
		if !goalItem.IsActive() {
			return apperror.Conflict("GOAL_ARCHIVED", "Goal sudah diarsipkan. Aktifkan kembali sebelum mencatat setoran.")
		}
		occurredOn, err := parseDateField(input.OccurredOn, "occurredOn")
		if err != nil {
			return err
		}
		now := s.now().UTC()
		referenceDate, err := parseReferenceDate(input.ReferenceDate, now)
		if err != nil {
			return err
		}
		if occurredOn.After(referenceDate) {
			return apperror.BadRequest("CONTRIBUTION_IN_FUTURE", "Tanggal setoran tidak boleh di masa depan.")
		}
		if key != "" {
			existing, err := tx.GetGoalContributionByIdempotencyKey(ctx, userID, key)
			if err == nil {
				if existing.GoalID() != goalID {
					return apperror.Conflict("IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai untuk goal lain.")
				}
				contributions, err := tx.ListGoalContributionsByGoal(ctx, goalID, userID)
				if err != nil {
					return apperror.Internal(err)
				}
				result = ContributionResult{
					Contribution: existing,
					Progress:     goal.CalculateProgress(goalItem, contributions, referenceDate),
				}
				return nil
			}
			if !errors.Is(err, repository.ErrNotFound) {
				return apperror.Internal(err)
			}
		}
		contribution, err := goal.NewContribution(goal.ContributionInput{
			ID: uuid.New(), GoalID: goalID, UserID: userID,
			Amount: value.Money(input.Amount), OccurredOn: occurredOn,
			Note: input.Note, IdempotencyKey: key, CreatedAt: now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.CreateGoalContribution(ctx, contribution); err != nil {
			if key != "" {
				return apperror.Conflict("IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai.")
			}
			return apperror.Internal(err)
		}
		contributions, err := tx.ListGoalContributionsByGoal(ctx, goalID, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		result = ContributionResult{
			Contribution: contribution,
			Progress:     goal.CalculateProgress(goalItem, contributions, referenceDate),
		}
		return nil
	})
	if err != nil {
		return ContributionResult{}, err
	}
	return result, nil
}

func (s *GoalService) DeleteContribution(
	ctx context.Context,
	userID, goalID, contributionID uuid.UUID,
) error {
	if _, err := s.store.GetGoal(ctx, goalID, userID); err != nil {
		return goalLookupError(err)
	}
	if err := s.store.DeleteGoalContribution(ctx, contributionID, goalID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("Setoran tidak ditemukan.")
		}
		return apperror.Internal(err)
	}
	return nil
}

func parseDateOrNow(dateParam *string, now time.Time) value.LocalDate {
	date, err := parseReferenceDate(dateParam, now)
	if err != nil {
		return value.LocalDate{}
	}
	return date
}

func ensureGoalBudgetOwned(ctx context.Context, store *repository.Store, userID, budgetID uuid.UUID) error {
	if _, err := store.GetBudget(ctx, budgetID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("Anggaran tidak ditemukan.")
		}
		return apperror.Internal(err)
	}
	return nil
}

func goalLookupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound("Goal tidak ditemukan.")
	}
	return apperror.Internal(err)
}
