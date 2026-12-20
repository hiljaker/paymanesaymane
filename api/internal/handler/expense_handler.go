package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type ExpenseHandler struct {
	expenses *service.ExpenseService
}

func NewExpenseHandler(expenses *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{expenses: expenses}
}

type createExpenseRequest struct {
	Amount        int64   `json:"amount"`
	OccurredOn    string  `json:"occurredOn"`
	Category      string  `json:"category"`
	Note          string  `json:"note"`
	ReferenceDate *string `json:"referenceDate"`
}

type updateExpenseRequest struct {
	Amount        *int64  `json:"amount"`
	OccurredOn    *string `json:"occurredOn"`
	Category      *string `json:"category"`
	Note          *string `json:"note"`
	ReferenceDate *string `json:"referenceDate"`
}

type expenseMutationResponse struct {
	Expense *expenseDTO       `json:"expense,omitempty"`
	State   budgetStateDTO    `json:"state"`
	Impact  *expenseImpactDTO `json:"impact,omitempty"`
}

func (h *ExpenseHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	items, err := h.expenses.List(c.Request.Context(), userID, budgetID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapExpenses(items))
}

func (h *ExpenseHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	budgetID, err := parseUUIDParam(c, "budgetId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req createExpenseRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.expenses.Create(c.Request.Context(), userID, budgetID, service.CreateExpenseInput{
		Amount:        req.Amount,
		OccurredOn:    req.OccurredOn,
		Category:      req.Category,
		Note:          req.Note,
		ReferenceDate: req.ReferenceDate,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	resp := expenseMutationResponse{
		State:  mapState(result.State),
		Impact: mapImpact(result.Impact),
	}
	if result.Expense != nil {
		expenseDTO := mapExpense(*result.Expense)
		resp.Expense = &expenseDTO
	}
	httpapi.Data(c, http.StatusCreated, resp)
}

func (h *ExpenseHandler) Update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	expenseID, err := parseUUIDParam(c, "expenseId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req updateExpenseRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.expenses.Update(c.Request.Context(), userID, expenseID, service.UpdateExpenseInput{
		Amount:        req.Amount,
		OccurredOn:    req.OccurredOn,
		Category:      req.Category,
		Note:          req.Note,
		ReferenceDate: req.ReferenceDate,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	resp := expenseMutationResponse{
		State:  mapState(result.State),
		Impact: mapImpact(result.Impact),
	}
	if result.Expense != nil {
		expenseDTO := mapExpense(*result.Expense)
		resp.Expense = &expenseDTO
	}
	httpapi.Data(c, http.StatusOK, resp)
}

func (h *ExpenseHandler) Delete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	expenseID, err := parseUUIDParam(c, "expenseId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var dateParam *string
	if raw, exists := c.GetQuery("date"); exists {
		dateParam = &raw
	}
	result, err := h.expenses.Delete(c.Request.Context(), userID, expenseID, dateParam)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, expenseMutationResponse{
		State:  mapState(result.State),
		Impact: mapImpact(result.Impact),
	})
}
