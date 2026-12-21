package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
	"github.com/hiljaker/paymanesaymane/api/internal/importer"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type ImportUploadResult struct {
	Batch      repository.ImportBatch
	SampleRows [][]string
}

type ImportPreviewResult struct {
	BatchID uuid.UUID
	Columns []string
	Summary importer.PreviewSummary
}

type ImportCommitInput struct {
	Mapping       importer.Mapping
	RowNumbers    []int
	Category      string
	CategoryByRow map[string]string
	ReferenceDate *string
}

type ImportCommitSummary struct {
	BatchID       string   `json:"batchId"`
	Status        string   `json:"status"`
	CreatedCount  int      `json:"createdCount"`
	SkippedCount  int      `json:"skippedCount"`
	TotalSelected int      `json:"totalSelected"`
	ExpenseIDs    []string `json:"expenseIds"`
}

type ImportUndoSummary struct {
	BatchID      string `json:"batchId"`
	Status       string `json:"status"`
	DeletedCount int    `json:"deletedCount"`
}

type ImportService struct {
	store *repository.Store
	now   func() time.Time
}

func NewImportService(store *repository.Store) *ImportService {
	return &ImportService{store: store, now: func() time.Time { return time.Now().UTC() }}
}

func (s *ImportService) Upload(
	ctx context.Context,
	userID, budgetID uuid.UUID,
	filename string,
	data []byte,
) (ImportUploadResult, error) {
	budgetItem, err := s.store.GetBudget(ctx, budgetID, userID)
	if err != nil {
		return ImportUploadResult{}, budgetLookupError(err)
	}
	if budgetItem.IsClosed() {
		return ImportUploadResult{}, apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
	}
	parsed, err := importer.Parse(filename, data)
	if err != nil {
		switch {
		case errors.Is(err, importer.ErrTooManyRows):
			return ImportUploadResult{}, apperror.TooLarge("IMPORT_TOO_MANY_ROWS", "File impor melebihi batas 5.000 baris data.")
		case errors.Is(err, importer.ErrInvalidHeader):
			return ImportUploadResult{}, apperror.BadRequest("INVALID_IMPORT_HEADER", "Header file impor kosong, tidak terbaca, atau memiliki nama kolom duplikat.")
		default:
			return ImportUploadResult{}, apperror.BadRequest("UNSUPPORTED_IMPORT_FILE", "Format file harus CSV atau XLSX yang valid.")
		}
	}
	now := s.now().UTC()
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == "/" {
		name = "import"
	}
	if len(name) > 255 {
		name = name[:255]
	}
	batch := repository.ImportBatch{
		ID:        uuid.New(),
		UserID:    userID,
		BudgetID:  budgetID,
		Filename:  name,
		Status:    "uploaded",
		Columns:   parsed.Columns,
		RowCount:  len(parsed.Rows),
		CreatedAt: now,
		UpdatedAt: now,
	}
	err = s.store.InTx(ctx, func(tx *repository.Store) error {
		if err := tx.CreateImportBatch(ctx, batch); err != nil {
			return apperror.Internal(err)
		}
		for _, row := range parsed.Rows {
			if err := tx.CreateImportRow(ctx, repository.ImportRow{
				BatchID: batch.ID, RowNumber: row.Number, Cells: row.Cells,
			}); err != nil {
				return apperror.Internal(err)
			}
		}
		return nil
	})
	if err != nil {
		return ImportUploadResult{}, err
	}
	sample := make([][]string, 0, 5)
	for i := 0; i < len(parsed.Rows) && i < 5; i++ {
		sample = append(sample, parsed.Rows[i].Cells)
	}
	return ImportUploadResult{Batch: batch, SampleRows: sample}, nil
}

func (s *ImportService) Resume(ctx context.Context, userID, batchID uuid.UUID) (ImportUploadResult, error) {
	batch, err := s.store.GetImportBatch(ctx, batchID, userID)
	if err != nil {
		return ImportUploadResult{}, importLookupError(err)
	}
	if batch.Status != "uploaded" && batch.Status != "previewed" {
		return ImportUploadResult{}, apperror.Conflict("IMPORT_NOT_COMMITTABLE", "Batch impor sudah selesai dan tidak dapat dilanjutkan.")
	}
	rows, err := s.store.ListImportRowsByBatch(ctx, batch.ID)
	if err != nil {
		return ImportUploadResult{}, apperror.Internal(err)
	}
	sample := make([][]string, 0, 5)
	for index := 0; index < len(rows) && index < 5; index++ {
		sample = append(sample, rows[index].Cells)
	}
	return ImportUploadResult{Batch: batch, SampleRows: sample}, nil
}

