package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/middleware"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type AccountHandler struct {
	account *service.AccountService
	config  config.Config
}

func NewAccountHandler(account *service.AccountService, cfg config.Config) *AccountHandler {
	return &AccountHandler{account: account, config: cfg}
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

type exportClosureDTO struct {
	Date string `json:"date"`
}

type exportGoalDTO struct {
	ID                    string    `json:"id"`
	Name                  string    `json:"name"`
	TargetAmount          int64     `json:"targetAmount"`
	TargetDate            string    `json:"targetDate"`
	ContributionPerPeriod int64     `json:"contributionPerPeriod"`
	BudgetID              *string   `json:"budgetId"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

func mapExportGoal(item goal.Goal) exportGoalDTO {
	var budgetID *string
	if item.HasBudget() {
		value := item.BudgetID().String()
		budgetID = &value
	}
	return exportGoalDTO{
		ID:                    item.ID().String(),
		Name:                  item.Name(),
		TargetAmount:          item.TargetAmount().Int64(),
		TargetDate:            item.TargetDate().String(),
		ContributionPerPeriod: item.ContributionPerPeriod().Int64(),
		BudgetID:              budgetID,
		Status:                string(item.Status()),
		CreatedAt:             item.CreatedAt(),
		UpdatedAt:             item.UpdatedAt(),
	}
}

type exportDataDTO struct {
	ExportedAt              time.Time                    `json:"exportedAt"`
	User                    userResponse                 `json:"user"`
	Budgets                 []budgetDTO                  `json:"budgets"`
	Expenses                []expenseDTO                 `json:"expenses"`
	DayClosures             []exportClosureDTO           `json:"dayClosures"`
	PlannedItems            []plannedItemDTO             `json:"plannedItems"`
	Goals                   []exportGoalDTO              `json:"goals"`
	GoalContributions       []contributionDTO            `json:"goalContributions"`
	ImportBatches           []importBatchDTO             `json:"importBatches"`
	NotificationPreferences []notificationPreferencesDTO `json:"notificationPreferences"`
}

func (h *AccountHandler) Export(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return
	}
	data, err := h.account.Export(c.Request.Context(), principal.User.ID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	closures := make([]exportClosureDTO, 0, len(data.DayClosures))
	for _, date := range data.DayClosures {
		closures = append(closures, exportClosureDTO{Date: date.String()})
	}
	goals := make([]exportGoalDTO, 0, len(data.Goals))
	for _, item := range data.Goals {
		goals = append(goals, mapExportGoal(item))
	}
	contributions := make([]contributionDTO, 0, len(data.GoalContributions))
	for _, item := range data.GoalContributions {
		contributions = append(contributions, mapContribution(item))
	}
	importBatches := make([]importBatchDTO, 0, len(data.ImportBatches))
	for _, item := range data.ImportBatches {
		importBatches = append(importBatches, mapImportBatch(item))
	}
	preferences := make([]notificationPreferencesDTO, 0, len(data.NotificationPreferences))
	for _, item := range data.NotificationPreferences {
		preferences = append(preferences, mapNotificationPreferences(item))
	}
	httpapi.Data(c, http.StatusOK, exportDataDTO{
		ExportedAt:              data.ExportedAt,
		User:                    mapUser(principal.User),
		Budgets:                 mapBudgets(data.Budgets),
		Expenses:                mapExpenses(data.Expenses),
		DayClosures:             closures,
		PlannedItems:            mapPlannedItems(data.PlannedItems),
		Goals:                   goals,
		GoalContributions:       contributions,
		ImportBatches:           importBatches,
		NotificationPreferences: preferences,
	})
}

func (h *AccountHandler) ExportBudgetCSV(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	content, err := h.account.ExportBudgetCSV(c.Request.Context(), userID, budgetID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	filename := fmt.Sprintf("budget-%s.csv", budgetID.String())
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

func (h *AccountHandler) DeleteMe(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return
	}
	var req deleteAccountRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.account.DeleteAccount(c.Request.Context(), principal.User.ID, req.Password); err != nil {
		httpapi.Error(c, err)
		return
	}
	clearSessionCookie(c, h.config)
	c.Status(http.StatusNoContent)
}
