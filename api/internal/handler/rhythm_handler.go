package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type RhythmHandler struct {
	rhythm *service.RhythmService
}

func NewRhythmHandler(rhythm *service.RhythmService) *RhythmHandler {
	return &RhythmHandler{rhythm: rhythm}
}

type createClosureRequest struct {
	Date          string  `json:"date"`
	ReferenceDate *string `json:"referenceDate"`
}

func (h *RhythmHandler) CreateClosure(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var req createClosureRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	date, created, err := h.rhythm.CreateClosure(c.Request.Context(), userID, req.Date, req.ReferenceDate)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpapi.Data(c, status, gin.H{"date": date.String()})
}

func (h *RhythmHandler) DeleteClosure(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if err := h.rhythm.DeleteClosure(c.Request.Context(), userID, c.Param("date")); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *RhythmHandler) Progress(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var dateParam *string
	if raw, exists := c.GetQuery("date"); exists {
		dateParam = &raw
	}
	progressResult, err := h.rhythm.Progress(c.Request.Context(), userID, dateParam)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, mapProgress(progressResult))
}
