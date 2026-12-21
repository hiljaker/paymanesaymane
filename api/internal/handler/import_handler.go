package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/importer"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type ImportHandler struct {
	imports  *service.ImportService
	maxBytes int64
}

func NewImportHandler(imports *service.ImportService, maxBytes int64) *ImportHandler {
	if maxBytes <= 0 {
		maxBytes = 5 << 20
	}
	return &ImportHandler{imports: imports, maxBytes: maxBytes}
}

type importUploadDTO struct {
	ID         string     `json:"id"`
	BudgetID   string     `json:"budgetId"`
	Filename   string     `json:"filename"`
	Status     string     `json:"status"`
	Columns    []string   `json:"columns"`
	RowCount   int        `json:"rowCount"`
	SampleRows [][]string `json:"sampleRows"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type importPreviewRowDTO struct {
	RowNumber             int    `json:"rowNumber"`
	Date                  string `json:"date"`
	Amount                int64  `json:"amount"`
	Description           string `json:"description"`
	NormalizedDescription string `json:"normalizedDescription"`
	Status                string `json:"status"`
	ErrorCode             string `json:"errorCode,omitempty"`
	ErrorMessage          string `json:"errorMessage,omitempty"`
	Fingerprint           string `json:"fingerprint,omitempty"`
}

type importPreviewDTO struct {
	BatchID        string                `json:"batchId"`
	Columns        []string              `json:"columns"`
	Rows           []importPreviewRowDTO `json:"rows"`
	ValidCount     int                   `json:"validCount"`
	ErrorCount     int                   `json:"errorCount"`
	DuplicateCount int                   `json:"duplicateCount"`
	IgnoredCount   int                   `json:"ignoredCount"`
}

type importCommitRequest struct {
	Mapping       importer.Mapping  `json:"mapping"`
	RowNumbers    []int             `json:"rowNumbers"`
	Category      string            `json:"category"`
	CategoryByRow map[string]string `json:"categoryByRow"`
	ReferenceDate *string           `json:"referenceDate"`
}

type importBatchDTO struct {
	ID          string     `json:"id"`
	BudgetID    string     `json:"budgetId"`
	Filename    string     `json:"filename"`
	Status      string     `json:"status"`
	Columns     []string   `json:"columns"`
	RowCount    int        `json:"rowCount"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	CommittedAt *time.Time `json:"committedAt"`
	UndoneAt    *time.Time `json:"undoneAt"`
}

func mapImportBatch(batch repository.ImportBatch) importBatchDTO {
	return importBatchDTO{
		ID: batch.ID.String(), BudgetID: batch.BudgetID.String(), Filename: batch.Filename,
		Status: batch.Status, Columns: batch.Columns, RowCount: batch.RowCount,
		CreatedAt: batch.CreatedAt, UpdatedAt: batch.UpdatedAt,
		CommittedAt: batch.CommittedAt, UndoneAt: batch.UndoneAt,
	}
}

func (h *ImportHandler) Upload(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if !strings.HasPrefix(strings.ToLower(c.GetHeader("Content-Type")), "multipart/form-data") {
		httpapi.Error(c, apperror.BadRequest("INVALID_REQUEST", "Gunakan multipart/form-data dengan field file dan budgetId."))
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBytes+1<<20)
	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) || strings.Contains(strings.ToLower(err.Error()), "too large") {
			httpapi.Error(c, apperror.TooLarge("PAYLOAD_TOO_LARGE", "Ukuran file impor melebihi batas."))
			return
		}
		httpapi.Error(c, apperror.BadRequest("INVALID_REQUEST", "Form upload tidak valid."))
		return
	}
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	budgetID, err := uuid.Parse(strings.TrimSpace(c.Request.FormValue("budgetId")))
	if err != nil {
		httpapi.Error(c, badRequest("INVALID_UUID", "budgetId tidak valid."))
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		httpapi.Error(c, apperror.BadRequest("INVALID_REQUEST", "Field file wajib berisi file CSV atau XLSX."))
		return
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, h.maxBytes+1))
	if err != nil {
		httpapi.Error(c, apperror.BadRequest("UNSUPPORTED_IMPORT_FILE", "File tidak dapat dibaca."))
		return
	}
	if int64(len(data)) > h.maxBytes {
		httpapi.Error(c, apperror.TooLarge("PAYLOAD_TOO_LARGE", "Ukuran file impor melebihi batas."))
		return
	}
	result, err := h.imports.Upload(c.Request.Context(), userID, budgetID, header.Filename, data)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, importUploadDTO{
		ID: result.Batch.ID.String(), BudgetID: result.Batch.BudgetID.String(),
		Filename: result.Batch.Filename, Status: result.Batch.Status,
		Columns: result.Batch.Columns, RowCount: result.Batch.RowCount,
		SampleRows: result.SampleRows, CreatedAt: result.Batch.CreatedAt,
	})
}