func (s *ImportService) Preview(
	ctx context.Context,
	userID, batchID uuid.UUID,
	mapping importer.Mapping,
) (ImportPreviewResult, error) {
	batch, err := s.store.GetImportBatch(ctx, batchID, userID)
	if err != nil {
		return ImportPreviewResult{}, importLookupError(err)
	}
	if batch.Status == "committed" || batch.Status == "undone" {
		return ImportPreviewResult{}, apperror.Conflict("IMPORT_NOT_COMMITTABLE", "Batch impor sudah selesai dan tidak dapat dipratinjau ulang.")
	}
	mapping = mapping.Normalize()
	rows, err := s.store.ListImportRowsByBatch(ctx, batch.ID)
	if err != nil {
		return ImportPreviewResult{}, apperror.Internal(err)
	}
	fingerprints, err := s.store.ListImportFingerprintsByBudget(ctx, batch.BudgetID)
	if err != nil {
		return ImportPreviewResult{}, apperror.Internal(err)
	}
	existing := make(map[string]struct{}, len(fingerprints))
	for _, fingerprint := range fingerprints {
		existing[fingerprint] = struct{}{}
	}
	budgetItem, err := s.store.GetBudget(ctx, batch.BudgetID, userID)
	if err != nil {
		return ImportPreviewResult{}, budgetLookupError(err)
	}
	rawRows := importRowsToRaw(rows)
	summary, err := importer.PreviewWithColumns(
		batch.Columns, rawRows, mapping, batch.BudgetID,
		budgetItem.Period().StartDate(), budgetItem.Period().EndDate(), existing,
	)
	if err != nil {
		return ImportPreviewResult{}, apperror.BadRequest("INVALID_IMPORT_MAPPING", "Mapping kolom atau format tidak valid: "+err.Error()+".")
	}
	if err := s.store.MarkImportBatchPreviewed(ctx, batch.ID, userID, s.now().UTC()); err != nil && !errors.Is(err, repository.ErrNotFound) {
		return ImportPreviewResult{}, apperror.Internal(err)
	}
	return ImportPreviewResult{BatchID: batch.ID, Columns: batch.Columns, Summary: summary}, nil
}

