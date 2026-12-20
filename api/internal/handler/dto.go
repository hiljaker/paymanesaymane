package handler

import (
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/budget"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/progress"
)

type activeDaysDTO struct {
	Type   string `json:"type"`
	Custom []int  `json:"custom,omitempty"`
}

type budgetDTO struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Amount         int64         `json:"amount"`
	StartDate      string        `json:"startDate"`
	EndDate        string        `json:"endDate"`
	ActiveDays     activeDaysDTO `json:"activeDays"`
	AllocationMode string        `json:"allocationMode"`
	ClosedAt       *time.Time    `json:"closedAt"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
}

func mapBudget(item budget.Budget) budgetDTO {
	custom := item.ActiveDays().CustomDays()
	active := activeDaysDTO{Type: string(item.ActiveDays().Kind())}
	if len(custom) > 0 {
		active.Custom = custom
	}
	var closedAt *time.Time
	if closed, ok := item.ClosedAt(); ok {
		closedAt = &closed
	}
	return budgetDTO{
		ID:             item.ID().String(),
		Name:           item.Name(),
		Amount:         item.Amount().Int64(),
		StartDate:      item.Period().StartDate().String(),
		EndDate:        item.Period().EndDate().String(),
		ActiveDays:     active,
		AllocationMode: string(item.AllocationMode()),
		ClosedAt:       closedAt,
		CreatedAt:      item.CreatedAt(),
		UpdatedAt:      item.UpdatedAt(),
	}
}

func mapBudgets(items []budget.Budget) []budgetDTO {
	result := make([]budgetDTO, 0, len(items))
	for _, item := range items {
		result = append(result, mapBudget(item))
	}
	return result
}

type allocationDayDTO struct {
	Date              string `json:"date"`
	IsEligible        bool   `json:"isEligible"`
	BaseAllocation    int64  `json:"baseAllocation"`
	CarryAdjustment   int64  `json:"carryAdjustment"`
	Allocation        int64  `json:"allocation"`
	Spent             int64  `json:"spent"`
	RemainingAfterDay int64  `json:"remainingAfterDay"`
}

type budgetStateDTO struct {
	TotalBudget      int64              `json:"totalBudget"`
	ReservedAmount   int64              `json:"reservedAmount"`
	DisposablePool   int64              `json:"disposablePool"`
	AllocatablePool  int64              `json:"allocatablePool"`
	TotalSpent       int64              `json:"totalSpent"`
	RemainingBudget  int64              `json:"remainingBudget"`
	Status           string             `json:"status"`
	ReferenceDate    string             `json:"referenceDate"`
	TodayAllocation  int64              `json:"todayAllocation"`
	TodaySpent       int64              `json:"todaySpent"`
	SafeToSpendToday int64              `json:"safeToSpendToday"`
	Deficit          int64              `json:"deficit"`
	Timeline         []allocationDayDTO `json:"timeline"`
}

func mapState(state *engine.BudgetState) budgetStateDTO {
	timeline := make([]allocationDayDTO, 0, len(state.Timeline))
	for _, day := range state.Timeline {
		timeline = append(timeline, allocationDayDTO{
			Date:              day.Date.String(),
			IsEligible:        day.IsEligible,
			BaseAllocation:    day.BaseAllocation.Int64(),
			CarryAdjustment:   day.CarryAdjustment.Int64(),
			Allocation:        day.Allocation.Int64(),
			Spent:             day.Spent.Int64(),
			RemainingAfterDay: day.RemainingAfterDay.Int64(),
		})
	}
	return budgetStateDTO{
		TotalBudget:      state.TotalBudget.Int64(),
		ReservedAmount:   state.ReservedAmount.Int64(),
		DisposablePool:   state.DisposablePool.Int64(),
		AllocatablePool:  state.AllocatablePool.Int64(),
		TotalSpent:       state.TotalSpent.Int64(),
		RemainingBudget:  state.RemainingBudget.Int64(),
		Status:           string(state.Status),
		ReferenceDate:    state.ReferenceDate.String(),
		TodayAllocation:  state.TodayAllocation.Int64(),
		TodaySpent:       state.TodaySpent.Int64(),
		SafeToSpendToday: state.SafeToSpendToday.Int64(),
		Deficit:          state.Deficit.Int64(),
		Timeline:         timeline,
	}
}

type expenseDTO struct {
	ID         string    `json:"id"`
	BudgetID   string    `json:"budgetId"`
	Amount     int64     `json:"amount"`
	OccurredOn string    `json:"occurredOn"`
	Category   string    `json:"category"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func mapExpense(item expense.Expense) expenseDTO {
	return expenseDTO{
		ID:         item.ID().String(),
		BudgetID:   item.BudgetID().String(),
		Amount:     item.Amount().Int64(),
		OccurredOn: item.OccurredOn().String(),
		Category:   string(item.Category()),
		Note:       item.Note(),
		CreatedAt:  item.CreatedAt(),
		UpdatedAt:  item.UpdatedAt(),
	}
}

func mapExpenses(items []expense.Expense) []expenseDTO {
	result := make([]expenseDTO, 0, len(items))
	for _, item := range items {
		result = append(result, mapExpense(item))
	}
	return result
}

