package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/planned"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type CommitmentHandler struct {
	commitments *service.CommitmentService
}

func NewCommitmentHandler(commitments *service.CommitmentService) *CommitmentHandler {
	return &CommitmentHandler{commitments: commitments}
}

type createPlannedItemRequest struct {
	Direction string  `json:"direction"`
	BudgetID  *string `json:"budgetId"`
	Name      string  `json:"name"`
	Amount    int64   `json:"amount"`
	Category  string  `json:"category"`
	Note      string  `json:"note"`
	Frequency string  `json:"frequency"`
	Interval  int     `json:"interval"`
	StartDate string  `json:"startDate"`
	EndDate   *string `json:"endDate"`
}

type updatePlannedItemRequest struct {
	Direction *string `json:"direction"`
	BudgetID  *string `json:"budgetId"`
	Name      *string `json:"name"`
	Amount    *int64  `json:"amount"`
	Category  *string `json:"category"`
	Note      *string `json:"note"`
	Frequency *string `json:"frequency"`
	Interval  *int    `json:"interval"`
	StartDate *string `json:"startDate"`
	EndDate   *string `json:"endDate"`
}

type payOccurrenceRequest struct {
	ReferenceDate *string `json:"referenceDate"`
}

type plannedItemDTO struct {
	ID        string    `json:"id"`
	BudgetID  *string   `json:"budgetId"`
	Direction string    `json:"direction"`
	Name      string    `json:"name"`
	Amount    int64     `json:"amount"`
	Category  string    `json:"category"`
	Note      string    `json:"note"`
	Frequency string    `json:"frequency"`
	Interval  int       `json:"interval"`
	StartDate string    `json:"startDate"`
	EndDate   *string   `json:"endDate"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func mapPlannedItem(item planned.Item) plannedItemDTO {
	var budgetID *string
	if item.Direction() == planned.DirectionExpense {
		value := item.BudgetID().String()
		budgetID = &value
	}
	var endDate *string
	if item.Schedule().HasEndDate() {
		value := item.Schedule().EndDate().String()
		endDate = &value
	}
	return plannedItemDTO{
		ID:        item.ID().String(),
		BudgetID:  budgetID,
		Direction: string(item.Direction()),
		Name:      item.Name(),
		Amount:    item.Amount().Int64(),
		Category:  string(item.Category()),
		Note:      item.Note(),
		Frequency: string(item.Schedule().Frequency()),
		Interval:  item.Schedule().Interval(),
		StartDate: item.Schedule().StartDate().String(),
		EndDate:   endDate,
		CreatedAt: item.CreatedAt(),
		UpdatedAt: item.UpdatedAt(),
	}
}

func mapPlannedItems(items []planned.Item) []plannedItemDTO {
	out := make([]plannedItemDTO, 0, len(items))
	for _, item := range items {
		out = append(out, mapPlannedItem(item))
	}
	return out
}

type occurrenceDTO struct {
	PlannedItemID string  `json:"plannedItemId"`
	BudgetID      *string `json:"budgetId"`
	Direction     string  `json:"direction"`
	Name          string  `json:"name"`
	Amount        int64   `json:"amount"`
	Category      string  `json:"category"`
	Note          string  `json:"note"`
	Date          string  `json:"date"`
	Status        string  `json:"status"`
	ExpenseID     *string `json:"expenseId"`
}

func mapOccurrence(view service.OccurrenceView) occurrenceDTO {
	var budgetID *string
	if view.Item.Direction() == planned.DirectionExpense {
		value := view.Item.BudgetID().String()
		budgetID = &value
	}
	var expenseID *string
	if view.Exception != nil && view.Exception.Status() == planned.ExceptionStatusPaid {
		value := view.Exception.ExpenseID().String()
		expenseID = &value
	}
	return occurrenceDTO{
		PlannedItemID: view.Item.ID().String(),
		BudgetID:      budgetID,
		Direction:     string(view.Item.Direction()),
		Name:          view.Item.Name(),
		Amount:        view.Item.Amount().Int64(),
		Category:      string(view.Item.Category()),
		Note:          view.Item.Note(),
		Date:          view.Date.String(),
		Status:        string(view.Status),
		ExpenseID:     expenseID,
	}
}

func (h *CommitmentHandler) ListItems(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	items, err := h.commitments.List(c.Request.Context(), userID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapPlannedItems(items))
}

func (h *CommitmentHandler) CreateItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req createPlannedItemRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	item, err := h.commitments.Create(c.Request.Context(), userID, service.PlannedItemInput{
		Direction: req.Direction, BudgetID: req.BudgetID, Name: req.Name,
		Amount: req.Amount, Category: req.Category, Note: req.Note,
		Frequency: req.Frequency, Interval: req.Interval, StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, mapPlannedItem(item))
}

func (h *CommitmentHandler) UpdateItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req updatePlannedItemRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	item, err := h.commitments.Update(c.Request.Context(), userID, itemID, service.UpdatePlannedItemInput{
		Direction: req.Direction, BudgetID: req.BudgetID, Name: req.Name,
		Amount: req.Amount, Category: req.Category, Note: req.Note,
		Frequency: req.Frequency, Interval: req.Interval, StartDate: req.StartDate, EndDate: req.EndDate,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapPlannedItem(item))
}

func (h *CommitmentHandler) DeleteItem(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.commitments.Delete(c.Request.Context(), userID, itemID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *CommitmentHandler) ListOccurrences(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	from, hasFrom := c.GetQuery("from")
	to, hasTo := c.GetQuery("to")
	if !hasFrom || !hasTo || from == "" || to == "" {
		httpapi.Error(c, apperror.BadRequest("INVALID_OCCURRENCE_RANGE", "Parameter from dan to wajib diisi."))
		return
	}
	var referenceDate *string
	if raw, exists := c.GetQuery("date"); exists {
		referenceDate = &raw
	}
	views, err := h.commitments.ListOccurrences(c.Request.Context(), userID, from, to, referenceDate)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	out := make([]occurrenceDTO, 0, len(views))
	for _, view := range views {
		out = append(out, mapOccurrence(view))
	}
	httpapi.Data(c, http.StatusOK, out)
}

func (h *CommitmentHandler) Pay(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req payOccurrenceRequest
	if c.Request.ContentLength > 0 {
		if err := httpapi.DecodeJSON(c, &req); err != nil {
			httpapi.Error(c, err)
			return
		}
	}
	result, err := h.commitments.Pay(c.Request.Context(), userID, itemID, c.Param("date"), req.ReferenceDate)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	resp := expenseMutationResponse{State: mapState(result.State), Impact: mapImpact(result.Impact)}
	if result.Expense != nil {
		dto := mapExpense(*result.Expense)
		resp.Expense = &dto
	}
	httpapi.Data(c, http.StatusOK, resp)
}

func (h *CommitmentHandler) Skip(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.commitments.Skip(c.Request.Context(), userID, itemID, c.Param("date")); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *CommitmentHandler) Unskip(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	itemID, err := parseUUIDParam(c, "itemId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.commitments.Unskip(c.Request.Context(), userID, itemID, c.Param("date")); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