func (s *ImportService) Commit(
	ctx context.Context,
	userID, batchID uuid.UUID,
	input ImportCommitInput,
	idempotencyKey string,
) (ImportCommitSummary, error) {
	key := strings.TrimSpace(idempotencyKey)
	if len(key) > 200 {
		return ImportCommitSummary{}, apperror.BadRequest("INVALID_IDEMPOTENCY_KEY", "Idempotency-Key maksimal 200 karakter.")
	}
	requestHash, err := importRequestHash(batchID, input)
	if err != nil {
		return ImportCommitSummary{}, apperror.Internal(err)
	}
	var result ImportCommitSummary
	err = s.store.InTx(ctx, func(tx *repository.Store) error {
		if key != "" {
			if existing, err := tx.GetImportBatchByCommitKey(ctx, userID, key); err == nil {
				return replayImportCommit(existing, batchID, requestHash, &result)
			} else if !errors.Is(err, repository.ErrNotFound) {
				return apperror.Internal(err)
			}
		}
		batch, err := tx.GetImportBatchForUpdate(ctx, batchID, userID)
		if err != nil {
			return importLookupError(err)
		}
		if key != "" {
			if existing, err := tx.GetImportBatchByCommitKey(ctx, userID, key); err == nil {
				return replayImportCommit(existing, batchID, requestHash, &result)
			} else if !errors.Is(err, repository.ErrNotFound) {
				return apperror.Internal(err)
			}
		}
		if batch.Status == "committed" {
			return apperror.Conflict("IMPORT_NOT_COMMITTABLE", "Batch impor sudah di-commit.")
		}
		if batch.Status == "undone" {
			return apperror.Conflict("IMPORT_NOT_COMMITTABLE", "Batch impor sudah di-undo; unggah batch baru untuk mengimpor ulang.")
		}
		budgetItem, err := tx.GetBudgetForUpdate(ctx, batch.BudgetID, userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		mapping := input.Mapping.Normalize()
		if err := mapping.Validate(batch.Columns); err != nil {
			return apperror.BadRequest("INVALID_IMPORT_MAPPING", "Mapping kolom atau format tidak valid: "+err.Error()+".")
		}
		rows, err := tx.ListImportRowsByBatch(ctx, batch.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		fingerprints, err := tx.ListImportFingerprintsByBudget(ctx, batch.BudgetID)
		if err != nil {
			return apperror.Internal(err)
		}
		existing := make(map[string]struct{}, len(fingerprints))
		for _, fingerprint := range fingerprints {
			existing[fingerprint] = struct{}{}
		}
		summary, err := importer.PreviewWithColumns(
			batch.Columns, importRowsToRaw(rows), mapping, batch.BudgetID,
			budgetItem.Period().StartDate(), budgetItem.Period().EndDate(), existing,
		)
		if err != nil {
			return apperror.BadRequest("INVALID_IMPORT_MAPPING", "Mapping kolom atau format tidak valid: "+err.Error()+".")
		}
		selected := make(map[int]struct{}, len(input.RowNumbers))
		for _, rowNumber := range input.RowNumbers {
			if rowNumber > 0 {
				selected[rowNumber] = struct{}{}
			}
		}
		now := s.now().UTC()
		createdIDs := make([]string, 0)
		createdCount := 0
		validSelected := 0
		for _, row := range summary.Rows {
			if row.Status != importer.StatusValid {
				continue
			}
			if _, ok := selected[row.RowNumber]; !ok {
				continue
			}
			validSelected++
			categoryRaw := input.Category
			if input.CategoryByRow != nil {
				if specific, ok := input.CategoryByRow[strconv.Itoa(row.RowNumber)]; ok && strings.TrimSpace(specific) != "" {
					categoryRaw = specific
				}
			}
			category := value.ExpenseCategory(strings.TrimSpace(categoryRaw))
			if !category.IsValid() {
				return apperror.BadRequest(
					"INVALID_EXPENSE_CATEGORY",
					fmt.Sprintf("Kategori untuk baris %d tidak valid.", row.RowNumber),
				)
			}
			occurredOn, err := value.ParseLocalDate(row.Date)
			if err != nil {
				return apperror.Internal(err)
			}
			item, err := expense.New(expense.NewInput{
				ID: uuid.New(), BudgetID: batch.BudgetID, Amount: value.Money(row.Amount),
				OccurredOn: occurredOn, Category: category, Note: row.Description,
				CreatedAt: now, UpdatedAt: now,
			})
			if err != nil {
				return mapDomainError(err)
			}
			if err := tx.CreateImportedExpense(ctx, item, batch.ID, row.Fingerprint); err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					return apperror.Conflict("IMPORT_DUPLICATE_ROW", "Sebagian baris sudah diimpor oleh batch lain; muat ulang pratinjau.")
				}
				return apperror.Internal(err)
			}
			createdCount++
			createdIDs = append(createdIDs, item.ID().String())
		}
		if validSelected == 0 {
			return apperror.BadRequest("NO_ROWS_SELECTED", "Pilih minimal satu baris valid yang belum duplikat untuk diimpor.")
		}
		skipped := len(selected) - validSelected
		if skipped < 0 {
			skipped = 0
		}
		result = ImportCommitSummary{
			BatchID:       batch.ID.String(),
			Status:        "committed",
			CreatedCount:  createdCount,
			SkippedCount:  skipped,
			TotalSelected: len(selected),
			ExpenseIDs:    createdIDs,
		}
		responseJSON, err := json.Marshal(result)
		if err != nil {
			return apperror.Internal(err)
		}
		if err := tx.MarkImportBatchCommitted(ctx, batch.ID, userID, key, requestHash, responseJSON, now); err != nil {
			return mapStoreWriteError(err, "Batch impor tidak ditemukan.")
		}
		return nil
	})
	if err != nil {
		return ImportCommitSummary{}, err
	}
	return result, nil
}