type stateSnapshotDTO struct {
	SafeToSpendToday int64 `json:"safeToSpendToday"`
	TodayAllocation  int64 `json:"todayAllocation"`
	TodaySpent       int64 `json:"todaySpent"`
	RemainingBudget  int64 `json:"remainingBudget"`
	Deficit          int64 `json:"deficit"`
}

type nextActiveDayImpactDTO struct {
	Date             string `json:"date"`
	AllocationBefore int64  `json:"allocationBefore"`
	AllocationAfter  int64  `json:"allocationAfter"`
}

type expenseImpactDTO struct {
	ReferenceDate string                  `json:"referenceDate"`
	Before        stateSnapshotDTO        `json:"before"`
	After         stateSnapshotDTO        `json:"after"`
	NextActiveDay *nextActiveDayImpactDTO `json:"nextActiveDay,omitempty"`
}

func mapSnapshot(snapshot engine.StateSnapshot) stateSnapshotDTO {
	return stateSnapshotDTO{
		SafeToSpendToday: snapshot.SafeToSpendToday.Int64(),
		TodayAllocation:  snapshot.TodayAllocation.Int64(),
		TodaySpent:       snapshot.TodaySpent.Int64(),
		RemainingBudget:  snapshot.RemainingBudget.Int64(),
		Deficit:          snapshot.Deficit.Int64(),
	}
}

func mapImpact(impact *engine.ExpenseImpact) *expenseImpactDTO {
	if impact == nil {
		return nil
	}
	result := &expenseImpactDTO{
		ReferenceDate: impact.ReferenceDate.String(),
		Before:        mapSnapshot(impact.Before),
		After:         mapSnapshot(impact.After),
	}
	if impact.NextActiveDay != nil {
		result.NextActiveDay = &nextActiveDayImpactDTO{
			Date:             impact.NextActiveDay.Date.String(),
			AllocationBefore: impact.NextActiveDay.AllocationBefore.Int64(),
			AllocationAfter:  impact.NextActiveDay.AllocationAfter.Int64(),
		}
	}
	return result
}

type dayStateDTO struct {
	Date       string `json:"date"`
	IsEligible bool   `json:"isEligible"`
	Closed     bool   `json:"closed"`
	HasExpense bool   `json:"hasExpense"`
}

type weekDTO struct {
	StartDate    string        `json:"startDate"`
	EndDate      string        `json:"endDate"`
	Days         []dayStateDTO `json:"days"`
	EligibleDays int           `json:"eligibleDays"`
	TargetDays   int           `json:"targetDays"`
	ClosedCount  int           `json:"closedCount"`
	Achieved     bool          `json:"achieved"`
	Applicable   bool          `json:"applicable"`
}

type badgeDTO struct {
	Code   string `json:"code"`
	Earned bool   `json:"earned"`
}

type progressDTO struct {
	ReferenceDate       string     `json:"referenceDate"`
	Week                weekDTO    `json:"week"`
	CurrentWeeklyStreak int        `json:"currentWeeklyStreak"`
	LongestWeeklyStreak int        `json:"longestWeeklyStreak"`
	LastClosureDate     string     `json:"lastClosureDate"`
	TotalClosedDays     int        `json:"totalClosedDays"`
	TotalNoSpendDays    int        `json:"totalNoSpendDays"`
	Badges              []badgeDTO `json:"badges"`
	HasActiveBudget     bool       `json:"hasActiveBudget"`
}

func mapProgress(item *progress.Progress) progressDTO {
	days := make([]dayStateDTO, 0, len(item.Week.Days))
	for _, day := range item.Week.Days {
		days = append(days, dayStateDTO{
			Date:       day.Date.String(),
			IsEligible: day.IsEligible,
			Closed:     day.Closed,
			HasExpense: day.HasExpense,
		})
	}
	badges := make([]badgeDTO, 0, len(item.Badges))
	for _, badge := range item.Badges {
		badges = append(badges, badgeDTO{Code: string(badge.Code), Earned: badge.Earned})
	}
	lastClosure := ""
	if !item.LastClosureDate.IsZero() {
		lastClosure = item.LastClosureDate.String()
	}
	return progressDTO{
		ReferenceDate: item.ReferenceDate.String(),
		Week: weekDTO{
			StartDate:    item.Week.StartDate.String(),
			EndDate:      item.Week.EndDate.String(),
			Days:         days,
			EligibleDays: item.Week.EligibleDays,
			TargetDays:   item.Week.TargetDays,
			ClosedCount:  item.Week.ClosedCount,
			Achieved:     item.Week.Achieved,
			Applicable:   item.Week.Applicable,
		},
		CurrentWeeklyStreak: item.CurrentWeeklyStreak,
		LongestWeeklyStreak: item.LongestWeeklyStreak,
		LastClosureDate:     lastClosure,
		TotalClosedDays:     item.TotalClosedDays,
		TotalNoSpendDays:    item.TotalNoSpendDays,
		Badges:              badges,
		HasActiveBudget:     item.HasActiveBudget,
	}
}
