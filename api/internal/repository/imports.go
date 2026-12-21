package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/expense"
	"github.com/hiljaker/paymanesaymane/api/internal/repository/sqlcgen"
)

type ImportBatch struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	BudgetID          uuid.UUID
	Filename          string
	Status            string
	Columns           []string
	RowCount          int
	CommitKey         *string
	CommitRequestHash *string
	CommitResponse    []byte
	CreatedAt         time.Time
	UpdatedAt         time.Time
	CommittedAt       *time.Time
	UndoneAt          *time.Time
}

type ImportRow struct {
	BatchID   uuid.UUID
	RowNumber int
	Cells     []string
}

func importBatchFromRow(row sqlcgen.ImportBatch) ImportBatch {
	return ImportBatch{
		ID:                row.ID,
		UserID:            row.UserID,
		BudgetID:          row.BudgetID,
		Filename:          row.Filename,
		Status:            row.Status,
		Columns:           row.Columns,
		RowCount:          row.RowCount,
		CommitKey:         row.CommitKey,
		CommitRequestHash: row.CommitRequestHash,
		CommitResponse:    row.CommitResponse,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		CommittedAt:       optionalTime(row.CommittedAt),
		UndoneAt:          optionalTime(row.UndoneAt),
	}
}

func (s *Store) CreateImportBatch(ctx context.Context, batch ImportBatch) error {
	return s.q.CreateImportBatch(ctx, sqlcgen.CreateImportBatchParams{
		ID:        batch.ID,
		UserID:    batch.UserID,
		BudgetID:  batch.BudgetID,
		Filename:  batch.Filename,
		Status:    batch.Status,
		Columns:   batch.Columns,
		RowCount:  batch.RowCount,
		CreatedAt: batch.CreatedAt,
		UpdatedAt: batch.UpdatedAt,
	})
}

func (s *Store) GetImportBatch(ctx context.Context, id, userID uuid.UUID) (ImportBatch, error) {
	row, err := s.q.GetImportBatch(ctx, sqlcgen.GetImportBatchParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrNotFound
		}
		return ImportBatch{}, fmt.Errorf("get import batch: %w", err)
	}
	return importBatchFromRow(row), nil
}

func (s *Store) GetImportBatchForUpdate(ctx context.Context, id, userID uuid.UUID) (ImportBatch, error) {
	row, err := s.q.GetImportBatchForUpdate(ctx, sqlcgen.GetImportBatchForUpdateParams{ID: id, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrNotFound
		}
		return ImportBatch{}, fmt.Errorf("get import batch for update: %w", err)
	}
	return importBatchFromRow(row), nil
}

func (s *Store) GetImportBatchByCommitKey(ctx context.Context, userID uuid.UUID, key string) (ImportBatch, error) {
	row, err := s.q.GetImportBatchByCommitKey(ctx, sqlcgen.GetImportBatchByCommitKeyParams{
		UserID: userID, CommitKey: &key,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrNotFound
		}
		return ImportBatch{}, fmt.Errorf("get import batch by commit key: %w", err)
	}
	return importBatchFromRow(row), nil
}

