package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/engine"
	"github.com/hiljaker/paymanesaymane/api/internal/middleware"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type BudgetHandler struct {
	budgets *service.BudgetService
}

func NewBudgetHandler(budgets *service.BudgetService) *BudgetHandler {
	return &BudgetHandler{budgets: budgets}
}

type activeDaysRequest struct {
	Type   string `json:"type"`
	Custom []int  `json:"custom"`
}

type createBudgetRequest struct {
	Name           string            `json:"name"`
	Amount         int64             `json:"amount"`
	StartDate      string            `json:"startDate"`
	EndDate        string            `json:"endDate"`
	ActiveDays     activeDaysRequest `json:"activeDays"`
	AllocationMode string            `json:"allocationMode"`
}

type updateBudgetRequest struct {
	Name           *string            `json:"name"`
	Amount         *int64             `json:"amount"`
	StartDate      *string            `json:"startDate"`
	EndDate        *string            `json:"endDate"`
	ActiveDays     *activeDaysRequest `json:"activeDays"`
	AllocationMode *string            `json:"allocationMode"`
}

func (h *BudgetHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	items, err := h.budgets.List(c.Request.Context(), userID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapBudgets(items))
}

func (h *BudgetHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req createBudgetRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	item, err := h.budgets.Create(c.Request.Context(), userID, service.CreateBudgetInput{
		Name:           req.Name,
		Amount:         req.Amount,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ActiveDays:     service.ActiveDaysInput{Type: req.ActiveDays.Type, Custom: req.ActiveDays.Custom},
		AllocationMode: req.AllocationMode,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, mapBudget(item))
}

func (h *BudgetHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	item, err := h.budgets.Get(c.Request.Context(), userID, budgetID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapBudget(item))
}

func (h *BudgetHandler) Update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req updateBudgetRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	var activeDays *service.ActiveDaysInput
	if req.ActiveDays != nil {
		activeDays = &service.ActiveDaysInput{Type: req.ActiveDays.Type, Custom: req.ActiveDays.Custom}
	}
	item, err := h.budgets.Update(c.Request.Context(), userID, budgetID, service.UpdateBudgetInput{
		Name:           req.Name,
		Amount:         req.Amount,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ActiveDays:     activeDays,
		AllocationMode: req.AllocationMode,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapBudget(item))
}

func (h *BudgetHandler) Delete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.budgets.Delete(c.Request.Context(), userID, budgetID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BudgetHandler) Complete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var dateParam *string
	if raw, exists := c.GetQuery("date"); exists {
		dateParam = &raw
	}
	item, err := h.budgets.Complete(c.Request.Context(), userID, budgetID, dateParam)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapBudget(item))
}

func (h *BudgetHandler) State(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var dateParam *string
	if raw, exists := c.GetQuery("date"); exists {
		dateParam = &raw
	}
	state, err := h.budgets.State(c.Request.Context(), userID, budgetID, dateParam)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapState(state))
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return uuid.Nil, false
	}
	return principal.User.ID, true
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(c.Param(name))
	if err != nil {
		return uuid.Nil, apperror.BadRequest("INVALID_ID", "ID tidak valid.")
	}
	return parsed, nil
}

type previewRequest struct {
	Amount int64   `json:"amount"`
	Date   *string `json:"date"`
}

type previewResultDTO struct {
	ReferenceDate string                  `json:"referenceDate"`
	Before        stateSnapshotDTO        `json:"before"`
	After         stateSnapshotDTO        `json:"after"`
	NextActiveDay *nextActiveDayImpactDTO `json:"nextActiveDay,omitempty"`
	Pace          string                  `json:"pace"`
}

func mapPreview(result *engine.PreviewResult) previewResultDTO {
	dto := previewResultDTO{
		ReferenceDate: result.ReferenceDate.String(),
		Before:        mapSnapshot(result.Before),
		After:         mapSnapshot(result.After),
		Pace:          string(result.Pace),
	}
	if result.NextActiveDay != nil {
		dto.NextActiveDay = &nextActiveDayImpactDTO{
			Date:             result.NextActiveDay.Date.String(),
			AllocationBefore: result.NextActiveDay.AllocationBefore.Int64(),
			AllocationAfter:  result.NextActiveDay.AllocationAfter.Int64(),
		}
	}
	return dto
}

func (h *BudgetHandler) Preview(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req previewRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.budgets.Preview(c.Request.Context(), userID, budgetID, req.Amount, req.Date)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapPreview(result))
}
