package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
)

func parseDateField(raw, field string) (value.LocalDate, error) {
	date, err := value.ParseLocalDate(strings.TrimSpace(raw))
	if err != nil {
		return value.LocalDate{}, apperror.BadRequest(
			"INVALID_DATE_PARAM",
			fmt.Sprintf("Tanggal %s tidak valid (format YYYY-MM-DD).", field),
		)
	}
	return date, nil
}

func parseReferenceDate(raw *string, now time.Time) (value.LocalDate, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		date, err := value.NewLocalDate(now.Year(), now.Month(), now.Day())
		if err != nil {
			return value.LocalDate{}, apperror.Internal(err)
		}
		return date, nil
	}
	return parseDateField(*raw, "referenceDate")
}

func mapDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidBudgetName):
		return apperror.BadRequest("INVALID_BUDGET_NAME", "Nama anggaran harus 1-100 karakter.")
	case errors.Is(err, domain.ErrInvalidBudgetAmount):
		return apperror.BadRequest("INVALID_BUDGET_AMOUNT", "Jumlah anggaran harus lebih dari 0.")
	case errors.Is(err, domain.ErrInvalidBudgetPeriod):
		return apperror.BadRequest("INVALID_PERIOD", "Tanggal mulai harus sebelum atau sama dengan tanggal selesai.")
	case errors.Is(err, domain.ErrBudgetPeriodTooLong):
		return apperror.BadRequest("INVALID_PERIOD", "Periode anggaran maksimal 366 hari.")
	case errors.Is(err, domain.ErrInvalidActiveDays):
		return apperror.BadRequest("INVALID_ACTIVE_DAYS", "Konfigurasi hari aktif tidak valid.")
	case errors.Is(err, domain.ErrNoEligibleDays):
		return apperror.BadRequest("NO_ELIGIBLE_DAYS", "Anggaran harus memiliki minimal satu hari aktif.")
	case errors.Is(err, domain.ErrInvalidAllocationMode):
		return apperror.BadRequest("INVALID_ALLOCATION_MODE", "Mode alokasi tidak dikenal.")
	case errors.Is(err, domain.ErrInvalidExpenseAmount):
		return apperror.BadRequest("INVALID_EXPENSE_AMOUNT", "Jumlah pengeluaran harus lebih dari 0.")
	case errors.Is(err, domain.ErrInvalidExpenseCategory):
		return apperror.BadRequest("INVALID_EXPENSE_CATEGORY", "Kategori pengeluaran tidak dikenal.")
	case errors.Is(err, domain.ErrExpenseNoteTooLong):
		return apperror.BadRequest("EXPENSE_NOTE_TOO_LONG", "Catatan pengeluaran maksimal 200 karakter.")
	case errors.Is(err, domain.ErrInvalidLocalDate):
		return apperror.BadRequest("INVALID_DATE_PARAM", "Tanggal tidak valid.")
	case errors.Is(err, domain.ErrExpenseOutsidePeriod):
		return apperror.BadRequest("EXPENSE_OUTSIDE_PERIOD", "Tanggal pengeluaran berada di luar periode anggaran.")
	case errors.Is(err, domain.ErrBudgetAlreadyClosed):
		return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
	case errors.Is(err, domain.ErrInvalidPlannedDirection):
		return apperror.BadRequest("INVALID_PLANNED_DIRECTION", "Arah komitmen harus expense atau income.")
	case errors.Is(err, domain.ErrInvalidPlannedBudget):
		return apperror.BadRequest("INVALID_PLANNED_BUDGET", "Komitmen expense wajib terhubung ke budget; income tidak boleh terhubung ke budget.")
	case errors.Is(err, domain.ErrInvalidPlannedName):
		return apperror.BadRequest("INVALID_PLANNED_NAME", "Nama komitmen harus 1-100 karakter.")
	case errors.Is(err, domain.ErrInvalidPlannedAmount):
		return apperror.BadRequest("INVALID_PLANNED_AMOUNT", "Jumlah komitmen harus lebih dari 0.")
	case errors.Is(err, domain.ErrPlannedNoteTooLong):
		return apperror.BadRequest("PLANNED_NOTE_TOO_LONG", "Catatan komitmen maksimal 200 karakter.")
	case errors.Is(err, domain.ErrInvalidSchedule):
		return apperror.BadRequest("INVALID_SCHEDULE", "Jadwal komitmen tidak valid.")
	case errors.Is(err, domain.ErrInvalidPlannedInterval):
		return apperror.BadRequest("INVALID_INTERVAL", "Interval komitmen harus 1-120.")
	case errors.Is(err, domain.ErrInvalidOccurrence), errors.Is(err, domain.ErrInvalidOccurrenceException):
		return apperror.BadRequest("INVALID_OCCURRENCE", "Occurrence komitmen tidak valid.")
	case errors.Is(err, domain.ErrInvalidGoalName):
		return apperror.BadRequest("INVALID_GOAL_NAME", "Nama goal harus 1-100 karakter.")
	case errors.Is(err, domain.ErrInvalidGoalTarget):
		return apperror.BadRequest("INVALID_GOAL_TARGET", "Target goal harus lebih dari 0.")
	case errors.Is(err, domain.ErrInvalidGoalContributionPerPeriod):
		return apperror.BadRequest("INVALID_GOAL_CONTRIBUTION", "Setoran per periode tidak boleh negatif.")
	case errors.Is(err, domain.ErrInvalidGoalStatus):
		return apperror.BadRequest("INVALID_GOAL_STATUS", "Status goal tidak dikenal.")
	case errors.Is(err, domain.ErrInvalidGoalDate):
		return apperror.BadRequest("INVALID_GOAL_DATE", "Tanggal target goal tidak valid.")
	case errors.Is(err, domain.ErrInvalidContributionAmount):
		return apperror.BadRequest("INVALID_CONTRIBUTION_AMOUNT", "Jumlah setoran harus lebih dari 0.")
	case errors.Is(err, domain.ErrContributionNoteTooLong):
		return apperror.BadRequest("CONTRIBUTION_NOTE_TOO_LONG", "Catatan setoran maksimal 200 karakter.")
	default:
		return apperror.Internal(err)
	}
}