func (s *ImportService) Undo(ctx context.Context, userID, batchID uuid.UUID) (ImportUndoSummary, error) {
	var result ImportUndoSummary
	err := s.store.InTx(ctx, func(tx *repository.Store) error {
		batch, err := tx.GetImportBatchForUpdate(ctx, batchID, userID)
		if err != nil {
			return importLookupError(err)
		}
		if batch.Status == "undone" {
			result = ImportUndoSummary{BatchID: batch.ID.String(), Status: "undone", DeletedCount: 0}
			return nil
		}
		if batch.Status != "committed" {
			return apperror.Conflict("IMPORT_NOT_COMMITTABLE", "Hanya batch yang sudah di-commit yang dapat di-undo.")
		}
		budgetItem, err := tx.GetBudgetForUpdate(ctx, batch.BudgetID, userID)
		if err != nil {
			return budgetLookupError(err)
		}
		if budgetItem.IsClosed() {
			return apperror.Conflict("BUDGET_ALREADY_CLOSED", "Periode anggaran sudah ditutup.")
		}
		deleted, err := tx.DeleteImportedExpensesByBatch(ctx, batch.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		now := s.now().UTC()
		if err := tx.MarkImportBatchUndone(ctx, batch.ID, userID, now); err != nil {
			return mapStoreWriteError(err, "Batch impor tidak ditemukan.")
		}
		result = ImportUndoSummary{BatchID: batch.ID.String(), Status: "undone", DeletedCount: int(deleted)}
		return nil
	})
	if err != nil {
		return ImportUndoSummary{}, err
	}
	return result, nil
}

func (s *ImportService) Discard(ctx context.Context, userID, batchID uuid.UUID) error {
	return s.store.InTx(ctx, func(tx *repository.Store) error {
		batch, err := tx.GetImportBatchForUpdate(ctx, batchID, userID)
		if err != nil {
			return importLookupError(err)
		}
		if batch.Status != "uploaded" && batch.Status != "previewed" {
			return apperror.Conflict("IMPORT_NOT_DISCARDABLE", "Hanya impor yang belum dicatat yang dapat dihapus dari riwayat.")
		}
		deleted, err := tx.DeleteUncommittedImportBatch(ctx, batch.ID, userID)
		if err != nil {
			return apperror.Internal(err)
		}
		if deleted == 0 {
			return apperror.NotFound("Batch impor tidak ditemukan.")
		}
		return nil
	})
}

func (s *ImportService) List(
	ctx context.Context,
	userID uuid.UUID,
	budgetID *uuid.UUID,
	limit, offset int,
) ([]repository.ImportBatch, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	items, err := s.store.ListImportBatchesByUser(ctx, userID, budgetID, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func importRowsToRaw(rows []repository.ImportRow) []importer.RawRow {
	raw := make([]importer.RawRow, 0, len(rows))
	for _, row := range rows {
		raw = append(raw, importer.RawRow{Number: row.RowNumber, Cells: row.Cells})
	}
	return raw
}

func importLookupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound("Batch impor tidak ditemukan.")
	}
	return apperror.Internal(err)
}

func replayImportCommit(existing repository.ImportBatch, batchID uuid.UUID, requestHash string, target *ImportCommitSummary) error {
	if existing.ID != batchID || existing.CommitRequestHash == nil || *existing.CommitRequestHash != requestHash {
		return apperror.Conflict("IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai dengan request yang berbeda.")
	}
	if len(existing.CommitResponse) == 0 {
		return apperror.Internal(errors.New("respons commit tersimpan kosong"))
	}
	if err := json.Unmarshal(existing.CommitResponse, target); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func importRequestHash(batchID uuid.UUID, input ImportCommitInput) (string, error) {
	rowNumbers := append([]int(nil), input.RowNumbers...)
	sort.Ints(rowNumbers)
	payload := struct {
		BatchID       string            `json:"batchId"`
		Mapping       importer.Mapping  `json:"mapping"`
		RowNumbers    []int             `json:"rowNumbers"`
		Category      string            `json:"category"`
		CategoryByRow map[string]string `json:"categoryByRow"`
		ReferenceDate *string           `json:"referenceDate"`
	}{
		BatchID: batchID.String(), Mapping: input.Mapping.Normalize(), RowNumbers: rowNumbers,
		Category: strings.TrimSpace(input.Category), CategoryByRow: input.CategoryByRow,
		ReferenceDate: input.ReferenceDate,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

var _ = time.Second
