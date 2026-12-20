package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/goal"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type GoalHandler struct {
	goals *service.GoalService
}

func NewGoalHandler(goals *service.GoalService) *GoalHandler {
	return &GoalHandler{goals: goals}
}

type createGoalRequest struct {
	Name                  string  `json:"name"`
	TargetAmount          int64   `json:"targetAmount"`
	TargetDate            string  `json:"targetDate"`
	ContributionPerPeriod int64   `json:"contributionPerPeriod"`
	BudgetID              *string `json:"budgetId"`
}

type updateGoalRequest struct {
	Name                  *string `json:"name"`
	TargetAmount          *int64  `json:"targetAmount"`
	TargetDate            *string `json:"targetDate"`
	ContributionPerPeriod *int64  `json:"contributionPerPeriod"`
	BudgetID              *string `json:"budgetId"`
	Status                *string `json:"status"`
}

type createContributionRequest struct {
	Amount        int64   `json:"amount"`
	OccurredOn    string  `json:"occurredOn"`
	Note          string  `json:"note"`
	ReferenceDate *string `json:"referenceDate"`
}

type goalProgressDTO struct {
	SavedAmount     int64 `json:"savedAmount"`
	RemainingAmount int64 `json:"remainingAmount"`
	ProgressBps     int   `json:"progressBps"`
	Achieved        bool  `json:"achieved"`
	Overdue         bool  `json:"overdue"`
	ShortfallAmount int64 `json:"shortfallAmount"`
}

func mapGoalProgress(progress goal.Progress) goalProgressDTO {
	return goalProgressDTO{
		SavedAmount:     progress.SavedAmount.Int64(),
		RemainingAmount: progress.RemainingAmount.Int64(),
		ProgressBps:     progress.ProgressBps,
		Achieved:        progress.Achieved,
		Overdue:         progress.Overdue,
		ShortfallAmount: progress.ShortfallAmount.Int64(),
	}
}

type goalDTO struct {
	ID                    string          `json:"id"`
	Name                  string          `json:"name"`
	TargetAmount          int64           `json:"targetAmount"`
	TargetDate            string          `json:"targetDate"`
	ContributionPerPeriod int64           `json:"contributionPerPeriod"`
	BudgetID              *string         `json:"budgetId"`
	Status                string          `json:"status"`
	Progress              goalProgressDTO `json:"progress"`
	CreatedAt             time.Time       `json:"createdAt"`
	UpdatedAt             time.Time       `json:"updatedAt"`
}

func mapGoalView(view service.GoalProgressView) goalDTO {
	var budgetID *string
	if view.Goal.HasBudget() {
		value := view.Goal.BudgetID().String()
		budgetID = &value
	}
	return goalDTO{
		ID:                    view.Goal.ID().String(),
		Name:                  view.Goal.Name(),
		TargetAmount:          view.Goal.TargetAmount().Int64(),
		TargetDate:            view.Goal.TargetDate().String(),
		ContributionPerPeriod: view.Goal.ContributionPerPeriod().Int64(),
		BudgetID:              budgetID,
		Status:                string(view.Goal.Status()),
		Progress:              mapGoalProgress(view.Progress),
		CreatedAt:             view.Goal.CreatedAt(),
		UpdatedAt:             view.Goal.UpdatedAt(),
	}
}

type contributionDTO struct {
	ID         string    `json:"id"`
	GoalID     string    `json:"goalId"`
	Amount     int64     `json:"amount"`
	OccurredOn string    `json:"occurredOn"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"createdAt"`
}

func mapContribution(item goal.Contribution) contributionDTO {
	return contributionDTO{
		ID:         item.ID().String(),
		GoalID:     item.GoalID().String(),
		Amount:     item.Amount().Int64(),
		OccurredOn: item.OccurredOn().String(),
		Note:       item.Note(),
		CreatedAt:  item.CreatedAt(),
	}
}

type contributionMutationDTO struct {
	Contribution contributionDTO `json:"contribution"`
	Progress     goalProgressDTO `json:"progress"`
}

func (h *GoalHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var dateParam *string
	if raw, exists := c.GetQuery("date"); exists {
		dateParam = &raw
	}
	views, err := h.goals.List(c.Request.Context(), userID, dateParam)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	out := make([]goalDTO, 0, len(views))
	for _, view := range views {
		out = append(out, mapGoalView(view))
	}
	httpapi.Data(c, http.StatusOK, out)
}

func (h *GoalHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req createGoalRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	view, err := h.goals.Create(c.Request.Context(), userID, service.CreateGoalInput{
		Name: req.Name, TargetAmount: req.TargetAmount, TargetDate: req.TargetDate,
		ContributionPerPeriod: req.ContributionPerPeriod, BudgetID: req.BudgetID,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, mapGoalView(view))
}

func (h *GoalHandler) Update(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	goalID, err := parseUUIDParam(c, "goalId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req updateGoalRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	view, err := h.goals.Update(c.Request.Context(), userID, goalID, service.UpdateGoalInput{
		Name: req.Name, TargetAmount: req.TargetAmount, TargetDate: req.TargetDate,
		ContributionPerPeriod: req.ContributionPerPeriod, BudgetID: req.BudgetID, Status: req.Status,
	})
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapGoalView(view))
}

func (h *GoalHandler) Delete(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	goalID, err := parseUUIDParam(c, "goalId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.goals.Delete(c.Request.Context(), userID, goalID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *GoalHandler) ListContributions(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	goalID, err := parseUUIDParam(c, "goalId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	items, err := h.goals.ListContributions(c.Request.Context(), userID, goalID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	out := make([]contributionDTO, 0, len(items))
	for _, item := range items {
		out = append(out, mapContribution(item))
	}
	httpapi.Data(c, http.StatusOK, out)
}

func (h *GoalHandler) CreateContribution(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	goalID, err := parseUUIDParam(c, "goalId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req createContributionRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.goals.CreateContribution(
		c.Request.Context(), userID, goalID,
		service.CreateContributionInput{
			Amount: req.Amount, OccurredOn: req.OccurredOn, Note: req.Note, ReferenceDate: req.ReferenceDate,
		},
		c.GetHeader("Idempotency-Key"),
	)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, contributionMutationDTO{
		Contribution: mapContribution(result.Contribution),
		Progress:     mapGoalProgress(result.Progress),
	})
}

func (h *GoalHandler) DeleteContribution(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	goalID, err := parseUUIDParam(c, "goalId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	contributionID, err := parseUUIDParam(c, "contributionId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.goals.DeleteContribution(c.Request.Context(), userID, goalID, contributionID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