func (s *Store) ListImportBatchesByUser(
	ctx context.Context,
	userID uuid.UUID,
	budgetID *uuid.UUID,
	limit, offset int,
) ([]ImportBatch, error) {
	var budgetParam = pgUUIDFromUUID(uuid.Nil)
	if budgetID != nil {
		budgetParam = pgUUIDFromUUID(*budgetID)
	}
	rows, err := s.q.ListImportBatchesByUser(ctx, sqlcgen.ListImportBatchesByUserParams{
		UserID: userID, BudgetID: budgetParam, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list import batches: %w", err)
	}
	items := make([]ImportBatch, 0, len(rows))
	for _, row := range rows {
		items = append(items, importBatchFromRow(row))
	}
	return items, nil
}

func (s *Store) MarkImportBatchPreviewed(ctx context.Context, id, userID uuid.UUID, updatedAt time.Time) error {
	rows, err := s.q.MarkImportBatchPreviewed(ctx, sqlcgen.MarkImportBatchPreviewedParams{
		ID: id, UserID: userID, UpdatedAt: updatedAt,
	})
	if err != nil {
		return fmt.Errorf("mark import previewed: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) MarkImportBatchCommitted(
	ctx context.Context,
	id, userID uuid.UUID,
	key, requestHash string,
	response []byte,
	committedAt time.Time,
) error {
	var keyPtr, hashPtr *string
	if key != "" {
		keyPtr = &key
		hashPtr = &requestHash
	}
	rows, err := s.q.MarkImportBatchCommitted(ctx, sqlcgen.MarkImportBatchCommittedParams{
		ID:                id,
		UserID:            userID,
		CommitKey:         keyPtr,
		CommitRequestHash: hashPtr,
		CommitResponse:    response,
		CommittedAt:       timestamptzFromTimePtr(&committedAt),
	})
	if err != nil {
		return fmt.Errorf("mark import committed: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) MarkImportBatchUndone(ctx context.Context, id, userID uuid.UUID, undoneAt time.Time) error {
	rows, err := s.q.MarkImportBatchUndone(ctx, sqlcgen.MarkImportBatchUndoneParams{
		ID: id, UserID: userID, UndoneAt: timestamptzFromTimePtr(&undoneAt),
	})
	if err != nil {
		return fmt.Errorf("mark import undone: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateImportRow(ctx context.Context, row ImportRow) error {
	cells, err := json.Marshal(row.Cells)
	if err != nil {
		return fmt.Errorf("marshal cells: %w", err)
	}
	return s.q.CreateImportRow(ctx, sqlcgen.CreateImportRowParams{
		BatchID: row.BatchID, RowNumber: row.RowNumber, Cells: cells,
	})
}

func (s *Store) DeleteUncommittedImportBatch(ctx context.Context, id, userID uuid.UUID) (int64, error) {
	deleted, err := s.q.DeleteUncommittedImportBatch(ctx, sqlcgen.DeleteUncommittedImportBatchParams{
		ID: id, UserID: userID,
	})
	if err != nil {
		return 0, fmt.Errorf("delete uncommitted import batch: %w", err)
	}
	return deleted, nil
}

func (s *Store) ListImportRowsByBatch(ctx context.Context, batchID uuid.UUID) ([]ImportRow, error) {
	rows, err := s.q.ListImportRowsByBatch(ctx, batchID)
	if err != nil {
		return nil, fmt.Errorf("list import rows: %w", err)
	}
	items := make([]ImportRow, 0, len(rows))
	for _, row := range rows {
		var cells []string
		if err := json.Unmarshal(row.Cells, &cells); err != nil {
			return nil, fmt.Errorf("decode import row %d: %w", row.RowNumber, err)
		}
		items = append(items, ImportRow{BatchID: row.BatchID, RowNumber: row.RowNumber, Cells: cells})
	}
	return items, nil
}

func (s *Store) ListImportFingerprintsByBudget(ctx context.Context, budgetID uuid.UUID) ([]string, error) {
	rows, err := s.q.ListImportFingerprintsByBudget(ctx, budgetID)
	if err != nil {
		return nil, fmt.Errorf("list import fingerprints: %w", err)
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		if row != nil {
			items = append(items, *row)
		}
	}
	return items, nil
}

func (s *Store) CreateImportedExpense(ctx context.Context, item expense.Expense, batchID uuid.UUID, fingerprint string) error {
	return s.q.CreateImportedExpense(ctx, sqlcgen.CreateImportedExpenseParams{
		ID:                item.ID(),
		BudgetID:          item.BudgetID(),
		Amount:            item.Amount().Int64(),
		OccurredOn:        timeFromLocalDate(item.OccurredOn()),
		Category:          string(item.Category()),
		Note:              item.Note(),
		CreatedAt:         item.CreatedAt(),
		UpdatedAt:         item.UpdatedAt(),
		ImportBatchID:     pgUUIDFromUUID(batchID),
		ImportFingerprint: &fingerprint,
	})
}

func (s *Store) DeleteImportedExpensesByBatch(ctx context.Context, batchID uuid.UUID) (int64, error) {
	deleted, err := s.q.DeleteImportedExpensesByBatch(ctx, pgUUIDFromUUID(batchID))
	if err != nil {
		return 0, fmt.Errorf("delete imported expenses: %w", err)
	}
	return deleted, nil
}

func (s *Store) GetExpenseImportBatchStatus(ctx context.Context, expenseID uuid.UUID) (string, error) {
	status, err := s.q.GetExpenseImportBatchStatus(ctx, expenseID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("get expense import status: %w", err)
	}
	return status, nil
}
