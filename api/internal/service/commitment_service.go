package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type PlannedItemInput struct {
	Direction string
	BudgetID  *string
	Name      string
	Amount    int64
	Category  string
	Note      string
	Frequency string
	Interval  int
	StartDate string
	EndDate   *string
}

type UpdatePlannedItemInput struct {
	Direction *string
	BudgetID  *string
	Name      *string
	Amount    *int64
	Category  *string
	Note      *string
	Frequency *string
	Interval  *int
	StartDate *string
	EndDate   *string
}

type OccurrenceView struct {
	Item      planned.Item
	Date      value.LocalDate
	Status    planned.OccurrenceStatus
	Exception *planned.Exception
}

type CommitmentService struct {
	store *repository.Store
	now   func() time.Time
}

func NewCommitmentService(store *repository.Store) *CommitmentService {
	return &CommitmentService{store: store, now: func() time.Time { return time.Now().UTC() }}
}

func (s *CommitmentService) List(ctx context.Context, userID uuid.UUID) ([]planned.Item, error) {
	items, err := s.store.ListPlannedItemsByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *CommitmentService) Create(ctx context.Context, userID uuid.UUID, input PlannedItemInput) (planned.Item, error) {
	budgetID, err := parseOptionalUUID(input.BudgetID, "budgetId")
	if err != nil {
		return planned.Item{}, err
	}
	schedule, err := buildSchedule(input.Frequency, input.Interval, input.StartDate, input.EndDate)
	if err != nil {
		return planned.Item{}, err
	}
	now := s.now().UTC()
	item, err := planned.NewItem(planned.ItemInput{
		ID: uuid.New(), UserID: userID, BudgetID: budgetID,
		Direction: planned.Direction(input.Direction), Name: input.Name,
		Amount: value.Money(input.Amount), Category: value.ExpenseCategory(input.Category),
		Note: input.Note, Schedule: schedule, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		return planned.Item{}, mapDomainError(err)
	}
	if item.Direction() == planned.DirectionExpense {
		if err := ensureBudgetOpenOwned(ctx, s.store, userID, item.BudgetID()); err != nil {
			return planned.Item{}, err
		}
	}
	if err := s.store.CreatePlannedItem(ctx, item); err != nil {
		return planned.Item{}, apperror.Internal(err)
	}
	return item, nil
}

func (s *CommitmentService) Update(
	ctx context.Context,
	userID, itemID uuid.UUID,
	input UpdatePlannedItemInput,
) (planned.Item, error) {
	var result planned.Item
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		existing, err := tx.GetPlannedItemForUpdate(ctx, itemID, userID)
		if err != nil {
			return plannedLookupError(err)
		}
		if existing.Direction() == planned.DirectionExpense {
			if err := ensureBudgetOpenOwned(ctx, tx, userID, existing.BudgetID()); err != nil {
				return err
			}
		}
		direction := existing.Direction()
		if input.Direction != nil {
			direction = planned.Direction(*input.Direction)
		}
		budgetID := existing.BudgetID()
		if input.BudgetID != nil {
			parsed, err := parseOptionalUUID(input.BudgetID, "budgetId")
			if err != nil {
				return err
			}
			budgetID = parsed
		}
		name := existing.Name()
		if input.Name != nil {
			name = *input.Name
		}
		amount := existing.Amount().Int64()
		if input.Amount != nil {
			amount = *input.Amount
		}
		category := string(existing.Category())
		if input.Category != nil {
			category = *input.Category
		}
		note := existing.Note()
		if input.Note != nil {
			note = *input.Note
		}
		schedule := existing.Schedule()
		if input.Frequency != nil || input.Interval != nil || input.StartDate != nil || input.EndDate != nil {
			frequency := string(existing.Schedule().Frequency())
			if input.Frequency != nil {
				frequency = *input.Frequency
			}
			interval := existing.Schedule().Interval()
			if input.Interval != nil {
				interval = *input.Interval
			}
			startRaw := existing.Schedule().StartDate().String()
			if input.StartDate != nil {
				startRaw = *input.StartDate
			}
			var endRaw *string
			if existing.Schedule().HasEndDate() {
				raw := existing.Schedule().EndDate().String()
				endRaw = &raw
			}
			if input.EndDate != nil {
				endRaw = input.EndDate
			}
			parsed, err := buildSchedule(frequency, interval, startRaw, endRaw)
			if err != nil {
				return err
			}
			schedule = parsed
		}
		now := s.now().UTC()
		updated, err := planned.NewItem(planned.ItemInput{
			ID: existing.ID(), UserID: existing.UserID(), BudgetID: budgetID,
			Direction: direction, Name: name, Amount: value.Money(amount),
			Category: value.ExpenseCategory(category), Note: note, Schedule: schedule,
			CreatedAt: existing.CreatedAt(), UpdatedAt: now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if updated.Direction() == planned.DirectionExpense {
			if err := ensureBudgetOpenOwned(ctx, tx, userID, updated.BudgetID()); err != nil {
				return err
			}
		}
		scheduleChanged := updated.Schedule() != existing.Schedule() ||
			updated.Direction() != existing.Direction() || updated.BudgetID() != existing.BudgetID()
		if scheduleChanged {
			count, err := tx.CountPaidOccurrencesByItem(ctx, existing.ID())
			if err != nil {
				return apperror.Internal(err)
			}
			if count > 0 {
				return apperror.Conflict(
					"SCHEDULE_HAS_PAID_OCCURRENCES",
					"Jadwal tidak dapat diubah karena sudah ada occurrence yang dibayar.",
				)
			}
		}
		if err := tx.UpdatePlannedItem(ctx, updated); err != nil {
			return mapStoreWriteError(err, "Komitmen tidak ditemukan.")
		}
		result = updated
		return nil
	})
	if err != nil {
		return planned.Item{}, err
	}
	return result, nil
}

func (s *CommitmentService) Delete(ctx context.Context, userID, itemID uuid.UUID) error {
	return s.store.InTx(ctx, func(tx *repository.Store) error {
		existing, err := tx.GetPlannedItemForUpdate(ctx, itemID, userID)
		if err != nil {
			return plannedLookupError(err)
		}
		if existing.Direction() == planned.DirectionExpense {
			if err := ensureBudgetOpenOwned(ctx, tx, userID, existing.BudgetID()); err != nil {
				return err
			}
		}
		if err := tx.DeletePlannedItem(ctx, itemID, userID); err != nil {
			return mapStoreWriteError(err, "Komitmen tidak ditemukan.")
		}
		return nil
	})
}

func (s *CommitmentService) ListOccurrences(
	ctx context.Context,
	userID uuid.UUID,
	fromRaw, toRaw string,
	referenceDateParam *string,
) ([]OccurrenceView, error) {
	from, err := parseDateField(fromRaw, "from")
	if err != nil {
		return nil, err
	}
	to, err := parseDateField(toRaw, "to")
	if err != nil {
		return nil, err
	}
	if to.Before(from) || from.DaysInclusive(to) > 367 {
		return nil, apperror.BadRequest("INVALID_OCCURRENCE_RANGE", "Rentang tanggal tidak valid (maksimal 367 hari).")
	}
	referenceDate, err := parseReferenceDate(referenceDateParam, s.now().UTC())
	if err != nil {
		return nil, err
	}
	items, err := s.store.ListPlannedItemsByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	exceptions, err := s.store.ListPlannedOccurrencesByUser(ctx, userID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	type exceptionKey struct {
		itemID uuid.UUID
		date   value.LocalDate
	}
	byKey := make(map[exceptionKey]planned.Exception, len(exceptions))
	for _, exception := range exceptions {
		byKey[exceptionKey{itemID: exception.PlannedItemID(), date: exception.OccurrenceDate()}] = exception
	}
	views := make([]OccurrenceView, 0)
	for _, item := range items {
		for _, date := range planned.OccurrenceDates(item.Schedule(), from, to) {
			var exceptionPtr *planned.Exception
			if item.Direction() == planned.DirectionExpense {
				if exception, ok := byKey[exceptionKey{itemID: item.ID(), date: date}]; ok {
					exceptionCopy := exception
					exceptionPtr = &exceptionCopy
				}
			}
			views = append(views, OccurrenceView{
				Item:      item,
				Date:      date,
				Status:    planned.StatusForOccurrence(item, exceptionPtr, date, referenceDate),
				Exception: exceptionPtr,
			})
		}
	}
	sort.Slice(views, func(i, j int) bool {
		if !views[i].Date.IsEqual(views[j].Date) {
			return views[i].Date.Before(views[j].Date)
		}
		if views[i].Item.Name() != views[j].Item.Name() {
			return views[i].Item.Name() < views[j].Item.Name()
		}
		return views[i].Item.ID().String() < views[j].Item.ID().String()
	})
	return views, nil
}

func (s *CommitmentService) Pay(
	ctx context.Context,
	userID, itemID uuid.UUID,
	occurrenceDateRaw string,
	referenceDateParam *string,
) (ExpenseMutationResult, error) {
	var result ExpenseMutationResult
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		item, err := tx.GetPlannedItemForUpdate(ctx, itemID, userID)
		if err != nil {
			return plannedLookupError(err)
		}
		if item.Direction() != planned.DirectionExpense {
			return apperror.BadRequest("INVALID_PLANNED_DIRECTION", "Hanya komitmen pengeluaran yang dapat dibayar.")
		}
		date, err := parseDateField(occurrenceDateRaw, "occurrenceDate")
		if err != nil {
			return err
		}
		if err := ensureValidOccurrence(item, date); err != nil {
			return err
		}
		budgetItem, err := tx.GetBudgetForUpdate(ctx, item.BudgetID(), userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		if !budgetItem.Period().Contains(date) {
			return apperror.BadRequest("OCCURRENCE_OUTSIDE_BUDGET_PERIOD", "Tanggal occurrence berada di luar periode anggaran.")
		}
		referenceDate, err := parseReferenceDate(referenceDateParam, s.now())
		if err != nil {
			return err
		}
		existingException, err := tx.GetPlannedOccurrence(ctx, item.ID(), date)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return apperror.Internal(err)
		}
		if err == nil {
			if existingException.Status() == planned.ExceptionStatusSkipped {
				return apperror.Conflict("OCCURRENCE_SKIPPED", "Occurrence sudah dilewati. Batalkan skip terlebih dahulu.")
			}
			expenseItem, err := tx.GetExpenseForUser(ctx, existingException.ExpenseID(), userID)
			if err != nil {
				return expenseLookupError(err)
			}
			expenses, err := tx.ListExpensesByBudget(ctx, budgetItem.ID(), userID)
			if err != nil {
				return apperror.Internal(err)
			}
			reserved, err := loadReserved(ctx, tx, budgetItem, userID)
			if err != nil {
				return apperror.Internal(err)
			}
			state, err := calculateState(budgetItem, expenses, reserved, referenceDate)
			if err != nil {
				return err
			}
			expenseCopy := expenseItem
			result = ExpenseMutationResult{Expense: &expenseCopy, State: state}
			return nil
		}

		expenses, err := tx.ListExpensesByBudget(ctx, budgetItem.ID(), userID)
		if err != nil {
			return apperror.Internal(err)
		}
		reservedBefore, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		beforeState, err := calculateState(budgetItem, expenses, reservedBefore, referenceDate)
		if err != nil {
			return err
		}
		now := s.now().UTC()
		expenseItem, err := expense.New(expense.NewInput{
			ID: uuid.New(), BudgetID: budgetItem.ID(), Amount: item.Amount(),
			OccurredOn: date, Category: item.Category(), Note: item.Note(),
			CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.CreateExpense(ctx, expenseItem); err != nil {
			return apperror.Internal(err)
		}
		exception, err := planned.NewException(planned.ExceptionInput{
			ID: uuid.New(), PlannedItemID: item.ID(), OccurrenceDate: date,
			Status: planned.ExceptionStatusPaid, ExpenseID: expenseItem.ID(), CreatedAt: now,
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.CreatePlannedOccurrence(ctx, exception); err != nil {
			return apperror.Internal(err)
		}
		afterExpenses := make([]expense.Expense, 0, len(expenses)+1)
		afterExpenses = append(afterExpenses, expenses...)
		afterExpenses = append(afterExpenses, expenseItem)
		reservedAfter, err := loadReserved(ctx, tx, budgetItem, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		afterState, err := calculateState(budgetItem, afterExpenses, reservedAfter, referenceDate)
		if err != nil {
			return err
		}
		expenseCopy := expenseItem
		result = ExpenseMutationResult{
			Expense: &expenseCopy,
			State:   afterState,
			Impact:  engine.NewExpenseImpact(beforeState, afterState, referenceDate),
		}
		return nil
	})
	if err != nil {
		return ExpenseMutationResult{}, err
	}
	return result, nil
}

func (s *CommitmentService) Skip(ctx context.Context, userID, itemID uuid.UUID, occurrenceDateRaw string) error {
	return s.store.InTx(ctx, func(tx *repository.Store) error {
		item, err := tx.GetPlannedItemForUpdate(ctx, itemID, userID)
		if err != nil {
			return plannedLookupError(err)
		}
		if item.Direction() != planned.DirectionExpense {
			return apperror.BadRequest("INVALID_PLANNED_DIRECTION", "Hanya komitmen pengeluaran yang dapat dilewati.")
		}
		date, err := parseDateField(occurrenceDateRaw, "occurrenceDate")
		if err != nil {
			return err
		}
		if err := ensureValidOccurrence(item, date); err != nil {
			return err
		}
		if err := ensureBudgetOpenOwned(ctx, tx, userID, item.BudgetID()); err != nil {
			return err
		}
		existing, err := tx.GetPlannedOccurrence(ctx, item.ID(), date)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return apperror.Internal(err)
		}
		if err == nil {
			if existing.Status() == planned.ExceptionStatusPaid {
				return apperror.Conflict("OCCURRENCE_ALREADY_PAID", "Occurrence sudah dibayar.")
			}
			return nil
		}
		exception, err := planned.NewException(planned.ExceptionInput{
			ID: uuid.New(), PlannedItemID: item.ID(), OccurrenceDate: date,
			Status: planned.ExceptionStatusSkipped, CreatedAt: s.now().UTC(),
		})
		if err != nil {
			return mapDomainError(err)
		}
		if err := tx.CreatePlannedOccurrence(ctx, exception); err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
}

func (s *CommitmentService) Unskip(ctx context.Context, userID, itemID uuid.UUID, occurrenceDateRaw string) error {
	return s.store.InTx(ctx, func(tx *repository.Store) error {
		item, err := tx.GetPlannedItemForUpdate(ctx, itemID, userID)
		if err != nil {
			return plannedLookupError(err)
		}
		if item.Direction() != planned.DirectionExpense {
			return apperror.BadRequest("INVALID_PLANNED_DIRECTION", "Hanya komitmen pengeluaran yang dapat dibatalkan skip-nya.")
		}
		date, err := parseDateField(occurrenceDateRaw, "occurrenceDate")
		if err != nil {
			return err
		}
		if err := ensureValidOccurrence(item, date); err != nil {
			return err
		}
		if err := ensureBudgetOpenOwned(ctx, tx, userID, item.BudgetID()); err != nil {
			return err
		}
		existing, err := tx.GetPlannedOccurrence(ctx, item.ID(), date)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil
			}
			return apperror.Internal(err)
		}
		if existing.Status() == planned.ExceptionStatusPaid {
			return apperror.Conflict("OCCURRENCE_ALREADY_PAID", "Occurrence sudah dibayar.")
		}
		if err := tx.DeletePlannedOccurrence(ctx, item.ID(), date); err != nil && !errors.Is(err, repository.ErrNotFound) {
			return apperror.Internal(err)
		}
		return nil
	})
}

func buildSchedule(frequency string, interval int, startRaw string, endRaw *string) (planned.Schedule, error) {
	startDate, err := parseDateField(startRaw, "startDate")
	if err != nil {
		return planned.Schedule{}, err
	}
	var endDate value.LocalDate
	if endRaw != nil && strings.TrimSpace(*endRaw) != "" {
		endDate, err = parseDateField(*endRaw, "endDate")
		if err != nil {
			return planned.Schedule{}, err
		}
	}
	schedule, err := planned.NewSchedule(planned.ScheduleInput{
		Frequency: planned.Frequency(strings.TrimSpace(frequency)),
		Interval:  interval,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return planned.Schedule{}, mapDomainError(err)
	}
	return schedule, nil
}

func parseOptionalUUID(raw *string, field string) (uuid.UUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return uuid.Nil, nil
	}
	parsed, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return uuid.Nil, apperror.BadRequest("INVALID_UUID", fmt.Sprintf("%s tidak valid.", field))
	}
	return parsed, nil
}

func ensureBudgetOpenOwned(ctx context.Context, store *repository.Store, userID, budgetID uuid.UUID) error {
	if budgetID == uuid.Nil {
		return mapDomainError(domain.ErrInvalidPlannedBudget)
	}
	item, err := store.GetBudget(ctx, budgetID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("Anggaran tidak ditemukan.")
		}
		return apperror.Internal(err)
	}
	if item.IsClosed() {
		return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
	}
	return nil
}

func ensureValidOccurrence(item planned.Item, date value.LocalDate) error {
	if len(planned.OccurrenceDates(item.Schedule(), date, date)) == 0 {
		return apperror.BadRequest("INVALID_OCCURRENCE", "Tanggal bukan occurrence dari jadwal komitmen.")
	}
	return nil
}

func plannedLookupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound("Komitmen tidak ditemukan.")
	}
	return apperror.Internal(err)
}