func (h *ImportHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	batchID, err := parseUUIDParam(c, "importId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.imports.Resume(c.Request.Context(), userID, batchID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, importUploadDTO{
		ID: result.Batch.ID.String(), BudgetID: result.Batch.BudgetID.String(),
		Filename: result.Batch.Filename, Status: result.Batch.Status,
		Columns: result.Batch.Columns, RowCount: result.Batch.RowCount,
		SampleRows: result.SampleRows, CreatedAt: result.Batch.CreatedAt,
	})
}

func (h *ImportHandler) Preview(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	batchID, err := parseUUIDParam(c, "importId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var mapping importer.Mapping
	if err := httpapi.DecodeJSON(c, &mapping); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.imports.Preview(c.Request.Context(), userID, batchID, mapping)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	rows := make([]importPreviewRowDTO, 0, len(result.Summary.Rows))
	for _, row := range result.Summary.Rows {
		rows = append(rows, importPreviewRowDTO{
			RowNumber: row.RowNumber, Date: row.Date, Amount: row.Amount,
			Description: row.Description, NormalizedDescription: row.NormalizedDescription,
			Status: row.Status, ErrorCode: row.ErrorCode, ErrorMessage: row.ErrorMessage,
			Fingerprint: row.Fingerprint,
		})
	}
	httpapi.Data(c, http.StatusOK, importPreviewDTO{
		BatchID: result.BatchID.String(), Columns: result.Columns, Rows: rows,
		ValidCount: result.Summary.ValidCount, ErrorCount: result.Summary.ErrorCount,
		DuplicateCount: result.Summary.DuplicateCount, IgnoredCount: result.Summary.IgnoredCount,
	})
}

func (h *ImportHandler) Commit(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	batchID, err := parseUUIDParam(c, "importId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	var req importCommitRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	summary, err := h.imports.Commit(c.Request.Context(), userID, batchID, service.ImportCommitInput{
		Mapping: req.Mapping, RowNumbers: req.RowNumbers, Category: req.Category,
		CategoryByRow: req.CategoryByRow, ReferenceDate: req.ReferenceDate,
	}, c.GetHeader("Idempotency-Key"))
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, summary)
}

func (h *ImportHandler) Undo(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	batchID, err := parseUUIDParam(c, "importId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	summary, err := h.imports.Undo(c.Request.Context(), userID, batchID)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, summary)
}

func (h *ImportHandler) Discard(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	batchID, err := parseUUIDParam(c, "importId")
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.imports.Discard(c.Request.Context(), userID, batchID); err != nil {
		httpapi.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ImportHandler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var budgetID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("budgetId")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpapi.Error(c, badRequest("INVALID_UUID", "budgetId tidak valid."))
			return
		}
		budgetID = &parsed
	}
	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 100 {
			httpapi.Error(c, badRequest("INVALID_LIMIT", "limit harus 1-100."))
			return
		}
		limit = parsed
	}
	offset := 0
	if raw := strings.TrimSpace(c.Query("cursor")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			httpapi.Error(c, badRequest("INVALID_CURSOR", "cursor tidak valid."))
			return
		}
		offset = parsed
	}
	batches, err := h.imports.List(c.Request.Context(), userID, budgetID, limit, offset)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	items := make([]importBatchDTO, 0, len(batches))
	for _, batch := range batches {
		items = append(items, mapImportBatch(batch))
	}
	nextCursor := ""
	if len(batches) == limit {
		nextCursor = strconv.Itoa(offset + limit)
	}
	httpapi.Data(c, http.StatusOK, gin.H{"items": items, "nextCursor": nextCursor})
}

func badRequest(code, message string) error {
	return apperror.BadRequest(code, message)
}
